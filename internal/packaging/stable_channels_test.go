package packaging_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Scoop, Homebrew and Winget carry stable releases only, also on a manual run
// of the package workflow (v0.4.0-rc1 plan, §3.11).

func TestSemverIsStable(t *testing.T) {
	cases := map[string]int{
		"0.0.0": 0, "0.4.0": 0, "10.0.0": 0, "1.0.0+001": 0,
		// A hyphen in build metadata is not a pre-release.
		"1.0.0+exp.sha-5114f85": 0,
		"0.4.0-a8":              1, "0.4.0-rc1": 1, "1.0.0-rc.1": 1, "1.0.0-rc.1+build": 1, "1.0.0-0a": 1, "0.4.0--": 1,
		"": 2, "v0.4.0": 2, "0.4": 2, "0.4.0-": 2, "0.4.0+": 2,
	}
	var queries []semverQuery
	for v := range cases {
		queries = append(queries, semverQuery{"semver_is_stable", v, ""})
	}
	for _, sh := range testBashes(t) {
		for i, got := range runSemver(t, sh, nil, queries) {
			v := queries[i].a
			if got.status != cases[v] {
				t.Errorf("%s: semver_is_stable %q: status %d, want %d", sh, v, got.status, cases[v])
			}
		}
	}
}

func TestRequireStableTag(t *testing.T) {
	script := filepath.ToSlash(filepath.Join(repoRoot(t), ".github", "scripts", "require-stable-tag.sh"))
	for _, c := range []struct {
		tag    string
		status int
		output string
	}{
		{"v0.4.0", 0, "Stable release: v0.4.0"},
		{"v0.3.3", 0, "Stable release: v0.3.3"},
		{"v1.2.3+build.7", 0, "Stable release: v1.2.3+build.7"},
		{"v0.4.0-rc1", 1, "Refusing a pre-release in the stable package channels: v0.4.0-rc1"},
		{"v0.4.0-a8", 1, "Refusing a pre-release in the stable package channels: v0.4.0-a8"},
		{"v0.5.0-rc.1+meta", 1, "Refusing a pre-release in the stable package channels: v0.5.0-rc.1+meta"},
		{"v0.4", 1, "Not a SemVer 2.0.0 version: v0.4"},
		{"latest", 1, "Not a SemVer 2.0.0 version: latest"},
		{"", 1, "tag is required"},
	} {
		t.Run(c.tag, func(t *testing.T) {
			cmd := bashCommand(t, script)
			cmd.Env = append(os.Environ(), "TAG="+c.tag)
			out, err := cmd.CombinedOutput()
			status := 0
			if err != nil {
				status = cmd.ProcessState.ExitCode()
			}
			if status != c.status || !strings.Contains(string(out), c.output) {
				t.Fatalf("TAG=%q: exit %d, want %d, output %q, want it to hold %q", c.tag, status, c.status, out, c.output)
			}
		})
	}
}

// update-homebrew.sh is also run by hand, by the recovery workflow of the
// Homebrew tap: it refuses a pre-release itself, before any call.
func TestUpdateHomebrewRefusesAPreRelease(t *testing.T) {
	bin := t.TempDir()
	fakeGh := `#!/usr/bin/env bash
echo "gh $*" >>"$FAKE_LOG"
if [[ "$1 $2" == "release download" ]]; then
  exit 1 # stop the script once it is past the version check
fi
`
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(fakeGh), 0o755); err != nil {
		t.Fatal(err)
	}
	script := filepath.ToSlash(filepath.Join(repoRoot(t), ".github", "scripts", "update-homebrew.sh"))
	runner := `set -u
PATH="$(cd "$FAKE_BIN" && pwd):$PATH"
case "$(command -v gh)" in
"$(cd "$FAKE_BIN" && pwd)/gh") ;;
*) echo "fake gh is not first on PATH: $(command -v gh)"; exit 99 ;;
esac
exec bash "$1"`
	for _, c := range []struct {
		tag    string
		status int
		output string
	}{
		{"v0.4.0-rc1", 1, "Refusing a pre-release in the Homebrew channel: 0.4.0-rc1"},
		{"v0.4.0-a8", 1, "Refusing a pre-release in the Homebrew channel: 0.4.0-a8"},
		{"v0.4", 1, "Not a SemVer 2.0.0 version: 0.4"},
		{"v0.4.0", -1, ""}, // passes the check, then stops at the fake download
	} {
		t.Run(c.tag, func(t *testing.T) {
			logPath := filepath.Join(t.TempDir(), "calls.log")
			cmd := bashCommand(t, "-c", runner, "homebrew-runner", script)
			cmd.Env = append(os.Environ(),
				"FAKE_BIN="+filepath.ToSlash(bin),
				"FAKE_LOG="+filepath.ToSlash(logPath),
				"GH_TOKEN=fake-token-for-tests",
				"TAG="+c.tag,
			)
			out, err := cmd.CombinedOutput()
			status := 0
			if err != nil {
				status = cmd.ProcessState.ExitCode()
			}
			if status == 99 {
				if os.Getenv("CI") != "" {
					t.Fatalf("cannot shadow the real gh on CI: %s", out)
				}
				t.Skipf("cannot shadow the real gh: %s", out)
			}
			logBody, _ := os.ReadFile(logPath)
			calls := string(logBody)
			if c.status < 0 {
				if !strings.Contains(calls, "gh auth setup-git") {
					t.Fatalf("a stable tag must pass the check:\n%s\n--- calls ---\n%s", out, calls)
				}
				return
			}
			if status != c.status || !strings.Contains(string(out), c.output) {
				t.Fatalf("exit %d, want %d, output %q, want it to hold %q", status, c.status, out, c.output)
			}
			if calls != "" {
				t.Fatalf("the refusal must come before any call:\n%s", calls)
			}
		})
	}
}

// workflowJobs splits the jobs of a workflow into their blocks of lines, keyed
// by job id.
func workflowJobs(t *testing.T, text string) map[string]string {
	t.Helper()
	_, after, ok := strings.Cut(text, "\njobs:\n")
	if !ok {
		t.Fatal("no jobs: section")
	}
	jobs := map[string]string{}
	id := ""
	for _, line := range strings.Split(after, "\n") {
		if m := regexp.MustCompile(`^  ([A-Za-z0-9_-]+):$`).FindStringSubmatch(line); m != nil {
			id = m[1]
			continue
		}
		if id != "" {
			jobs[id] += line + "\n"
		}
	}
	return jobs
}

func TestPackageWorkflowTakesStableReleasesOnly(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "update-packages.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(body), "\r\n", "\n")
	jobs := workflowJobs(t, text)

	gate, ok := jobs["stable-tag"]
	if !ok {
		t.Fatal("update-packages.yml has no stable-tag job")
	}
	for _, want := range []string{
		"    if: ${{ github.event_name == 'workflow_dispatch' || !github.event.release.prerelease }}\n",
		"          TAG: ${{ github.event.release.tag_name || github.event.inputs.tag }}\n",
		"        run: bash .github/scripts/require-stable-tag.sh\n",
	} {
		if !strings.Contains(gate, want) {
			t.Errorf("the stable-tag job lacks %q", strings.TrimSpace(want))
		}
	}
	if strings.Contains(gate, "environment:") || strings.Contains(gate, "secrets.") {
		t.Error("the stable-tag job must refuse a tag before any protected environment or secret")
	}
	// The gate must fail the run when it refuses: no continue-on-error, and no
	// condition but the job's own, which skips only a published pre-release.
	if strings.Contains(gate, "continue-on-error") {
		t.Error("the stable-tag job must not continue on error")
	}
	if n := strings.Count(gate, "if:"); n != 1 {
		t.Errorf("the stable-tag job has %d conditions, want only its job condition", n)
	}
	tag := regexp.MustCompile(`(?m)^\s+TAG: (.+)$`).FindStringSubmatch(gate)

	for _, id := range []string{"scoop", "homebrew", "winget"} {
		job, ok := jobs[id]
		if !ok {
			t.Errorf("update-packages.yml has no %s job", id)
			continue
		}
		if !regexp.MustCompile(`(?m)^    needs: (stable-tag|\[\s*stable-tag\s*\])$`).MatchString(job) {
			t.Errorf("the %s job must need stable-tag", id)
		}
		// An if of its own would replace the implicit success() of needs, and
		// workflow_dispatch was the way around the pre-release check.
		if strings.Contains(job, "if:") || strings.Contains(job, "workflow_dispatch") || strings.Contains(job, "continue-on-error") {
			t.Errorf("the %s job must not have a condition of its own:\n%s", id, job)
		}
		// The job distributes the tag the gate checked.
		if got := regexp.MustCompile(`(?m)^\s+TAG: (.+)$`).FindStringSubmatch(job); tag == nil || got == nil || got[1] != tag[1] {
			t.Errorf("the %s job must take the TAG the stable-tag job checked", id)
		}
	}
	if len(jobs) != 4 {
		t.Errorf("update-packages.yml has %d jobs, want stable-tag, scoop, homebrew and winget", len(jobs))
	}
}

// wingetStablePattern returns the pattern update-winget.ps1 checks a version
// with.
func wingetStablePattern(t *testing.T) *regexp.Regexp {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "scripts", "update-winget.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^\$StableSemVer = '([^']+)'`).FindSubmatch(body)
	if m == nil {
		t.Fatal("update-winget.ps1 has no $StableSemVer pattern")
	}
	return regexp.MustCompile(string(m[1]))
}

// The Winget script cannot source semver.sh: its pattern must accept exactly
// the versions semver_is_stable accepts.
func TestWingetStablePatternAgreesWithSemver(t *testing.T) {
	pattern := wingetStablePattern(t)
	versions := []string{
		"0.0.0", "0.4.0", "0.4.1", "10.0.0", "99999999999999999999.0.0", "1.0.0+001", "1.0.0+exp.sha-5114f85", "1.0.0+-",
		"0.4.0-a8", "0.4.0-rc1", "1.0.0-rc.1", "1.0.0-rc.1+build", "1.0.0-0a", "0.4.0--", "1.0.0-x-y",
		"", "v0.4.0", "0.4", "0.4.0.1", "01.0.0", "0.04.0", "0.4.00", "0.4.0-", "0.4.0+", "1.0.0+a..b", "1.0.0+a+b",
		"0.4.0-é", " 0.4.0", "0.4.0 ", "1.0.0+é",
	}
	var queries []semverQuery
	for _, v := range versions {
		queries = append(queries, semverQuery{"semver_is_stable", v, ""})
	}
	for i, got := range runSemver(t, bashPath(t), nil, queries) {
		v := versions[i]
		if want := got.status == 0; pattern.MatchString(v) != want {
			t.Errorf("update-winget.ps1 accepts %q: %v; semver_is_stable: %v", v, pattern.MatchString(v), want)
		}
	}
	for _, v := range []string{"0.4.0\n", "0.4.0\r\n"} {
		if pattern.MatchString(v) {
			t.Errorf("update-winget.ps1 accepts %q", v)
		}
	}
}

func TestUpdateWingetRefusesAPreRelease(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("pwsh is required on CI")
		}
		t.Skip("pwsh is not installed")
	}
	script := filepath.Join(repoRoot(t), ".github", "scripts", "update-winget.ps1")
	for _, tag := range []string{"v0.4.0-rc1", "v0.4.0-a8", "v0.5.0-rc.1+meta", "v0.4"} {
		t.Run(tag, func(t *testing.T) {
			// PowerShell's error view colors and wraps a message at the
			// console width: print the exception's message as it is.
			runner := `try { & $env:WINGET_SCRIPT; exit 0 } catch { [Console]::Out.WriteLine($_.Exception.Message); exit 1 }`
			cmd := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", runner)
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(), "WINGET_SCRIPT="+script, "TAG="+tag, "GH_TOKEN=", "GITHUB_TOKEN=", "PACKAGE_BOT_TOKEN=")
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("TAG=%s: the script succeeded:\n%s", tag, out)
			}
			want := "Refusing a version that is not a stable SemVer release in the Winget channel: " + strings.TrimPrefix(tag, "v")
			if !strings.Contains(string(out), want) {
				t.Fatalf("TAG=%s: output lacks %q:\n%s", tag, want, out)
			}
		})
	}
}
