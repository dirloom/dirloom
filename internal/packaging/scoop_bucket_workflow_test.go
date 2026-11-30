package packaging_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bucketFakeTools stand in for every external program that the run script of
// the bucket workflow seed calls, so that the real script runs end to end
// without the network, a token, a Git repository or Python. Each call is
// appended to $FAKE_LOG.
var bucketFakeTools = map[string]string{
	"gh": `#!/usr/bin/env bash
echo "gh $* [token=${GH_TOKEN:-}]" >>"$FAKE_LOG"
case "$1 $2" in
"api repos/dirloom/dirloom/releases/latest")
  echo '{"payload": "read by the fake python3"}'
  ;;
"pr list")
  echo "${FAKE_PR_COUNT:-0}"
  ;;
"release download")
  pattern="" dir=""
  while [[ $# -gt 0 ]]; do
    case "$1" in
    --pattern) pattern="$2"; shift ;;
    --dir) dir="$2"; shift ;;
    esac
    shift
  done
  if [[ "$pattern" == checksums.txt ]]; then
    printf '%s  %s\n%s  %s\n' "$HASH_X64" dirloom_Windows_x86_64.zip "$HASH_ARM" dirloom_Windows_arm64.zip >"$dir/checksums.txt"
  else
    : >"$dir/$pattern"
  fi
  ;;
esac
`,
	"git": `#!/usr/bin/env bash
echo "git $*" >>"$FAKE_LOG"
if [[ "$1" == diff ]]; then
  exit 1 # the manifest changed
fi
`,
	// The fake sha256sum prints the hash that checksums.txt lists, unless
	// FAKE_ACTUAL_X64 gives the archive another one.
	"sha256sum": `#!/usr/bin/env bash
for f in "$@"; do
  case "$f" in
  *x86_64.zip) echo "${FAKE_ACTUAL_X64:-$HASH_X64}  $f" ;;
  *arm64.zip) echo "$HASH_ARM  $f" ;;
  esac
done
`,
	"unzip": `#!/usr/bin/env bash
echo "  1  2026-11-28 00:00   dirloom.exe"
`,
	// The fake python3 answers the four questions the script asks, as Python
	// prints them: the draft and prerelease flags of the latest release, its
	// tag, and the version of dirloom.json (None for a null version).
	"python3": `#!/usr/bin/env bash
if [[ "$1" == -c ]]; then
  case "$2" in
  *'["draft"]'*) cat >/dev/null; echo "$FAKE_DRAFT" ;;
  *'["prerelease"]'*) cat >/dev/null; echo "$FAKE_PRERELEASE" ;;
  *'["tag_name"]'*) cat >/dev/null; echo "$FAKE_TAG" ;;
  *'get("version"'*)
    if grep -q '"version": null' dirloom.json; then
      echo None
    else
      sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' dirloom.json
    fi
    ;;
  *) echo "unexpected python3 -c $2" >&2; exit 98 ;;
  esac
elif [[ "$1" == - ]]; then
  cat >"$FAKE_LOG.py"
  echo "python3 write manifest" >>"$FAKE_LOG"
fi
`,
}

// bucketRunScript returns the run script of the step "Build an idempotent
// version branch" of the bucket workflow seed, without its indentation.
func bucketRunScript(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "packaging", "scoop", "update.yml"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
	const indent = "          "
	var script []string
	step, inRun := false, false
	for _, line := range lines {
		switch {
		case strings.TrimSpace(line) == "- name: Build an idempotent version branch":
			step = true
		case step && line == "        run: |":
			inRun = true
		case inRun && strings.HasPrefix(line, "      - "):
			inRun = false
			step = false
		case inRun:
			if line != "" && !strings.HasPrefix(line, indent) {
				inRun = false
				step = false
				continue
			}
			script = append(script, strings.TrimPrefix(line, indent))
		}
	}
	if len(script) == 0 {
		t.Fatal("packaging/scoop/update.yml: no run script in the step \"Build an idempotent version branch\"")
	}
	return strings.Join(script, "\n") + "\n"
}

// The scenarios of dirloom/scoop-bucket#11, run on the seed: only a newer
// stable release moves the manifest, and every refusal comes before any
// download.
func TestScoopBucketWorkflowScenarios(t *testing.T) {
	cases := []struct {
		name, current, tag, prerelease, prCount string
		status                                  int
		output                                  string
		updates                                 bool
	}{
		{"rc to stable (A6)", "0.4.0-rc1", "v0.4.0", "False", "0", 0, "", true},
		{"stable after stable", "0.3.3", "v0.4.0", "False", "0", 0, "", true},
		{"patch", "0.4.0", "v0.4.1", "False", "0", 0, "", true},
		{"already there", "0.4.0", "v0.4.0", "False", "0", 0, "Scoop manifest already at 0.4.0", false},
		{"patch regression", "0.4.1", "v0.4.0", "False", "0", 1, "Refusing to move Scoop from 0.4.1 to 0.4.0: not a newer SemVer version", false},
		{"pre-release flagged", "0.3.3", "v0.4.0-rc1", "True", "0", 1, "Latest GitHub Release is not a published stable release.", false},
		{"pre-release not flagged", "0.3.3", "v0.4.0-rc1", "False", "0", 1, "Refusing a pre-release in the Scoop channel: 0.4.0-rc1", false},
		{"tag not SemVer", "0.3.3", "v0.4", "False", "0", 1, "Not a SemVer 2.0.0 version: 0.4", false},
		{"manifest without version", "", "v0.4.0", "False", "0", 1, "Refusing to update Scoop: dirloom.json has no version", false},
		{"stable with build metadata", "0.3.3", "v0.4.0+meta", "False", "0", 0, "", true},
		{"equal precedence with build metadata", "0.4.0", "v0.4.0+meta", "False", "0", 1, "not a newer SemVer version", false},
		{"manifest version null", "NULL", "v0.4.0", "False", "0", 2, "not a SemVer 2.0.0 version: 'None'", false},
		{"manifest version with a v", "v0.4.0", "v0.4.1", "False", "0", 2, "not a SemVer 2.0.0 version: 'v0.4.0'", false},
		{"PR already open", "0.3.3", "v0.4.0", "False", "1", 0, "Scoop PR already open for 0.4.0", false},
		// The only refusal that comes after the downloads: the x86_64 archive
		// does not have the hash that checksums.txt lists.
		{"checksum mismatch", "0.3.3", "v0.4.0", "False", "0", 1, "", false},
	}
	bin := t.TempDir()
	for name, body := range bucketFakeTools {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(t.TempDir(), "step.sh")
	if err := os.WriteFile(script, []byte(bucketRunScript(t)), 0o644); err != nil {
		t.Fatal(err)
	}
	// Fail rather than reach a real gh, git or Python if the fakes do not
	// shadow them.
	runner := `set -u
PATH="$(cd "$FAKE_BIN" && pwd):$PATH"
for tool in gh git sha256sum unzip python3; do
  case "$(command -v "$tool")" in
  "$(cd "$FAKE_BIN" && pwd)/$tool") ;;
  *) echo "fake $tool is not first on PATH: $(command -v "$tool")"; exit 99 ;;
  esac
done
exec bash "$1"`
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			bucket := t.TempDir()
			manifest := `{
  "version": "` + c.current + `",
  "architecture": {"64bit": {"url": "", "hash": ""}, "arm64": {"url": "", "hash": ""}}
}
`
			if c.current == "NULL" {
				manifest = strings.Replace(manifest, `"version": "NULL"`, `"version": null`, 1)
			}
			if err := os.WriteFile(filepath.Join(bucket, "dirloom.json"), []byte(manifest), 0o644); err != nil {
				t.Fatal(err)
			}
			logPath := filepath.Join(t.TempDir(), "calls.log")
			cmd := bashCommand(t, "-c", runner, "bucket-runner", filepath.ToSlash(script))
			cmd.Dir = bucket
			cmd.Env = append(os.Environ(),
				"FAKE_BIN="+filepath.ToSlash(bin),
				"FAKE_LOG="+filepath.ToSlash(logPath),
				"FAKE_DRAFT=False",
				"FAKE_PRERELEASE="+c.prerelease,
				"FAKE_TAG="+c.tag,
				"FAKE_PR_COUNT="+c.prCount,
				"HASH_X64="+strings.Repeat("a", 64),
				"HASH_ARM="+strings.Repeat("b", 64),
				"SOURCE_GH_TOKEN=fake-source-token-for-tests",
				"APP_GH_TOKEN=fake-app-token-for-tests",
				// mktemp -d of the script then stays in this test's directory.
				"TMPDIR="+filepath.ToSlash(t.TempDir()),
			)
			if c.name == "checksum mismatch" {
				cmd.Env = append(cmd.Env, "FAKE_ACTUAL_X64="+strings.Repeat("c", 64))
			}
			out, err := cmd.CombinedOutput()
			status := 0
			if err != nil {
				status = cmd.ProcessState.ExitCode()
			}
			if status == 99 {
				if os.Getenv("CI") != "" {
					t.Fatalf("cannot shadow the real tools on CI: %s", out)
				}
				t.Skipf("cannot shadow the real tools: %s", out)
			}
			if status != c.status {
				t.Fatalf("exit status %d, want %d\n%s", status, c.status, out)
			}
			if c.output != "" && !strings.Contains(string(out), c.output) {
				t.Fatalf("output lacks %q:\n%s", c.output, out)
			}
			logBody, _ := os.ReadFile(logPath)
			calls := string(logBody)
			wrote := strings.Contains(calls, "python3 write manifest")
			opened := strings.Contains(calls, "gh pr create")
			if wrote != c.updates || opened != c.updates {
				t.Fatalf("manifest written %v, PR opened %v, want %v\n--- calls ---\n%s--- output ---\n%s",
					wrote, opened, c.updates, calls, out)
			}
			wantDownload := c.updates || c.name == "checksum mismatch"
			if downloaded := strings.Contains(calls, "gh release download"); downloaded != wantDownload {
				t.Fatalf("release downloaded %v, want %v: a refusal must come before any download\n--- calls ---\n%s",
					downloaded, wantDownload, calls)
			}
			// The release is read with the workflow token, the bucket written
			// with the App token.
			for _, line := range strings.Split(strings.TrimSpace(calls), "\n") {
				var want string
				switch {
				case strings.HasPrefix(line, "gh api "), strings.HasPrefix(line, "gh release download "):
					want = "[token=fake-source-token-for-tests]"
				case strings.HasPrefix(line, "gh pr "):
					want = "[token=fake-app-token-for-tests]"
				default:
					continue
				}
				if !strings.HasSuffix(line, want) {
					t.Errorf("%q does not run with %s", line, want)
				}
			}
			if c.updates {
				program, err := os.ReadFile(logPath + ".py")
				if err != nil {
					t.Fatal(err)
				}
				version := strings.TrimPrefix(c.tag, "v")
				download := "https://github.com/dirloom/dirloom/releases/download/" + c.tag + "/"
				for _, want := range []string{
					`manifest["version"] = "` + version + `"`,
					`manifest["architecture"]["64bit"]["url"] = "` + download + `dirloom_Windows_x86_64.zip"`,
					`manifest["architecture"]["64bit"]["hash"] = "` + strings.Repeat("a", 64) + `"`,
					`manifest["architecture"]["arm64"]["url"] = "` + download + `dirloom_Windows_arm64.zip"`,
					`manifest["architecture"]["arm64"]["hash"] = "` + strings.Repeat("b", 64) + `"`,
				} {
					if !strings.Contains(string(program), want) {
						t.Errorf("the manifest writer lacks %s:\n%s", want, program)
					}
				}
			}
		})
	}
}
