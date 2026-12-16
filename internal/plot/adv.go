package plot

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
)

// FormatEngNotation formats val in engineering notation where the exponent is a
// multiple of 3 (e.g. 29.1327e+0, 450e-6, 1.25e+3).
func FormatEngNotation(val float64) string {
	if math.Abs(val) < 1e-12 {
		return "0e+0"
	}
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	exp := int(math.Floor(math.Log10(val)))
	eng := exp - ((exp%3 + 3) % 3)
	mant := val / math.Pow10(eng)
	if math.Abs(mant-1000) < 1e-9 {
		mant = 1
		eng += 3
	}
	ms := strconv.FormatFloat(mant, 'g', 8, 64)
	if eng >= 0 {
		return fmt.Sprintf("%s%se+%d", sign, ms, eng)
	}
	return fmt.Sprintf("%s%se%d", sign, ms, eng)
}

func sciGCD(a, b float64) (float64, error) {
	if a != math.Trunc(a) || b != math.Trunc(b) {
		return 0, fmt.Errorf("integers only")
	}
	ai, bi := int64(math.Abs(a)), int64(math.Abs(b))
	for bi != 0 {
		ai, bi = bi, ai%bi
	}
	return float64(ai), nil
}

func sciLCM(a, b float64) (float64, error) {
	g, err := sciGCD(a, b)
	if err != nil {
		return 0, err
	}
	if g == 0 {
		return 0, nil
	}
	return math.Abs(a*b) / g, nil
}

// evalSciTokens evaluates a pre-lexed token slice with the given options.
func evalSciTokens(toks []token, opts SciOpts) (float64, error) {
	if len(toks) == 0 {
		return 0, fmt.Errorf("empty")
	}
	if opts.Rand == nil {
		opts.Rand = rand.Float64
	}
	p := &sciParser{toks: toks, opts: opts}
	v, err := p.expr()
	if err != nil {
		return 0, err
	}
	if !p.done() {
		return 0, fmt.Errorf("unexpected %q", p.peek().text)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("math error")
	}
	return v, nil
}

// callCalculus handles deriv(expr, x0), integ(expr, a, b), sum(expr, k0, k1),
// and prod(expr, k0, k1).
func (p *sciParser) callCalculus(name string) (float64, error) {
	if !p.isOp("(") {
		return 0, fmt.Errorf("expected ( after %s", name)
	}
	p.pos++
	start := p.pos
	depth := 0
	for !p.done() {
		if p.isOp("(") {
			depth++
		} else if p.isOp(")") {
			if depth == 0 {
				break
			}
			depth--
		} else if p.isOp(",") && depth == 0 {
			break
		}
		p.pos++
	}
	if !p.isOp(",") {
		return 0, fmt.Errorf("expected , in %s(expr, ...)", name)
	}
	exprToks := p.toks[start:p.pos]
	p.pos++ // skip ','

	a, err := p.expr()
	if err != nil {
		return 0, err
	}
	evalAt := func(x float64) (float64, error) {
		o := p.opts
		o.HasX, o.X = true, x
		return evalSciTokens(exprToks, o)
	}

	if name == "deriv" {
		if !p.isOp(")") {
			return 0, fmt.Errorf("missing )")
		}
		p.pos++
		return numDeriv(evalAt, a)
	}

	if !p.isOp(",") {
		return 0, fmt.Errorf("expected second , in %s(expr, a, b)", name)
	}
	p.pos++
	b, err := p.expr()
	if err != nil {
		return 0, err
	}
	if !p.isOp(")") {
		return 0, fmt.Errorf("missing )")
	}
	p.pos++

	switch name {
	case "integ":
		return numInteg(evalAt, a, b)
	case "sum":
		return discreteAccum(evalAt, a, b, true)
	case "prod":
		return discreteAccum(evalAt, a, b, false)
	}
	return 0, fmt.Errorf("unknown %q", name)
}

func numDeriv(f func(float64) (float64, error), x float64) (float64, error) {
	h := 1e-4 * max(1, math.Abs(x))
	y1, e1 := f(x - 2*h)
	y2, e2 := f(x - h)
	y3, e3 := f(x + h)
	y4, e4 := f(x + 2*h)
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
		return 0, fmt.Errorf("domain error")
	}
	return (y1 - 8*y2 + 8*y3 - y4) / (12 * h), nil
}

func numInteg(f func(float64) (float64, error), a, b float64) (float64, error) {
	if a == b {
		return 0, nil
	}
	sign := 1.0
	if a > b {
		a, b = b, a
		sign = -1
	}
	const n = 200 // composite Simpson's rule (200 subintervals)
	h := (b - a) / n
	fa, err := f(a)
	if err != nil {
		return 0, err
	}
	fb, err := f(b)
	if err != nil {
		return 0, err
	}
	sum := fa + fb
	for i := 1; i < n; i++ {
		y, err := f(a + float64(i)*h)
		if err != nil {
			return 0, err
		}
		if i%2 == 0 {
			sum += 2 * y
		} else {
			sum += 4 * y
		}
	}
	return sign * sum * h / 3, nil
}

func discreteAccum(f func(float64) (float64, error), a, b float64, isSum bool) (float64, error) {
	start, end := int(math.Round(a)), int(math.Round(b))
	if end < start {
		if isSum {
			return 0, nil
		}
		return 1, nil
	}
	if end-start > 100000 {
		return 0, fmt.Errorf("range too large")
	}
	acc := 0.0
	if !isSum {
		acc = 1.0
	}
	for k := start; k <= end; k++ {
		v, err := f(float64(k))
		if err != nil {
			return 0, err
		}
		if isSum {
			acc += v
		} else {
			acc *= v
		}
	}
	return acc, nil
}

// ---- equation solvers ----

// SolveQuadratic solves a*x^2 + b*x + c = 0 and returns formatted roots.
func SolveQuadratic(a, b, c float64) string {
	if math.Abs(a) < 1e-12 {
		if math.Abs(b) < 1e-12 {
			if math.Abs(c) < 1e-12 {
				return "All real x"
			}
			return "No solution"
		}
		return "x = " + FormatSciResult(-c/b)
	}
	disc := b*b - 4*a*c
	if math.Abs(disc) < 1e-12*max(1, b*b) {
		r := -b / (2 * a)
		return "x = " + FormatSciResult(r) + " (double)"
	}
	if disc > 0 {
		sd := math.Sqrt(disc)
		r1 := (-b + sd) / (2 * a)
		r2 := (-b - sd) / (2 * a)
		return fmt.Sprintf("x₁ = %s,  x₂ = %s", FormatSciResult(r1), FormatSciResult(r2))
	}
	re := -b / (2 * a)
	im := math.Sqrt(-disc) / math.Abs(2*a)
	return fmt.Sprintf("x = %s ± %si", FormatSciResult(re), FormatSciResult(im))
}

// SolveLinear2 solves a1*x + b1*y = c1 and a2*x + b2*y = c2.
func SolveLinear2(a1, b1, c1, a2, b2, c2 float64) (x, y float64, err error) {
	det := a1*b2 - a2*b1
	if math.Abs(det) < 1e-12 {
		return 0, 0, fmt.Errorf("no unique solution (det = 0)")
	}
	x = (c1*b2 - c2*b1) / det
	y = (a1*c2 - a2*c1) / det
	return x, y, nil
}

// SolveRoot finds a root of expr (either "f(x)" or "lhs = rhs") starting from guess.
func SolveRoot(expr string, guess float64, angle AngleMode) (float64, error) {
	s := strings.TrimSpace(expr)
	if s == "" {
		return 0, fmt.Errorf("enter an equation in x")
	}
	if eq := strings.IndexByte(s, '='); eq >= 0 {
		lhs := strings.TrimSpace(s[:eq])
		rhs := strings.TrimSpace(s[eq+1:])
		if lhs == "" || rhs == "" {
			return 0, fmt.Errorf("incomplete equation")
		}
		s = "(" + lhs + ")-(" + rhs + ")"
	}
	toks, err := lexSci(s)
	if err != nil {
		return 0, err
	}
	f := func(x float64) (float64, error) {
		return evalSciTokens(toks, SciOpts{Angle: angle, HasX: true, X: x})
	}
	x := guess
	for range 80 {
		fx, err := f(x)
		if err != nil {
			return 0, err
		}
		if math.Abs(fx) <= 1e-11 {
			return x, nil
		}
		df, err := numDeriv(f, x)
		if err != nil || math.Abs(df) < 1e-14 {
			x += 0.1
			continue
		}
		step := fx / df
		// Damp large steps to keep Newton well-behaved.
		if math.Abs(step) > 10 {
			step = math.Copysign(10, step)
		}
		x -= step
		if math.Abs(step) <= 1e-12*max(1, math.Abs(x)) {
			if fx2, err := f(x); err == nil && math.Abs(fx2) < 1e-7 {
				return x, nil
			}
		}
	}
	if fx, err := f(x); err == nil && math.Abs(fx) < 1e-6 {
		return x, nil
	}
	return 0, fmt.Errorf("did not converge from x₀=%s", FormatSciResult(guess))
}

// ---- statistics ----

// StatsResult holds descriptive statistics for a dataset.
type StatsResult struct {
	Count     int
	Sum       float64
	SumSq     float64
	Mean      float64
	Median    float64
	PopStd    float64
	SampleStd float64
	Variance  float64
	Min       float64
	Max       float64
}

// ParseDataList parses numbers separated by commas, spaces, or newlines.
func ParseDataList(src string) ([]float64, error) {
	fields := strings.FieldsFunc(src, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	if len(fields) == 0 {
		return nil, fmt.Errorf("enter numbers separated by spaces or commas")
	}
	out := make([]float64, 0, len(fields))
	for _, f := range fields {
		v, err := EvalSci(f, SciOpts{})
		if err != nil {
			return nil, fmt.Errorf("bad value %q", f)
		}
		out = append(out, v)
	}
	return out, nil
}

// ComputeStats calculates descriptive statistics over data.
func ComputeStats(data []float64) (StatsResult, error) {
	n := len(data)
	if n == 0 {
		return StatsResult{}, fmt.Errorf("no data")
	}
	sorted := slices.Clone(data)
	slices.Sort(sorted)
	var sum, sumSq float64
	for _, v := range data {
		sum += v
		sumSq += v * v
	}
	mean := sum / float64(n)
	var ss float64
	for _, v := range data {
		d := v - mean
		ss += d * d
	}
	med := sorted[n/2]
	if n%2 == 0 {
		med = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	popVar := ss / float64(n)
	sampVar := popVar
	if n > 1 {
		sampVar = ss / float64(n-1)
	}
	return StatsResult{
		Count:     n,
		Sum:       sum,
		SumSq:     sumSq,
		Mean:      mean,
		Median:    med,
		PopStd:    math.Sqrt(popVar),
		SampleStd: math.Sqrt(sampVar),
		Variance:  sampVar,
		Min:       sorted[0],
		Max:       sorted[n-1],
	}, nil
}
