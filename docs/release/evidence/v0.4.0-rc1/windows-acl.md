# Windows ACL evidence for v0.4.0-rc1

This record keeps the real ACL integration evidence of anomaly **A17** of the v0.4.0-rc1 plan (`.plans/v0.4.0-rc1-implementation-plan.md`, §3.8 and the anomaly register). It was introduced by [#110](https://github.com/dirloom/dirloom/pull/110). The [release record](../../v0.4.0-rc1-release-record.md) refers to it.

## Why a local run is needed

Five Windows tests deny the current user through a real ACL (`icacls /deny`). GitHub's Windows runner bypasses ACLs, so these tests skip there. The CI run of #110 at `4531f8c` (run 46240464334, Windows job) reported all five as skipped.

In CI, two tests that never skip cover the deterministic denial logic, and the CI step requires both to pass:

- `TestLstatKeepsADeniedProbeDenied`;
- `TestRefusalWithoutDeletionStaysDenied`.

A real ACL denial, and the NTFS behavior that `TestWindowsACLDeniedDirectory` pins, need a Windows token that honors ACLs. The CTO accepted a reproducible local run for rc1, kept in the repository.

## Run

| Item | Value |
| --- | --- |
| Commit tested | `53533f329dce6f3cb094f0b60c74d9e9b8916fe1` (branch `ci/v0.4.0-rc1-acl-skips`, #110). The commit that adds this record changes only `docs/release/` |
| Date (UTC) | 2026-11-30T08:24:33Z |
| System | Windows 11 Pro 10.0.26300, build 26300, amd64 |
| Token | the developer's own, not elevated, honoring ACLs |
| Go | go1.26.10 windows/amd64, selected with `GOTOOLCHAIN=go1.26.10` (the version in `go.mod`) |
| Shell | PowerShell 7.6.10 |
| Command | `pwsh -NoProfile -File .github/scripts/report-acl-tests.ps1 -RawLog docs/release/evidence/v0.4.0-rc1/windows-acl.log` |
| Tests run by the script | `go test -count=1 -json -run '^(TestWindowsACLDeniedDirectory\|TestReadDirFailsLikeOSReadDir\|TestReadDirNeverRetriesADeniedAccess\|TestGitIgnoreDeniedStaysDenied\|TestJunctionDeniedStaysDenied\|TestLstatKeepsADeniedProbeDenied\|TestRefusalWithoutDeletionStaysDenied)$' ./internal/tree/ ./internal/cli/` |
| go test exit status | 0 |
| Script exit status | 0 |
| Raw log | [`windows-acl.log`](windows-acl.log): the `go test -json` output of this run, unedited except that Git stores its line endings as LF (`.gitattributes`) |

## Results

| Expected | Passed | Skipped | Failed | Missing | Logic tests passed |
| --- | --- | --- | --- | --- | --- |
| 5 | 5 | 0 | 0 | 0 | 2 of 2 |

| Test | Kind | Anomaly | Result |
| --- | --- | --- | --- |
| `TestWindowsACLDeniedDirectory` | ACL | LOT 0 facts | PASS |
| `TestReadDirFailsLikeOSReadDir/list_permission_denied` | ACL | A10 | PASS |
| `TestReadDirNeverRetriesADeniedAccess` | ACL | A10 | PASS |
| `TestGitIgnoreDeniedStaysDenied` | ACL | A15 | PASS |
| `TestJunctionDeniedStaysDenied` | ACL | A16 | PASS |
| `TestLstatKeepsADeniedProbeDenied` | logic | A15 | PASS |
| `TestRefusalWithoutDeletionStaysDenied` | logic | A10, A16 | PASS |

No ACL test skipped: the denial took effect for each one.

An earlier local run at `d9e742f`, with the same five ACL tests, also passed 5 of 5. This run replaces it: the script then changed and gained the logic tests.

## Reproduce

On Windows, with a token that honors ACLs (not one that bypasses them, as GitHub's Windows runner does), from the repository root:

```powershell
$env:GOTOOLCHAIN = 'go1.26.10'
pwsh -NoProfile -File .github/scripts/report-acl-tests.ps1 -RawLog windows-acl.log
```

The script exits 0 when every expected test reports a result, both logic tests pass and `go test` succeeds. A real ACL run is one in which none of the five ACL tests is skipped. Before committing a new log, read it: a skipped or failed run can contain local paths.
