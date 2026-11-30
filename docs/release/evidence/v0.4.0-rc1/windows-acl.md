# Windows ACL evidence for v0.4.0-rc1

This record keeps the real ACL integration evidence of anomaly **A17** of the v0.4.0-rc1 plan (`.plans/v0.4.0-rc1-implementation-plan.md`, §3.8, §3.9 and the anomaly register). It was introduced by [#110](https://github.com/dirloom/dirloom/pull/110) and updated after the CTO's final review of A17 (2026-11-30). The [release record](../../v0.4.0-rc1-release-record.md) refers to it.

## Why a local run is needed

Five Windows tests deny the current user through a real ACL (`icacls /deny`). Each one skips when the denial does not take effect for the token that runs it.

On GitHub's Windows runner, the denial did not take effect on some runs and did on others:

| CI run | Commit | The ACL tests in the Windows job | The step that reported them |
| --- | --- | --- | --- |
| `46107918660` | `2411972`, the first CI of #108 | the denial did not take effect: `TestGitIgnoreDeniedStaysDenied`, then written to fail instead of skip, failed because the denied `.gitignore` was still readable | none: only the `Test` step, in bash, without `-v` |
| `46196437426` | `837e4ae`, #110 | the four ACL tests then on the branch skipped | an inline step, in bash |
| `46240464334` | `4531f8c`, #110 | the five skipped | `bash .github/scripts/report-acl-tests.sh` |
| `46380712600` | `e507de4`, #110 | the five passed; the logic tests were not in the step yet | `./.github/scripts/report-acl-tests.ps1`, in pwsh |
| `46381834619` | `4c54d5b`, the reviewed head of #110 | the five passed, and both logic tests | `./.github/scripts/report-acl-tests.ps1`, in pwsh |
| `46450356412` | `251ca6b`, the squash of #110 (push CI) | the five passed, and both logic tests | `./.github/scripts/report-acl-tests.ps1`, in pwsh |

All six runs used the same runner image, `windows-2025-vs2026` version `20261123.321.1`. Between `4531f8c` and `4c54d5b`, the reporting step changed its shell, from bash to pwsh, and its script, from one that reads `go test -v` to one that reads `go test -json`; no Go code changed. In every run, the `Test` step also runs these tests, in bash and without `-v`, so a pass or a skip there is not shown. **The cause of the variation is not established:** this table is an observation, not an explanation. A later CI run may skip the ACL tests again; the step then reports each skip as a warning with its reason. That skip handling was checked only on simulated logs, since no ACL test skipped on run `46381834619`. Comments in the CI workflow, in the reporting script and in `internal/tree` still say that GitHub's Windows runner bypasses ACLs; they are left for a separate change.

In CI, two tests that never skip cover the deterministic denial logic, and the CI step requires both to pass:

- `TestLstatKeepsADeniedProbeDenied`;
- `TestRefusalWithoutDeletionStaysDenied`.

A real ACL denial, and the NTFS behavior that `TestWindowsACLDeniedDirectory` pins, need a Windows token that honors ACLs. The CTO accepted a reproducible local run for rc1, kept in the repository. To close A17, the CTO kept two evidence levels: this local run, and the Windows job of CI run `46381834619` at `4c54d5b`, in which the five ACL tests and the two logic tests passed, with no skip, failure or missing test.

## Run

| Item | Value |
| --- | --- |
| Commit tested | `53533f329dce6f3cb094f0b60c74d9e9b8916fe1` (branch `ci/v0.4.0-rc1-acl-skips`, #110). From it to `4c54d5b`, the reviewed head of #110, only `docs/release/` changed; #110 was squash-merged at `251ca6b`, whose tree is that of `4c54d5b` |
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

On Windows, with a token that honors ACLs, from the repository root:

```powershell
$env:GOTOOLCHAIN = 'go1.26.10'
pwsh -NoProfile -File .github/scripts/report-acl-tests.ps1 -RawLog windows-acl.log
```

The script exits 0 when every expected test reports a result, both logic tests pass and `go test` succeeds. A real ACL run is one in which none of the five ACL tests is skipped. Before committing a new log, read it: a skipped or failed run can contain local paths.
