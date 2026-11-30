package main

import (
	"strings"
	"testing"
)

// checkResults returns the outcomes of every step in both modes, with the
// named install and the @latest install of each mode as given.
func checkResults(version string, publicNamed, directNamed bool) map[string][]outcome {
	results := map[string][]outcome{}
	named := len(steps(version)) - 2
	for _, m := range checkModes {
		o := make([]outcome, len(steps(version)))
		for i := range o {
			o[i] = outcome{exit: 0, summary: "step " + m.name, ok: true}
		}
		ok := publicNamed
		if m.name == "direct" {
			ok = directNamed
		}
		o[named] = outcome{exit: 1, summary: "named " + m.name, ok: ok}
		if ok {
			o[named].exit = 0
		}
		o[named+1] = outcome{exit: 1, summary: "LATEST-" + m.name, ok: false}
		results[m.name] = o
	}
	return results
}

// The verdict follows the CTO's decision on A14 (v0.4.0-rc1 plan, §3.6).
func TestCheckVerdictFollowsTheA14Decision(t *testing.T) {
	const version = "v0.4.0-rc1"
	cases := []struct {
		name           string
		public, direct bool
		pass           bool
		want           []string
		notWant        []string
	}{
		{
			name:    "the outcome #103 predicts for a proxy listing the zippable tags only",
			public:  true,
			want:    []string{"as #103 (`e283d22`) predicts for a proxy that lists the zippable tags only", "Compare the `GOPROXY=direct` failure", "columns \"proxy listing the zippable tags only, then direct\"", "if they are those of #103, the outcome does not block G6; otherwise it goes to the CTO"},
			notWant: []string{"does not block G6.", "installs in neither mode"},
		},
		{
			name:    "the outcome #103 predicts for a proxy listing every tag",
			want:    []string{"installs in neither mode, as #103 (`e283d22`) predicts for a proxy that lists every tag", "Compare the failures", "columns \"proxy listing every tag, then direct\"", "if they are those of #103, the outcome does not block G6; otherwise it goes to the CTO"},
			notWant: []string{"does not block G6.", "zippable tags only"},
		},
		{
			name:    "an install in both modes",
			public:  true,
			direct:  true,
			pass:    true,
			want:    []string{"installs in both modes. This does not reproduce #103", "the outcome goes to the CTO"},
			notWant: []string{"Compare", "if they are those of #103"},
		},
		{
			name:    "an install with direct only",
			direct:  true,
			want:    []string{"installs with `GOPROXY=direct` and not through the public proxy", "the outcome goes to the CTO"},
			notWant: []string{"Compare", "if they are those of #103"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, pass := checkVerdict(version, checkResults(version, c.public, c.direct))
			if pass != c.pass {
				t.Errorf("pass %v, want %v: check exits 1 unless the named version installs in both modes", pass, c.pass)
			}
			want := append([]string{
				"A14 is accepted for RC1 (plan §3.6): an outcome that reproduces #103 does not block G6, and any other outcome goes to the CTO.",
				"`@latest` does not have to install v0.4.0-rc1.",
				"Restoring `go install` is a validation condition of the stable `v0.4.0`.",
				// The @latest rows come from the @latest step of each mode.
				"`GOPROXY=https://proxy.golang.org,direct`: `go install …@latest` exits 1: LATEST-public.",
				"`GOPROXY=direct`: `go install …@latest` exits 1: LATEST-direct.",
			}, c.want...)
			for _, w := range want {
				if !strings.Contains(got, w) {
					t.Errorf("verdict lacks %q:\n%s", w, got)
				}
			}
			for _, mode := range []struct {
				title string
				ok    bool
			}{{"`GOPROXY=https://proxy.golang.org,direct`", c.public}, {"`GOPROXY=direct`", c.direct}} {
				state := "**does not install**"
				if mode.ok {
					state = "**installs**"
				}
				if line := mode.title + ": `go install …@v0.4.0-rc1` " + state + "."; !strings.Contains(got, line) {
					t.Errorf("verdict lacks %q:\n%s", line, got)
				}
			}
			for _, w := range append(c.notWant, "A14 stays open", "explicit CTO arbitration", "`@latest` included") {
				if strings.Contains(got, w) {
					t.Errorf("verdict holds %q:\n%s", w, got)
				}
			}
		})
	}
}
