package plot

import (
	"strings"
	"testing"
)

func TestEvalLineMathAndTrig(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		hasEq   bool
		nonTriv bool
	}{
		{"2*sin(pi/6) =", "1", true, true},
		{"2*sin(pi/6)", "1", false, true},
		{"2 × (3 + 4) - √16 =", "10", true, true},
		{"sin(30°) =", "0.5", true, true},
		{"cos(60 deg)", "0.5", false, true},
		{"15% of 240 =", "36", true, true},
		{"200 * 15%", "30", false, true},
		{"- [ ] 2^10 =", "1024", true, true},
		{"• 3^2 + 4^2 =", "25", true, true},
		{"|3 - 10| =", "7", true, true},
		{"ln(e^3) =", "3", true, true},
		// Trivial or prose lines must not trigger suggestions.
		{"42", "", false, false},
		{"-5", "", false, false},
		{"I have 2 apples", "", false, false},
		{"e", "", false, false},
		{"1/0 =", "", false, false},
	}
	for _, tc := range cases {
		res, ok := EvalLine(tc.in, nil)
		if !tc.nonTriv {
			if ok && res.NonTrivial {
				t.Errorf("%q unexpectedly non-trivial: %+v", tc.in, res)
			}
			continue
		}
		if !ok || !res.NonTrivial {
			t.Fatalf("%q: got ok=%v res=%+v, want non-trivial %q", tc.in, ok, res, tc.want)
		}
		if res.Formatted != tc.want || res.HasEquals != tc.hasEq {
			t.Errorf("%q: got (%q, hasEq=%v), want (%q, hasEq=%v)", tc.in, res.Formatted, res.HasEquals, tc.want, tc.hasEq)
		}
	}
}

func TestEvalLineUnits(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"5 km to mi =", "3.106855961 mi"},
		{"12in in cm", "30.48 cm"},
		{"212 °F in °C =", "100 °C"},
		{"0 C to K", "273.15 K"},
		{"2.5 h to min =", "150 min"},
		{"10 m/s to km/h", "36 km/h"},
		{"180 deg to rad =", "3.141592654 rad"},
		{"2 GiB in MiB", "2048 MiB"},
		{"2m2 to cm2", "20000 cm²"},
		{"(10 + 5) kg to g", "15000 g"},
	}
	for _, tc := range cases {
		res, ok := EvalLine(tc.in, nil)
		if !ok || !res.NonTrivial {
			t.Fatalf("%q: failed to evaluate (ok=%v res=%+v)", tc.in, ok, res)
		}
		if res.Formatted != tc.want {
			t.Errorf("%q: got %q, want %q", tc.in, res.Formatted, tc.want)
		}
	}
}

func TestEvalDocumentTextMultiLine(t *testing.T) {
	src := "r = 5\narea = pi * r^2 =\n2 * r"
	got, label, ok := EvalDocumentText(src)
	if !ok {
		t.Fatal("expected multi-line evaluation")
	}
	if label != "= 78.53981634" {
		t.Errorf("label = %q", label)
	}
	wantLines := []string{
		"r = 5",
		"area = pi * r^2 = 78.53981634",
		"2 * r",
	}
	if got != strings.Join(wantLines, "\n") {
		t.Errorf("got:\n%s\nwant:\n%s", got, strings.Join(wantLines, "\n"))
	}

	// Already-evaluated text must not offer to re-evaluate.
	if _, _, ok := EvalDocumentText("2*sin(pi/6) = 1"); ok {
		t.Error("already-evaluated line should not re-trigger")
	}
	if _, _, ok := EvalDocumentText("5 km to mi = 3.106855961 mi"); ok {
		t.Error("already-evaluated unit line should not re-trigger")
	}
}
