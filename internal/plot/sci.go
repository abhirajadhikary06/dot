package plot

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"unicode"
)

// AngleMode controls how trigonometric functions interpret and return angles.
type AngleMode int

const (
	AngleDeg AngleMode = iota
	AngleRad
	AngleGrad
)

func (m AngleMode) String() string {
	switch m {
	case AngleRad:
		return "RAD"
	case AngleGrad:
		return "GRAD"
	default:
		return "DEG"
	}
}

func (m AngleMode) toRad(x float64) float64 {
	switch m {
	case AngleDeg:
		return x * math.Pi / 180
	case AngleGrad:
		return x * math.Pi / 200
	default:
		return x
	}
}

func (m AngleMode) fromRad(x float64) float64 {
	switch m {
	case AngleDeg:
		return x * 180 / math.Pi
	case AngleGrad:
		return x * 200 / math.Pi
	default:
		return x
	}
}

// SciOpts supplies calculator state for EvalSci.
type SciOpts struct {
	Angle AngleMode
	Ans   float64
	Mem   float64
	Rand  func() float64
	HasX  bool
	X     float64
}

// EvalSci evaluates a scientific calculator expression supporting DEG/RAD/GRAD
// trig, hyperbolic/inverse trig, logs, powers, roots, factorials (!), %,
// nCr/nPr, mod, Ans, M, and rand.
func EvalSci(src string, opts SciOpts) (float64, error) {
	s := strings.TrimSpace(src)
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	// Strip a trailing "=" if entered from keyboard.
	s = strings.TrimSpace(strings.TrimSuffix(s, "="))
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	toks, err := lexSci(s)
	if err != nil {
		return 0, err
	}
	if len(toks) == 0 {
		return 0, fmt.Errorf("empty")
	}
	if opts.Rand == nil {
		opts.Rand = rand.Float64
	}
	p := &sciParser{toks: toks, opts: opts}
	val, err := p.expr()
	if err != nil {
		return 0, err
	}
	if !p.done() {
		return 0, fmt.Errorf("unexpected %q", p.peek().text)
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, fmt.Errorf("math error")
	}
	return val, nil
}

// FormatSciResult formats a scientific calculator result cleanly, trimming
// floating-point noise near integers and zero.
func FormatSciResult(val float64) string {
	return formatCalcResult(val, "")
}

// FormatSciNotation formats val in normalized scientific notation (e.g. 2.913274e+1).
func FormatSciNotation(val float64) string {
	if math.Abs(val) < 1e-12 {
		return "0e+0"
	}
	s := strconv.FormatFloat(val, 'e', 6, 64)
	if idx := strings.IndexByte(s, 'e'); idx > 0 {
		mant := strings.TrimRight(strings.TrimRight(s[:idx], "0"), ".")
		return mant + s[idx:]
	}
	return s
}

// EvalBaseN evaluates a 64-bit integer expression in base 2, 8, 10, or 16
// supporting +, -, *, /, %, &, |, ^, ~, <<, >>, AND, OR, XOR, NOT, and ( ).
func EvalBaseN(src string, base int) (int64, error) {
	if base != 2 && base != 8 && base != 10 && base != 16 {
		return 0, fmt.Errorf("bad base %d", base)
	}
	toks, err := lexBaseN(src, base)
	if err != nil {
		return 0, err
	}
	if len(toks) == 0 {
		return 0, fmt.Errorf("empty")
	}
	p := &baseNParser{toks: toks}
	v, err := p.orExpr()
	if err != nil {
		return 0, err
	}
	if !p.done() {
		return 0, fmt.Errorf("unexpected %q", p.peek().text)
	}
	return v, nil
}

type bnTok struct {
	isNum bool
	num   int64
	text  string
}

func lexBaseN(s string, base int) ([]bnTok, error) {
	s = strings.NewReplacer("×", "*", "÷", "/", "−", "-", "–", "-").Replace(strings.ToUpper(s))
	var out []bnTok
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '_':
			i++
		case i+1 < len(s) && (s[i:i+2] == "<<" || s[i:i+2] == ">>"):
			out = append(out, bnTok{text: s[i : i+2]})
			i += 2
		case strings.ContainsRune("+-*/%&|^~()", rune(c)):
			out = append(out, bnTok{text: string(c)})
			i++
		case isBaseDigit(c, base) || (base != 16 && (c >= 'A' && c <= 'Z')):
			j := i
			for j < len(s) && ((s[j] >= '0' && s[j] <= '9') || (s[j] >= 'A' && s[j] <= 'Z')) {
				j++
			}
			word := s[i:j]
			switch word {
			case "AND", "OR", "XOR", "NOT", "MOD":
				out = append(out, bnTok{text: word})
			default:
				v, err := strconv.ParseInt(word, base, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid base-%d %q", base, word)
				}
				out = append(out, bnTok{isNum: true, num: v, text: word})
			}
			i = j
		default:
			return nil, fmt.Errorf("unexpected %q", string(c))
		}
	}
	return out, nil
}

func isBaseDigit(c byte, base int) bool {
	if c >= '0' && c <= '9' {
		return int(c-'0') < base
	}
	if base == 16 && c >= 'A' && c <= 'F' {
		return true
	}
	return false
}

type baseNParser struct {
	toks []bnTok
	pos  int
}

func (p *baseNParser) done() bool { return p.pos >= len(p.toks) }
func (p *baseNParser) peek() bnTok {
	if p.done() {
		return bnTok{}
	}
	return p.toks[p.pos]
}
func (p *baseNParser) is(s string) bool { return !p.done() && !p.peek().isNum && p.peek().text == s }

func (p *baseNParser) orExpr() (int64, error) {
	v, err := p.xorExpr()
	if err != nil {
		return 0, err
	}
	for p.is("|") || p.is("OR") {
		p.pos++
		r, err := p.xorExpr()
		if err != nil {
			return 0, err
		}
		v |= r
	}
	return v, nil
}

func (p *baseNParser) xorExpr() (int64, error) {
	v, err := p.andExpr()
	if err != nil {
		return 0, err
	}
	for p.is("^") || p.is("XOR") {
		p.pos++
		r, err := p.andExpr()
		if err != nil {
			return 0, err
		}
		v ^= r
	}
	return v, nil
}

func (p *baseNParser) andExpr() (int64, error) {
	v, err := p.shiftExpr()
	if err != nil {
		return 0, err
	}
	for p.is("&") || p.is("AND") {
		p.pos++
		r, err := p.shiftExpr()
		if err != nil {
			return 0, err
		}
		v &= r
	}
	return v, nil
}

func (p *baseNParser) shiftExpr() (int64, error) {
	v, err := p.addExpr()
	if err != nil {
		return 0, err
	}
	for p.is("<<") || p.is(">>") {
		op := p.peek().text
		p.pos++
		r, err := p.addExpr()
		if err != nil {
			return 0, err
		}
		if r < 0 || r >= 64 {
			return 0, fmt.Errorf("shift out of range")
		}
		if op == "<<" {
			v <<= uint(r)
		} else {
			v >>= uint(r)
		}
	}
	return v, nil
}

func (p *baseNParser) addExpr() (int64, error) {
	v, err := p.mulExpr()
	if err != nil {
		return 0, err
	}
	for p.is("+") || p.is("-") {
		op := p.peek().text
		p.pos++
		r, err := p.mulExpr()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *baseNParser) mulExpr() (int64, error) {
	v, err := p.unary()
	if err != nil {
		return 0, err
	}
	for p.is("*") || p.is("/") || p.is("%") || p.is("MOD") {
		op := p.peek().text
		p.pos++
		r, err := p.unary()
		if err != nil {
			return 0, err
		}
		switch op {
		case "*":
			v *= r
		case "/":
			if r == 0 {
				return 0, fmt.Errorf("divide by zero")
			}
			v /= r
		default:
			if r == 0 {
				return 0, fmt.Errorf("divide by zero")
			}
			v %= r
		}
	}
	return v, nil
}

func (p *baseNParser) unary() (int64, error) {
	if p.is("-") {
		p.pos++
		v, err := p.unary()
		return -v, err
	}
	if p.is("+") {
		p.pos++
		return p.unary()
	}
	if p.is("~") || p.is("NOT") {
		p.pos++
		v, err := p.unary()
		return ^v, err
	}
	if p.done() {
		return 0, fmt.Errorf("incomplete")
	}
	t := p.peek()
	if t.isNum {
		p.pos++
		return t.num, nil
	}
	if p.is("(") {
		p.pos++
		v, err := p.orExpr()
		if err != nil {
			return 0, err
		}
		if !p.is(")") {
			return 0, fmt.Errorf("missing )")
		}
		p.pos++
		return v, nil
	}
	return 0, fmt.Errorf("unexpected %q", t.text)
}

// FormatFraction approximates val as a reduced fraction "p/q" (Casio S⇔D style)
// using continued fractions up to denominator 10000.
func FormatFraction(val float64) (string, bool) {
	if math.IsNaN(val) || math.IsInf(val, 0) || math.Abs(val) > 1e9 {
		return "", false
	}
	sign := ""
	if val < 0 {
		sign = "-"
		val = -val
	}
	if math.Abs(val-math.Round(val)) <= 1e-10 {
		return sign + strconv.FormatInt(int64(math.Round(val)), 10), true
	}
	const maxDen = 10000
	h1, h2 := int64(1), int64(0)
	k1, k2 := int64(0), int64(1)
	b := val
	for range 32 {
		a := int64(math.Floor(b))
		h := a*h1 + h2
		k := a*k1 + k2
		if k > maxDen {
			break
		}
		h2, h1 = h1, h
		k2, k1 = k1, k
		frac := b - float64(a)
		if frac < 1e-12 {
			break
		}
		b = 1 / frac
	}
	if k1 <= 1 {
		return "", false
	}
	approx := float64(h1) / float64(k1)
	if math.Abs(val-approx) > 1e-9*max(1, val) {
		return "", false
	}
	return fmt.Sprintf("%s%d/%d", sign, h1, k1), true
}

var sciReplacer = strings.NewReplacer(
	"×", "*", "·", "*", "÷", "/", "−", "-", "–", "-",
	"π", " pi ", "²", "^2", "³", "^3", "**", "^",
	"√", " sqrt ", "∛", " cbrt ", "ʸ√", " nroot ",
	"sin⁻¹", " asin ", "cos⁻¹", " acos ", "tan⁻¹", " atan ",
	"sinh⁻¹", " asinh ", "cosh⁻¹", " acosh ", "tanh⁻¹", " atanh ",
	"×10^", "e", "ᴇ", "e",
)

var sciFuncs1 = map[string]bool{
	"sin": true, "cos": true, "tan": true, "sec": true, "csc": true, "cot": true,
	"asin": true, "acos": true, "atan": true, "arcsin": true, "arccos": true, "arctan": true,
	"sinh": true, "cosh": true, "tanh": true, "asinh": true, "acosh": true, "atanh": true,
	"sqrt": true, "cbrt": true, "abs": true, "ln": true, "log": true, "lg": true, "log2": true,
	"exp": true, "floor": true, "ceil": true, "round": true, "sign": true,
}

var sciFuncs2 = map[string]bool{
	"ncr": true, "comb": true, "npr": true, "perm": true, "mod": true, "nroot": true,
	"gcd": true, "lcm": true, "min": true, "max": true, "logb": true, "hypot": true,
}

var sciCalcFuncs = map[string]bool{
	"deriv": true, "integ": true, "sum": true, "prod": true,
}

func lexSci(s string) ([]token, error) {
	s = sciReplacer.Replace(strings.ToLower(s))
	var out []token
	r := []rune(s)
	for i := 0; i < len(r); {
		c := r[i]
		switch {
		case unicode.IsSpace(c):
			i++
		case unicode.IsDigit(c) || c == '.':
			j := i
			for j < len(r) && (unicode.IsDigit(r[j]) || r[j] == '.') {
				j++
			}
			if j < len(r) && r[j] == 'e' && j+1 < len(r) && (unicode.IsDigit(r[j+1]) || ((r[j+1] == '+' || r[j+1] == '-') && j+2 < len(r) && unicode.IsDigit(r[j+2]))) {
				j++
				if r[j] == '+' || r[j] == '-' {
					j++
				}
				for j < len(r) && unicode.IsDigit(r[j]) {
					j++
				}
			}
			v, err := strconv.ParseFloat(string(r[i:j]), 64)
			if err != nil {
				return nil, fmt.Errorf("bad number")
			}
			out = append(out, token{kind: tNum, text: string(r[i:j]), num: v})
			i = j
		case unicode.IsLetter(c):
			j := i
			for j < len(r) && (unicode.IsLetter(r[j]) || (unicode.IsDigit(r[j]) && string(r[i:j]) == "log")) {
				j++
			}
			word := string(r[i:j])
			if isSciWord(word) {
				out = append(out, token{kind: tName, text: word})
			} else {
				words, err := splitSciWord(word)
				if err != nil {
					return nil, err
				}
				for _, w := range words {
					out = append(out, token{kind: tName, text: w})
				}
			}
			i = j
		case strings.ContainsRune("+-*/^()|,!%", c):
			out = append(out, token{kind: tOp, text: string(c)})
			i++
		default:
			return nil, fmt.Errorf("unexpected %q", string(c))
		}
	}
	return out, nil
}

func isSciWord(w string) bool {
	if sciFuncs1[w] || sciFuncs2[w] || sciCalcFuncs[w] {
		return true
	}
	switch w {
	case "pi", "e", "tau", "ans", "m", "rand", "x", "k":
		return true
	}
	return false
}

var sciWordList = func() []string {
	var out []string
	for k := range sciFuncs1 {
		out = append(out, k)
	}
	for k := range sciFuncs2 {
		out = append(out, k)
	}
	for k := range sciCalcFuncs {
		out = append(out, k)
	}
	out = append(out, "pi", "e", "tau", "ans", "m", "rand", "x", "k")
	return out
}()

func splitSciWord(w string) ([]string, error) {
	var out []string
	for w != "" {
		best := ""
		for _, n := range sciWordList {
			if strings.HasPrefix(w, n) && len(n) > len(best) {
				best = n
			}
		}
		if best == "" {
			return nil, fmt.Errorf("unknown %q", w)
		}
		out = append(out, best)
		w = w[len(best):]
	}
	return out, nil
}

type sciParser struct {
	toks []token
	pos  int
	abs  int
	opts SciOpts
}

func (p *sciParser) done() bool { return p.pos >= len(p.toks) }
func (p *sciParser) peek() token {
	if p.done() {
		return token{kind: tOp}
	}
	return p.toks[p.pos]
}
func (p *sciParser) isOp(s string) bool   { t := p.peek(); return t.kind == tOp && t.text == s }
func (p *sciParser) isName(s string) bool { t := p.peek(); return t.kind == tName && t.text == s }

func (p *sciParser) expr() (float64, error) {
	v, err := p.term()
	if err != nil {
		return 0, err
	}
	for p.isOp("+") || p.isOp("-") {
		op := p.peek().text
		p.pos++
		r, err := p.term()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *sciParser) startsFactor() bool {
	if p.done() {
		return false
	}
	t := p.peek()
	if t.kind == tNum {
		return true
	}
	if t.kind == tName {
		// Infix binary operators don't start an implicit multiplication factor.
		return t.text != "mod" && t.text != "ncr" && t.text != "npr" && t.text != "nroot"
	}
	if t.kind == tOp {
		return t.text == "(" || (t.text == "|" && p.abs == 0)
	}
	return false
}

func (p *sciParser) term() (float64, error) {
	v, err := p.unary()
	if err != nil {
		return 0, err
	}
	for {
		var op string
		switch {
		case p.isOp("*") || p.isOp("/"):
			op = p.peek().text
			p.pos++
		case p.isName("mod") || p.isName("ncr") || p.isName("npr") || p.isName("nroot"):
			op = p.peek().text
			p.pos++
		case p.startsFactor():
			op = "*"
		default:
			return v, nil
		}
		r, err := p.unary()
		if err != nil {
			return 0, err
		}
		switch op {
		case "*":
			v *= r
		case "/":
			if r == 0 {
				return 0, fmt.Errorf("divide by zero")
			}
			v /= r
		case "mod":
			if r == 0 {
				return 0, fmt.Errorf("divide by zero")
			}
			v = math.Mod(v, r)
		case "ncr":
			v, err = comb(v, r)
		case "npr":
			v, err = perm(v, r)
		case "nroot":
			if v == 0 {
				return 0, fmt.Errorf("root index zero")
			}
			v = pow(r, 1/v)
		}
		if err != nil {
			return 0, err
		}
	}
}

func (p *sciParser) unary() (float64, error) {
	if p.isOp("-") {
		p.pos++
		v, err := p.unary()
		return -v, err
	}
	if p.isOp("+") {
		p.pos++
		return p.unary()
	}
	return p.power()
}

func (p *sciParser) power() (float64, error) {
	v, err := p.postfix()
	if err != nil {
		return 0, err
	}
	if !p.isOp("^") {
		return v, nil
	}
	p.pos++
	e, err := p.unary()
	if err != nil {
		return 0, err
	}
	return pow(v, e), nil
}

func (p *sciParser) postfix() (float64, error) {
	v, err := p.primary()
	if err != nil {
		return 0, err
	}
	for p.isOp("!") || p.isOp("%") {
		if p.isOp("!") {
			p.pos++
			v, err = factorial(v)
			if err != nil {
				return 0, err
			}
		} else {
			p.pos++
			v *= 0.01
		}
	}
	return v, nil
}

func (p *sciParser) primary() (float64, error) {
	if p.done() {
		return 0, fmt.Errorf("incomplete")
	}
	t := p.peek()
	switch t.kind {
	case tNum:
		p.pos++
		return t.num, nil
	case tName:
		p.pos++
		switch t.text {
		case "pi":
			return math.Pi, nil
		case "e":
			return math.E, nil
		case "tau":
			return 2 * math.Pi, nil
		case "ans":
			return p.opts.Ans, nil
		case "m":
			return p.opts.Mem, nil
		case "x", "k":
			if !p.opts.HasX {
				return 0, fmt.Errorf("use %s inside deriv/integ/sum/Solve", t.text)
			}
			return p.opts.X, nil
		case "rand":
			if p.isOp("(") {
				p.pos++
				if !p.isOp(")") {
					return 0, fmt.Errorf("rand takes no arguments")
				}
				p.pos++
			}
			return p.opts.Rand(), nil
		}
		if sciCalcFuncs[t.text] {
			return p.callCalculus(t.text)
		}
		if sciFuncs2[t.text] {
			return p.call2(t.text)
		}
		if sciFuncs1[t.text] {
			var arg float64
			var err error
			if p.isOp("(") {
				arg, err = p.group("(", ")")
			} else {
				arg, err = p.unary()
			}
			if err != nil {
				return 0, err
			}
			return p.evalFunc1(t.text, arg)
		}
		return 0, fmt.Errorf("unknown %q", t.text)
	case tOp:
		switch t.text {
		case "(":
			return p.group("(", ")")
		case "|":
			p.abs++
			v, err := p.group("|", "|")
			p.abs--
			return math.Abs(v), err
		}
	}
	return 0, fmt.Errorf("unexpected %q", t.text)
}

func (p *sciParser) group(open, close string) (float64, error) {
	p.pos++
	saved := p.abs
	if open == "(" {
		p.abs = 0
	}
	v, err := p.expr()
	p.abs = saved
	if err != nil {
		return 0, err
	}
	if !p.isOp(close) {
		return 0, fmt.Errorf("missing %s", close)
	}
	p.pos++
	return v, nil
}

func (p *sciParser) call2(name string) (float64, error) {
	if !p.isOp("(") {
		return 0, fmt.Errorf("expected ( after %s", name)
	}
	p.pos++
	a, err := p.expr()
	if err != nil {
		return 0, err
	}
	if !p.isOp(",") {
		return 0, fmt.Errorf("expected , in %s(a, b)", name)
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
	case "ncr", "comb":
		return comb(a, b)
	case "npr", "perm":
		return perm(a, b)
	case "mod":
		if b == 0 {
			return 0, fmt.Errorf("divide by zero")
		}
		return math.Mod(a, b), nil
	case "nroot":
		if a == 0 {
			return 0, fmt.Errorf("root index zero")
		}
		return pow(b, 1/a), nil
	case "gcd":
		return sciGCD(a, b)
	case "lcm":
		return sciLCM(a, b)
	case "min":
		return min(a, b), nil
	case "max":
		return max(a, b), nil
	case "logb":
		if a <= 0 || a == 1 || b <= 0 {
			return 0, fmt.Errorf("domain error")
		}
		return math.Log(b) / math.Log(a), nil
	case "hypot":
		return math.Hypot(a, b), nil
	}
	return 0, fmt.Errorf("unknown %q", name)
}

func (p *sciParser) evalFunc1(name string, x float64) (float64, error) {
	a := p.opts.Angle
	switch name {
	case "sin":
		return math.Sin(a.toRad(x)), nil
	case "cos":
		return math.Cos(a.toRad(x)), nil
	case "tan":
		return math.Tan(a.toRad(x)), nil
	case "sec":
		return 1 / math.Cos(a.toRad(x)), nil
	case "csc":
		return 1 / math.Sin(a.toRad(x)), nil
	case "cot":
		return 1 / math.Tan(a.toRad(x)), nil
	case "asin", "arcsin":
		return a.fromRad(math.Asin(x)), nil
	case "acos", "arccos":
		return a.fromRad(math.Acos(x)), nil
	case "atan", "arctan":
		return a.fromRad(math.Atan(x)), nil
	case "asinh":
		return math.Asinh(x), nil
	case "acosh":
		return math.Acosh(x), nil
	case "atanh":
		return math.Atanh(x), nil
	}
	if f := functions[name]; f != nil {
		return f(x), nil
	}
	return 0, fmt.Errorf("unknown %q", name)
}

func factorial(x float64) (float64, error) {
	if x < 0 && x == math.Trunc(x) {
		return 0, fmt.Errorf("domain error")
	}
	if x > 170 {
		return 0, fmt.Errorf("overflow")
	}
	if x == math.Trunc(x) {
		res := 1.0
		for i := 2; i <= int(x); i++ {
			res *= float64(i)
		}
		return res, nil
	}
	return math.Gamma(x + 1), nil
}

func comb(n, r float64) (float64, error) {
	ni, ri, ok := intPair(n, r)
	if !ok || ri > ni {
		return 0, fmt.Errorf("domain error")
	}
	if ri > ni-ri {
		ri = ni - ri
	}
	res := 1.0
	for i := 1; i <= ri; i++ {
		res = res * float64(ni-ri+i) / float64(i)
	}
	return math.Round(res), nil
}

func perm(n, r float64) (float64, error) {
	ni, ri, ok := intPair(n, r)
	if !ok || ri > ni {
		return 0, fmt.Errorf("domain error")
	}
	res := 1.0
	for i := 0; i < ri; i++ {
		res *= float64(ni - i)
	}
	return math.Round(res), nil
}

func intPair(a, b float64) (int, int, bool) {
	if a < 0 || b < 0 || a != math.Trunc(a) || b != math.Trunc(b) || a > 10000 {
		return 0, 0, false
	}
	return int(a), int(b), true
}
