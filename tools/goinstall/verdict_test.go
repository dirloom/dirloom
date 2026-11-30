package main

import (
	"strings"
	"testing"
)

// The verdict follows the CTO's decision on A14 (v0.4.0-rc1 plan, §3.6).
func TestVerdictFollowsTheA14Decision(t *testing.T) {
	cases := []struct {
		name           string
		public, direct bool
		want           []string
		notWant        []string
	}{
		{
			name:    "the outcome of #103",
			public:  true,
			want:    []string{"This reproduces #103", "does not block the publication (G6)"},
			notWant: []string{"the result goes to the CTO"},
		},
		{
			name: "a failure in both modes, to compare with #103",
			want: []string{"Compare the failures above", "if they are those of #103", "otherwise the result goes to the CTO"},
		},
		{
			name:    "an install in both modes",
			public:  true,
			direct:  true,
			want:    []string{"does not reproduce #103", "the result goes to the CTO"},
			notWant: []string{"does not block the publication (G6)."},
		},
		{
			name:    "an install with direct only",
			direct:  true,
			want:    []string{"does not reproduce #103", "the result goes to the CTO"},
			notWant: []string{"does not block the publication (G6)."},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := verdict("v0.4.0-rc1", c.public, c.direct)
			for _, w := range append(c.want,
				"A14 is accepted for RC1",
				"`@latest` does not have to install v0.4.0-rc1",
				"is a condition of the stable `v0.4.0`") {
				if !strings.Contains(got, w) {
					t.Errorf("verdict lacks %q:\n%s", w, got)
				}
			}
			for _, w := range append(c.notWant, "A14 stays open", "explicit CTO arbitration") {
				if strings.Contains(got, w) {
					t.Errorf("verdict holds %q:\n%s", w, got)
				}
			}
		})
	}
}
