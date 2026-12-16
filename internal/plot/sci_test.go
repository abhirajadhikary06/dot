package plot

import (
	"math"
	"testing"
)

func TestEvalSciAnglesAndFunctions(t *testing.T) {
	deg := SciOpts{Angle: AngleDeg, Ans: 10, Mem: 5, Rand: func() float64 { return 0.25 }}
	rad := SciOpts{Angle: AngleRad}
	grad := SciOpts{Angle: AngleGrad}

	cases := []struct {
		src  string
		opts SciOpts
		want string
	}{
		{"sin(30)", deg, "0.5"},
		{"cos(60)", deg, "0.5"},
		{"asin(0.5)", deg, "30"},
		{"sin(pi/6)", rad, "0.5"},
		{"sin(50)", grad, "0.7071067812"},
		{"5!", deg, "120"},
		{"nCr(10, 3)", deg, "120"},
		{"10 nPr 2", deg, "90"},
		{"17 mod 5", deg, "2"},
		{"nroot(3, 27)", deg, "3"},
		{"3 ʸ√ 64", deg, "4"},
		{"Ans * 2 + M", deg, "25"},
		{"rand() * 8", deg, "2"},
		{"200 * 15%", deg, "30"},
		{"2.5×10^3 + 500", deg, "3000"},
		{"log(1000) + ln(e^2)", deg, "5"},
		{"asinh(0) + cosh(0)", deg, "1"},
	}
	for _, tc := range cases {
		v, err := EvalSci(tc.src, tc.opts)
		if err != nil {
			t.Fatalf("%q: unexpected err %v", tc.src, err)
		}
		if got := FormatSciResult(v); got != tc.want {
			t.Errorf("%q: got %q, want %q", tc.src, got, tc.want)
		}
	}

	if _, err := EvalSci("1/0", deg); err == nil {
		t.Error("expected divide by zero error")
	}
	if _, err := EvalSci("(-1)!", deg); err == nil {
		t.Error("expected negative factorial error")
	}
}

func TestFormatFraction(t *testing.T) {
	cases := []struct {
		val  float64
		want string
		ok   bool
	}{
		{0.75, "3/4", true},
		{-0.125, "-1/8", true},
		{1.0 / 3.0, "1/3", true},
		{2.5, "5/2", true},
		{7, "7", true},
		{math.Pi, "", false},
	}
	for _, tc := range cases {
		got, ok := FormatFraction(tc.val)
		if ok != tc.ok || got != tc.want {
			t.Errorf("FormatFraction(%v) = (%q, %v), want (%q, %v)", tc.val, got, ok, tc.want, tc.ok)
		}
	}
}

func TestEvalBaseNAndUnits(t *testing.T) {
	if v, err := EvalBaseN("FF & 0F + 1", 16); err != nil || v != 16 {
		t.Fatalf("hex: got (%d, %v), want 16", v, err)
	}
	if v, err := EvalBaseN("1010 XOR 1100", 2); err != nil || v != 6 {
		t.Fatalf("bin: got (%d, %v), want 6", v, err)
	}
	if v, err := EvalBaseN("1 << 4", 10); err != nil || v != 16 {
		t.Fatalf("shift: got (%d, %v), want 16", v, err)
	}
	if v, ok := ConvertUnit(100, "°C", "°F"); !ok || math.Abs(v-212) > 1e-9 {
		t.Fatalf("ConvertUnit C->F = (%v, %v)", v, ok)
	}
}
