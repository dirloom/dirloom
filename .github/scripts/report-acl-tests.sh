#!/usr/bin/env bash
set -euo pipefail

# Report the Windows tests that deny the current user through a real ACL
# (anomaly A17 of the v0.4.0-rc1 plan). They skip where the token bypasses
# ACLs, as it does on GitHub's Windows runner, and a quiet go test hides a
# skip. Each expected test must report a result of its own:
#   PASS     counted;
#   SKIP     a warning that names what still proves its rule;
#   FAIL     an error;
#   MISSING  an error: the test was renamed, removed or never ran.
# The step fails on FAIL or MISSING only: skips alone pass, with warnings.
#
# Usage: report-acl-tests.sh [go-test-v-log]. Without a log, it runs the
# tests itself.

# Each expected test (subtests by their full name), and the evidence for its
# rule when it skips.
expected=(
  "TestWindowsACLDeniedDirectory"
  "TestReadDirFailsLikeOSReadDir/list_permission_denied"
  "TestReadDirNeverRetriesADeniedAccess"
  "TestGitIgnoreDeniedStaysDenied"
  "TestJunctionDeniedStaysDenied"
)
evidence() {
  case "$1" in
    TestWindowsACLDeniedDirectory)
      echo "no CI equivalent for its NTFS behavior (a denied file's metadata comes from the parent listing); real ACL integration evidence is the local Windows run" ;;
    TestReadDirFailsLikeOSReadDir/list_permission_denied)
      echo "denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run" ;;
    TestReadDirNeverRetriesADeniedAccess)
      echo "denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied, not the absence of a retry; real ACL integration evidence is the local Windows run" ;;
    TestGitIgnoreDeniedStaysDenied)
      echo "denial logic covered in CI by TestLstatKeepsADeniedProbeDenied; real ACL integration evidence is the local Windows run" ;;
    TestJunctionDeniedStaysDenied)
      echo "denial logic covered in CI by TestRefusalWithoutDeletionStaysDenied; real ACL integration evidence is the local Windows run" ;;
  esac
}

log="${1:-}"
if [ -z "$log" ]; then
  log="$(mktemp)"
  trap 'rm -f "$log"' EXIT
  run='^(TestWindowsACLDeniedDirectory|TestReadDirFailsLikeOSReadDir|TestReadDirNeverRetriesADeniedAccess|TestGitIgnoreDeniedStaysDenied|TestJunctionDeniedStaysDenied)$'
  # A failing or unbuildable test shows below as FAIL or MISSING.
  go test -count=1 -v -run "$run" ./internal/tree/ ./internal/cli/ >"$log" 2>&1 || true
fi

passed=0 skipped=0 failed=0 missing=0
rows=""
for name in "${expected[@]}"; do
  # "--- SKIP: Name (0.03s)", indented for a subtest; the log line under a
  # result is its reason.
  result="$(awk -v n="$name" '$1 == "---" && $3 == n { sub(":", "", $2); print $2; exit }' "$log")"
  reason="$(awk -v n="$name" 'found { sub(/^ +/, ""); print; exit } $1 == "---" && $3 == n { found = 1 }' "$log")"
  case "$result" in
    PASS)
      passed=$((passed + 1)) ;;
    SKIP)
      skipped=$((skipped + 1))
      echo "::warning title=ACL test skipped::$name skipped (${reason:-no reason logged}). $(evidence "$name")" ;;
    FAIL)
      failed=$((failed + 1))
      echo "::error title=ACL test failed::$name failed: see the log above" ;;
    *)
      result="MISSING"
      missing=$((missing + 1))
      echo "::error title=ACL test missing::$name reported no result: renamed, removed or not built" ;;
  esac
  rows+="| \`$name\` | $result |"$'\n'
done

summary="### Windows ACL evidence

| Expected | Passed | Skipped | Failed | Missing |
| --- | --- | --- | --- | --- |
| ${#expected[@]} | $passed | $skipped | $failed | $missing |

| Test | Result |
| --- | --- |
${rows}
- Real ACL integration evidence: a Windows run whose token honors ACLs (local), kept with the release evidence.
- Deterministic denial logic: covered in CI by TestLstatKeepsADeniedProbeDenied and TestRefusalWithoutDeletionStaysDenied, which never skip.
"
printf '%s\n' "$summary"
if [ -n "${GITHUB_STEP_SUMMARY:-}" ]; then
  printf '%s\n' "$summary" >>"$GITHUB_STEP_SUMMARY"
fi

if [ $((failed + missing)) -gt 0 ]; then
  exit 1
fi
