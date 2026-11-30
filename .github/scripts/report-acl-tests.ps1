#Requires -Version 7.2
<#
Report the Windows tests that deny the current user through a real ACL
(anomaly A17 of the v0.4.0-rc1 plan). They skip where the token bypasses
ACLs, as it does on GitHub's Windows runner, and a quiet go test hides a
skip. Each expected ACL test must report a result of its own:
  PASS     counted;
  SKIP     a warning with the skip's reason and what still proves its rule;
  FAIL     an error;
  MISSING  an error: the test was renamed, removed or never ran.
The logic tests that prove the denial rule in CI run with them and must
pass: a skip, a failure or a missing logic test is an error.

The script reads the structured events of go test -json: a test's result,
and its log lines, carry its name, whatever order Go prints them in. It
prints the report, the go test output and the raw log, and fails on an
error or when go test itself exits non-zero. ACL skips alone pass.

Usage:
  report-acl-tests.ps1 [-RawLog <path>]
      runs the tests and keeps the raw go test -json log at <path>
      (default: a file in RUNNER_TEMP or the system temp directory);
  report-acl-tests.ps1 -JsonLog <path> -GoTestExitCode <n>
      reports a recorded log instead.
#>
param(
    [string]$JsonLog,
    [int]$GoTestExitCode = 0,
    [string]$RawLog
)
$ErrorActionPreference = 'Stop'
# A failing go test must not throw before its exit status is read.
$PSNativeCommandUseErrorActionPreference = $false

# Each expected ACL test (subtests by their full name), and the evidence for
# its rule when it skips.
$expected = [ordered]@{
    'TestWindowsACLDeniedDirectory'                        = 'no CI equivalent for its NTFS behavior (a denied file''s metadata comes from the parent listing); real ACL integration evidence is the local Windows run'
    'TestReadDirFailsLikeOSReadDir/list_permission_denied' = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run'
    'TestReadDirNeverRetriesADeniedAccess'                 = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied, not the absence of a retry; real ACL integration evidence is the local Windows run'
    'TestGitIgnoreDeniedStaysDenied'                       = 'denial logic covered in CI by TestLstatKeepsADeniedProbeDenied; real ACL integration evidence is the local Windows run'
    'TestJunctionDeniedStaysDenied'                        = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run'
}
# The logic tests the warnings above rely on: they must pass.
$logic = @('TestLstatKeepsADeniedProbeDenied', 'TestRefusalWithoutDeletionStaysDenied')

if (-not $JsonLog) {
    if (-not $RawLog) {
        $dir = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
        $RawLog = Join-Path $dir 'acl-tests.json'
    }
    $names = @($expected.Keys | ForEach-Object { ($_ -split '/')[0] }) + $logic
    $run = '^(' + (($names | Select-Object -Unique) -join '|') + ')$'
    # go test -json reports build errors as build-output events; anything
    # else on stderr is kept in the raw log too.
    & go test -count=1 -json -run $run ./internal/tree/ ./internal/cli/ 2>&1 |
        ForEach-Object { "$_" } | Set-Content -LiteralPath $RawLog -Encoding utf8
    $GoTestExitCode = $LASTEXITCODE
    $JsonLog = $RawLog
}

$results = @{}
$logs = @{}
$text = [System.Collections.Generic.List[string]]::new()
$raw = @(Get-Content -LiteralPath $JsonLog -Encoding utf8)
foreach ($line in $raw) {
    $evt = $null
    if ($line.StartsWith('{')) {
        try { $evt = $line | ConvertFrom-Json } catch { $evt = $null }
    }
    if ($null -eq $evt) {
        $text.Add($line) # not a test event
        continue
    }
    # Test output, and build errors (build-output events since Go 1.24).
    if ($evt.Action -in 'output', 'build-output') {
        $output = "$($evt.Output)".TrimEnd("`n")
        $text.Add($output)
        if ($evt.Action -eq 'output' -and $evt.Test) {
            if (-not $logs.ContainsKey($evt.Test)) { $logs[$evt.Test] = [System.Collections.Generic.List[string]]::new() }
            $logs[$evt.Test].Add($output)
        }
    }
    elseif ($evt.Test -and $evt.Action -in 'pass', 'skip', 'fail') {
        $results[$evt.Test] = $evt.Action.ToUpperInvariant()
    }
}

# The reason of a skip is the last log line of the test itself:
# "    file_test.go:12: reason".
function Get-Reason([string]$name) {
    if (-not $logs.ContainsKey($name)) { return 'no reason logged' }
    $lines = @($logs[$name] | Where-Object { $_ -match '^\s+\S+_test\.go:\d+: ' })
    if ($lines.Count -eq 0) { return 'no reason logged' }
    return ($lines[-1].Trim())
}

# Workflow command data escapes %, CR and LF.
function Format-Annotation([string]$kind, [string]$title, [string]$message) {
    $message = $message.Replace('%', '%25').Replace("`r", '%0D').Replace("`n", '%0A')
    return "::${kind} title=${title}::${message}"
}

function Get-Result([string]$name) {
    if ($results.ContainsKey($name)) { return $results[$name] }
    return 'MISSING'
}

$counts = [ordered]@{ PASS = 0; SKIP = 0; FAIL = 0; MISSING = 0 }
$rows = [System.Collections.Generic.List[string]]::new()
$annotations = [System.Collections.Generic.List[string]]::new()
foreach ($name in $expected.Keys) {
    $result = Get-Result $name
    $counts[$result]++
    switch ($result) {
        'SKIP' { $annotations.Add((Format-Annotation 'warning' 'ACL test skipped' "$name skipped ($(Get-Reason $name)). $($expected[$name])")) }
        'FAIL' { $annotations.Add((Format-Annotation 'error' 'ACL test failed' "$name failed: see the go test output")) }
        'MISSING' { $annotations.Add((Format-Annotation 'error' 'ACL test missing' "$name reported no result: renamed, removed or not built")) }
    }
    $rows.Add("| ``$name`` | ACL | $result |")
}
$logicErrors = 0
foreach ($name in $logic) {
    $result = Get-Result $name
    if ($result -ne 'PASS') {
        $logicErrors++
        $annotations.Add((Format-Annotation 'error' 'Logic test not passed' "$name is $result, but the ACL warnings rely on it"))
    }
    $rows.Add("| ``$name`` | logic | $result |")
}
if ($GoTestExitCode -ne 0) {
    $annotations.Add((Format-Annotation 'error' 'go test failed' "go test exited with status ${GoTestExitCode}: see the go test output"))
}

$summary = @"
### Windows ACL evidence

| Expected | Passed | Skipped | Failed | Missing | Logic tests passed | go test exit |
| --- | --- | --- | --- | --- | --- | --- |
| $($expected.Count) | $($counts.PASS) | $($counts.SKIP) | $($counts.FAIL) | $($counts.MISSING) | $($logic.Count - $logicErrors) of $($logic.Count) | $GoTestExitCode |

| Test | Kind | Result |
| --- | --- | --- |
$($rows -join "`n")

- Real ACL integration evidence: a Windows run whose token honors ACLs (local), kept in docs/release/evidence/v0.4.0-rc1/.
- Deterministic denial logic: covered in CI by $($logic -join ' and '), which must pass.
"@

$annotations | ForEach-Object { Write-Output $_ }
Write-Output $summary
if ($env:GITHUB_STEP_SUMMARY) {
    Add-Content -LiteralPath $env:GITHUB_STEP_SUMMARY -Value $summary -Encoding utf8
}
# Test output is data: no line of it may run as a workflow command.
$token = [guid]::NewGuid().ToString('N')
Write-Output '::group::go test output'
Write-Output "::stop-commands::$token"
$text | ForEach-Object { Write-Output $_ }
Write-Output "::$token::"
Write-Output '::endgroup::'
Write-Output "::group::raw go test -json log ($JsonLog)"
Write-Output "::stop-commands::$token"
$raw | ForEach-Object { Write-Output $_ }
Write-Output "::$token::"
Write-Output '::endgroup::'

if ($counts.FAIL + $counts.MISSING + $logicErrors -gt 0 -or $GoTestExitCode -ne 0) {
    exit 1
}
exit 0
