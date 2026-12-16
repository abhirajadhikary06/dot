package plot

import (
	"math"
	"testing"
)

func TestCalculusAndAdvancedFuncs(t *testing.T) {
	rad := SciOpts{Angle: AngleRad}
	cases := []struct {
		src  string
		want float64
	}{
		{"deriv(x^3, 2)", 12},
		{"deriv(sin(x), 0)", 1},
		{"integ(x^2, 0, 3)", 9},
		{"integ(sin(x), 0, pi)", 2},
		{"sum(k^2, 1, 5)", 55},
		{"prod(k, 1, 5)", 120},
		{"gcd(48, 18)", 6},
		{"lcm(12, 18)", 36},
		{"logb(2, 32)", 5},
		{"hypot(3, 4)", 5},
	}
	for _, tc := range cases {
		got, err := EvalSci(tc.src, rad)
		if err != nil {
			t.Fatalf("%q: err %v", tc.src, err)
		}
		if math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("%q: got %v, want %v", tc.src, got, tc.want)
		}
	}
}

func TestEngNotationSolversAndStats(t *testing.T) {
	if got := FormatEngNotation(29132.7); got != "29.1327e+3" {
		t.Errorf("eng(29132.7) = %q", got)
	}
	if got := FormatEngNotation(0.0045); got != "4.5e-3" {
		t.Errorf("eng(0.0045) = %q", got)
	}
	if got := SolveQuadratic(1, -5, 6); got != "x₁ = 3,  x₂ = 2" {
		t.Errorf("quad = %q", got)
	}
	if got := SolveQuadratic(1, 0, 1); got != "x = 0 ± 1i" {
		t.Errorf("quad complex = %q", got)
	}
	x, y, err := SolveLinear2(2, 1, 5, 1, -1, 1)
	if err != nil || math.Abs(x-2) > 1e-9 || math.Abs(y-1) > 1e-9 {
		t.Fatalf("linear2 = (%v, %v, %v)", x, y, err)
	}
	r, err := SolveRoot("cos(x) - x = 0", 0.7, AngleRad)
	if err != nil || math.Abs(r-0.7390851332) > 1e-7 {
		t.Fatalf("SolveRoot = (%v, %v)", r, err)
	}
	data, err := ParseDataList("10, 20, 30, 40")
	if err != nil {
		t.Fatal(err)
	}
	st, err := ComputeStats(data)
	if err != nil || st.Mean != 25 || st.Median != 25 || st.Count != 4 {
		t.Fatalf("ComputeStats = %+v, %v", st, err)
	}
}
