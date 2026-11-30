<#
Report the Windows tests that deny the current user through a real ACL
(anomaly A17 of the v0.4.0-rc1 plan). They skip where the token bypasses
ACLs, as it does on GitHub's Windows runner, and a quiet go test hides a
skip. Each expected test must report a result of its own:
  PASS     counted;
  SKIP     a warning with the skip's reason and what still proves its rule;
  FAIL     an error;
  MISSING  an error: the test was renamed, removed or never ran.
The script reads the structured events of go test -json: a test's result,
and its log lines, carry its name, whatever order Go prints them in. It
prints the report, then the go test output, and fails on FAIL, on MISSING,
or when go test itself exits non-zero. Skips alone pass.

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

# Each expected test (subtests by their full name), and the evidence for its
# rule when it skips.
$expected = [ordered]@{
    'TestWindowsACLDeniedDirectory'                        = 'no CI equivalent for its NTFS behavior (a denied file''s metadata comes from the parent listing); real ACL integration evidence is the local Windows run'
    'TestReadDirFailsLikeOSReadDir/list_permission_denied' = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run'
    'TestReadDirNeverRetriesADeniedAccess'                 = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied, not the absence of a retry; real ACL integration evidence is the local Windows run'
    'TestGitIgnoreDeniedStaysDenied'                       = 'denial logic covered in CI by TestLstatKeepsADeniedProbeDenied; real ACL integration evidence is the local Windows run'
    'TestJunctionDeniedStaysDenied'                        = 'denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run'
}

if (-not $JsonLog) {
    if (-not $RawLog) {
        $dir = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { [IO.Path]::GetTempPath() }
        $RawLog = Join-Path $dir 'acl-tests.json'
    }
    $run = '^(TestWindowsACLDeniedDirectory|TestReadDirFailsLikeOSReadDir|TestReadDirNeverRetriesADeniedAccess|TestGitIgnoreDeniedStaysDenied|TestJunctionDeniedStaysDenied)$'
    # Build errors go to stderr as text: keep them in the raw log too.
    & go test -count=1 -json -run $run ./internal/tree/ ./internal/cli/ 2>&1 |
        ForEach-Object { "$_" } | Set-Content -Path $RawLog -Encoding utf8
    $GoTestExitCode = $LASTEXITCODE
    $JsonLog = $RawLog
}

$results = @{}
$logs = @{}
$text = [System.Collections.Generic.List[string]]::new()
foreach ($line in Get-Content -Path $JsonLog -Encoding utf8) {
    $event = $null
    if ($line.StartsWith('{')) {
        try { $event = $line | ConvertFrom-Json } catch { $event = $null }
    }
    if ($null -eq $event) {
        $text.Add($line) # not a test event, such as a build error
        continue
    }
    if ($event.Action -eq 'output') {
        $text.Add($event.Output.TrimEnd("`n"))
        if ($event.Test) {
            if (-not $logs.ContainsKey($event.Test)) { $logs[$event.Test] = [System.Collections.Generic.List[string]]::new() }
            $logs[$event.Test].Add($event.Output.TrimEnd("`n"))
        }
    }
    elseif ($event.Test -and $event.Action -in 'pass', 'skip', 'fail') {
        $results[$event.Test] = $event.Action.ToUpperInvariant()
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

$counts = [ordered]@{ PASS = 0; SKIP = 0; FAIL = 0; MISSING = 0 }
$rows = [System.Collections.Generic.List[string]]::new()
$annotations = [System.Collections.Generic.List[string]]::new()
foreach ($name in $expected.Keys) {
    $result = if ($results.ContainsKey($name)) { $results[$name] } else { 'MISSING' }
    $counts[$result]++
    switch ($result) {
        'SKIP' { $annotations.Add("::warning title=ACL test skipped::$name skipped ($(Get-Reason $name)). $($expected[$name])") }
        'FAIL' { $annotations.Add("::error title=ACL test failed::$name failed: see the go test output below") }
        'MISSING' { $annotations.Add("::error title=ACL test missing::$name reported no result: renamed, removed or not built") }
    }
    $rows.Add("| ``$name`` | $result |")
}
if ($GoTestExitCode -ne 0) {
    $annotations.Add("::error title=go test failed::go test exited with status ${GoTestExitCode}: see the go test output below")
}

$summary = @"
### Windows ACL evidence

| Expected | Passed | Skipped | Failed | Missing | go test exit |
| --- | --- | --- | --- | --- | --- |
| $($expected.Count) | $($counts.PASS) | $($counts.SKIP) | $($counts.FAIL) | $($counts.MISSING) | $GoTestExitCode |

| Test | Result |
| --- | --- |
$($rows -join "`n")

- Real ACL integration evidence: a Windows run whose token honors ACLs (local), kept in docs/release/evidence/v0.4.0-rc1/.
- Deterministic denial logic: covered in CI by TestLstatKeepsADeniedProbeDenied and TestRefusalWithoutDeletionStaysDenied, which never skip.
"@

$annotations | ForEach-Object { Write-Output $_ }
Write-Output $summary
if ($env:GITHUB_STEP_SUMMARY) {
    Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value $summary -Encoding utf8
}
Write-Output '::group::go test output'
$text | ForEach-Object { Write-Output $_ }
Write-Output '::endgroup::'
Write-Output "Raw go test -json log: $JsonLog"

if ($counts.FAIL + $counts.MISSING -gt 0 -or $GoTestExitCode -ne 0) {
    exit 1
}
exit 0
