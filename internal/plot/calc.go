package plot

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// EvalResult holds the evaluated answer for one line or expression in a text box.
type EvalResult struct {
	Value      float64
	Unit       string // unit suffix (e.g. "mi", "°C"), or "" for pure numbers
	Formatted  string // ready-to-insert answer string (e.g. "1", "3.10686 mi")
	HasEquals  bool   // true when the source ended with "=" (plus optional spaces)
	AssignVar  string // variable name if the line was an assignment (e.g. "r" in "r = 5")
	NonTrivial bool   // true when worth showing as an inline evaluate suggestion
}

func hasEnv(env map[string]float64, name string) bool {
	_, ok := env[name]
	return ok
}

// EvalDocumentText evaluates all lines of a text box top-to-bottom so earlier
// variable assignments (e.g. "r = 5") feed later expressions ("area = pi*r^2 =").
// It returns the rewritten text (with answers filled in for pending "=" lines,
// or appended to the last evaluable line if none ended with "=") and a short
// button label (e.g. "= 1" or "Evaluate (2)"), plus ok=true if anything changed.
func EvalDocumentText(text string) (updated, label string, ok bool) {
	lines := strings.Split(text, "\n")
	env := map[string]float64{}
	pendingIdx := make([]int, 0)
	pendingRes := make([]EvalResult, 0)
	lastIdx := -1
	var lastRes EvalResult

	for i, line := range lines {
		res, evaluated := EvalLine(line, env)
		if !evaluated {
			continue
		}
		if res.AssignVar != "" {
			env[res.AssignVar] = res.Value
		}
		if !res.NonTrivial {
			continue
		}
		if res.HasEquals {
			pendingIdx = append(pendingIdx, i)
			pendingRes = append(pendingRes, res)
		} else if !alreadyEvaluated(line, res, env) {
			lastIdx, lastRes = i, res
		}
	}

	if len(pendingIdx) > 0 {
		out := append([]string(nil), lines...)
		for k, idx := range pendingIdx {
			out[idx] = applyLineResult(out[idx], pendingRes[k])
		}
		lbl := "= " + pendingRes[len(pendingRes)-1].Formatted
		if len(pendingIdx) > 1 {
			lbl = fmt.Sprintf("Evaluate (%d)", len(pendingIdx))
		}
		return strings.Join(out, "\n"), lbl, true
	}
	if lastIdx >= 0 {
		out := append([]string(nil), lines...)
		out[lastIdx] = applyLineResult(out[lastIdx], lastRes)
		return strings.Join(out, "\n"), "= " + lastRes.Formatted, true
	}
	return "", "", false
}

// EvalLineAt builds variable context from lines above lineIdx and evaluates
// lines[lineIdx].
func EvalLineAt(lines []string, lineIdx int) (EvalResult, bool) {
	if lineIdx < 0 || lineIdx >= len(lines) {
		return EvalResult{}, false
	}
	env := map[string]float64{}
	for i := 0; i < lineIdx; i++ {
		if res, ok := EvalLine(lines[i], env); ok && res.AssignVar != "" {
			env[res.AssignVar] = res.Value
		}
	}
	res, ok := EvalLine(lines[lineIdx], env)
	if !ok || !res.NonTrivial || alreadyEvaluated(lines[lineIdx], res, env) {
		return EvalResult{}, false
	}
	return res, true
}

// EvalSnippet evaluates a highlighted selection using variable context from
// preceding lines.
func EvalSnippet(prefixLines []string, snippet string) (EvalResult, bool) {
	env := map[string]float64{}
	for _, line := range prefixLines {
		if res, ok := EvalLine(line, env); ok && res.AssignVar != "" {
			env[res.AssignVar] = res.Value
		}
	}
	res, ok := EvalLine(snippet, env)
	if !ok || !res.NonTrivial || alreadyEvaluated(snippet, res, env) {
		return EvalResult{}, false
	}
	return res, true
}

// ApplyToLine returns line with res's formatted answer inserted or appended.
func ApplyToLine(line string, res EvalResult) string {
	return applyLineResult(line, res)
}

func applyLineResult(line string, res EvalResult) string {
	trimmed := strings.TrimRight(line, " \t")
	if res.HasEquals && strings.HasSuffix(trimmed, "=") {
		return trimmed + " " + res.Formatted
	}
	return trimmed + " = " + res.Formatted
}

// alreadyEvaluated reports whether a line already ends with "= <answer>"
// (for example, "2*sin(pi/6) = 1") so we don't offer to evaluate it again.
func alreadyEvaluated(line string, res EvalResult, env map[string]float64) bool {
	if res.HasEquals {
		return false
	}
	clean := stripListPrefix(strings.TrimSpace(line))
	if strings.Count(clean, "=") == 0 {
		return false
	}
	eq := strings.LastIndexByte(clean, '=')
	lhs := strings.TrimSpace(clean[:eq])
	rhs := strings.TrimSpace(clean[eq+1:])
	if lhs == "" || rhs == "" {
		return false
	}
	// If lhs is a variable assignment like "r = 5", rhs is the expression itself,
	// not an evaluated tail. Check if lhs itself evaluates non-trivially and rhs matches it.
	if lhsRes, ok := EvalLine(lhs, env); ok && lhsRes.NonTrivial {
		if lhsRes.Unit == "" {
			if rhsVal, rhsUnit, _, ok2 := evalExpr(rhs, env); ok2 && rhsUnit == "" {
				return math.Abs(lhsRes.Value-rhsVal) <= 1e-8*max(1, math.Abs(lhsRes.Value))
			}
			return false
		}
		if exprStr, unitStr := splitTrailingUnit(rhs); unitStr != "" {
			if u, okU := unitTable[strings.ToLower(unitStr)]; okU && u.label == lhsRes.Unit {
				if rhsVal, rhsUnit, _, ok2 := evalExpr(exprStr, env); ok2 && rhsUnit == "" {
					return math.Abs(lhsRes.Value-rhsVal) <= 1e-8*max(1, math.Abs(lhsRes.Value))
				}
			}
		}
	}
	return false
}

// EvalLine evaluates a single line of text with optional variable bindings.
func EvalLine(line string, env map[string]float64) (EvalResult, bool) {
	s := stripListPrefix(strings.TrimSpace(line))
	if s == "" {
		return EvalResult{}, false
	}
	hasEq := false
	if strings.HasSuffix(s, "=") {
		hasEq = true
		s = strings.TrimSpace(s[:len(s)-1])
		if s == "" {
			return EvalResult{}, false
		}
	}

	var assignVar string
	exprSrc := s
	if eq := strings.IndexByte(s, '='); eq >= 0 {
		lhs := strings.TrimSpace(s[:eq])
		rhs := strings.TrimSpace(s[eq+1:])
		if isVarName(lhs) && rhs != "" {
			assignVar = lhs
			exprSrc = rhs
			// If rhs itself ends with "= <value>" (e.g. "area = pi*r^2 = 78.5398"),
			// evaluate only the expression part so the variable remains usable below.
			if eq2 := strings.LastIndexByte(rhs, '='); eq2 > 0 {
				exprSrc = strings.TrimSpace(rhs[:eq2])
			}
		} else if !hasEq {
			// Might be an already-evaluated expression like "2+2 = 4"; evaluate LHS
			// so alreadyEvaluated can check if RHS matches.
			exprSrc = lhs
		}
	}

	val, unitLabel, nonTrivial, ok := evalExpr(exprSrc, env)
	if !ok {
		return EvalResult{}, false
	}
	// Assignments of bare constants like "r = 5" update env without suggesting "= 5".
	if assignVar != "" && !nonTrivial && !hasEq {
		return EvalResult{
			Value:      val,
			Unit:       unitLabel,
			Formatted:  formatCalcResult(val, unitLabel),
			AssignVar:  assignVar,
			NonTrivial: false,
		}, true
	}
	// Trailing "=" promotes single variable/constant lookups like "r =" or "e ="
	// into an evaluable expression, while keeping bare digits like "42 =" quiet.
	if hasEq && !nonTrivial && assignVar == "" && isLookupExpr(exprSrc, env) {
		nonTrivial = true
	}
	return EvalResult{
		Value:      val,
		Unit:       unitLabel,
		Formatted:  formatCalcResult(val, unitLabel),
		HasEquals:  hasEq,
		AssignVar:  assignVar,
		NonTrivial: nonTrivial,
	}, true
}

func isVarName(s string) bool {
	if s == "" {
		return false
	}
	low := strings.ToLower(s)
	if functions[low] != nil || constants[low] != 0 {
		return false
	}
	for i, r := range s {
		if i == 0 && !unicode.IsLetter(r) && r != '_' {
			return false
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}

func isLookupExpr(s string, env map[string]float64) bool {
	low := strings.ToLower(strings.TrimSpace(s))
	if constants[low] != 0 {
		return true
	}
	return env != nil && hasEnv(env, low)
}

func stripListPrefix(s string) string {
	for _, p := range []string{"- [ ] ", "- [x] ", "- [X] ", "[ ] ", "[x] ", "[X] ", "- ", "* ", "• "} {
		if strings.HasPrefix(s, p) {
			return strings.TrimSpace(s[len(p):])
		}
	}
	return s
}

func formatCalcResult(val float64, unitLabel string) string {
	if math.Abs(val) < 1e-12 {
		val = 0
	} else if near := math.Round(val); math.Abs(val-near) <= 1e-11*max(1, math.Abs(near)) {
		val = near
	}
	num := strconv.FormatFloat(val, 'g', 10, 64)
	if unitLabel == "" {
		return num
	}
	return num + " " + unitLabel
}

func evalExpr(src string, env map[string]float64) (val float64, unitLabel string, nonTrivial bool, ok bool) {
	s := strings.TrimSpace(src)
	if s == "" {
		return 0, "", false, false
	}
	if v, u, convOK := evalConversion(s, env); convOK {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, "", false, false
		}
		return v, u, true, true
	}
	v, nonTriv, mathOK := evalMath(s, env)
	if !mathOK || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, "", false, false
	}
	return v, "", nonTriv, true
}

func evalMath(src string, env map[string]float64) (val float64, nonTrivial bool, ok bool) {
	s := preprocessCalc(src)
	toks, err := lexCalc(s, env)
	if err != nil || len(toks) == 0 {
		return 0, false, false
	}
	p := &parser{toks: toks, env: lowerEnv(env)}
	fn, err := p.expr()
	if err != nil || !p.done() {
		return 0, false, false
	}
	v := fn(&Vars{})
	return v, isNonTrivialTokens(toks), true
}

func isNonTrivialTokens(toks []token) bool {
	if len(toks) == 0 {
		return false
	}
	if len(toks) == 1 {
		if toks[0].kind == tNum {
			return false
		}
		if toks[0].kind == tName {
			// "pi" and "tau" are unambiguously math; single-letter "e" or variable
			// names alone wait for an operator or trailing "=".
			return toks[0].text == "pi" || toks[0].text == "tau"
		}
	}
	if len(toks) == 2 && toks[0].kind == tOp && (toks[0].text == "-" || toks[0].text == "+") && toks[1].kind == tNum {
		return false
	}
	return true
}

// preprocessCalc turns calculator-friendly shorthands ("15% of 240", "200 * 15%",
// "30°", "30 deg") into standard arithmetic that the expression parser reads.
func preprocessCalc(src string) string {
	s := strings.TrimSpace(src)
	// Handle "<expr>% of <expr>" (case-insensitive " of ").
	lower := strings.ToLower(s)
	if idx := strings.Index(lower, "% of "); idx >= 0 {
		left := strings.TrimSpace(s[:idx])
		right := strings.TrimSpace(s[idx+len("% of "):])
		if left != "" && right != "" {
			s = "(" + left + ")*0.01*(" + right + ")"
		}
	}
	// Replace postfix "%" with "*0.01".
	var b strings.Builder
	b.Grow(len(s) + 8)
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		switch r[i] {
		case '%':
			b.WriteString("*0.01")
		case '°':
			b.WriteString("*(pi/180)")
		default:
			b.WriteRune(r[i])
		}
	}
	s = b.String()
	// Replace standalone "deg" after a factor (e.g. "30 deg" -> "30*(pi/180)").
	s = replaceDegWord(s)
	return s
}

func replaceDegWord(s string) string {
	lower := strings.ToLower(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if i+3 <= len(s) && lower[i:i+3] == "deg" {
			prevOK := i == 0 || !unicode.IsLetter(rune(s[i-1]))
			nextOK := i+3 == len(s) || !unicode.IsLetter(rune(s[i+3]))
			if prevOK && nextOK {
				b.WriteString("*(pi/180)")
				i += 3
				continue
			}
		}
		_, sz := utf8.DecodeRuneInString(s[i:])
		b.WriteString(s[i : i+sz])
		i += sz
	}
	return b.String()
}

func lowerEnv(env map[string]float64) map[string]float64 {
	if len(env) == 0 {
		return nil
	}
	out := make(map[string]float64, len(env))
	for k, v := range env {
		out[strings.ToLower(k)] = v
	}
	return out
}

func lexCalc(s string, env map[string]float64) ([]token, error) {
	s = lookalike.Replace(strings.ToLower(s))
	lowEnv := lowerEnv(env)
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
			// Scientific notation like 1e-3 or 2.5e6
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
				return nil, fmt.Errorf("%q isn't a number", string(r[i:j]))
			}
			out = append(out, token{kind: tNum, text: string(r[i:j]), num: v})
			i = j
		case unicode.IsLetter(c) || c == '_':
			j := i
			for j < len(r) && (unicode.IsLetter(r[j]) || unicode.IsDigit(r[j]) || r[j] == '_') {
				j++
			}
			word := string(r[i:j])
			if hasEnv(lowEnv, word) || functions[word] != nil || constants[word] != 0 {
				out = append(out, token{kind: tName, text: word})
			} else {
				words, err := splitCalc(word, lowEnv)
				if err != nil {
					return nil, err
				}
				for _, w := range words {
					out = append(out, token{kind: tName, text: w})
				}
			}
			i = j
		case strings.ContainsRune("+-*/^()|√,", c):
			out = append(out, token{kind: tOp, text: string(c)})
			i++
		default:
			return nil, fmt.Errorf("didn't expect %q", string(c))
		}
	}
	return out, nil
}

func splitCalc(w string, env map[string]float64) ([]string, error) {
	var out []string
	for w != "" {
		best := ""
		for _, n := range names {
			if n == "x" || n == "y" || n == "t" {
				continue
			}
			if strings.HasPrefix(w, n) && len(n) > len(best) {
				best = n
			}
		}
		for n := range env {
			if strings.HasPrefix(w, n) && len(n) > len(best) {
				best = n
			}
		}
		if best == "" {
			return nil, fmt.Errorf("unknown identifier %q", w)
		}
		out = append(out, best)
		w = w[len(best):]
	}
	return out, nil
}

// ---- unit conversions ----

type unitKind int

const (
	uLength unitKind = iota
	uMass
	uTemp
	uTime
	uArea
	uVolume
	uSpeed
	uAngle
	uData
	uEnergy
	uPressure
)

type unitDef struct {
	kind  unitKind
	scale float64 // multiplier to base unit (unused for temperature)
	label string  // canonical display unit
}

var unitTable = map[string]unitDef{
	// Length (base: meter)
	"nm": {uLength, 1e-9, "nm"}, "um": {uLength, 1e-6, "μm"}, "μm": {uLength, 1e-6, "μm"},
	"mm": {uLength, 1e-3, "mm"}, "cm": {uLength, 1e-2, "cm"}, "m": {uLength, 1, "m"},
	"km": {uLength, 1e3, "km"},
	"in": {uLength, 0.0254, "in"}, "inch": {uLength, 0.0254, "in"}, "inches": {uLength, 0.0254, "in"},
	"ft": {uLength, 0.3048, "ft"}, "foot": {uLength, 0.3048, "ft"}, "feet": {uLength, 0.3048, "ft"},
	"yd": {uLength, 0.9144, "yd"}, "yard": {uLength, 0.9144, "yd"}, "yards": {uLength, 0.9144, "yd"},
	"mi": {uLength, 1609.344, "mi"}, "mile": {uLength, 1609.344, "mi"}, "miles": {uLength, 1609.344, "mi"},
	"nmi": {uLength, 1852, "nmi"},

	// Mass (base: kilogram)
	"mg": {uMass, 1e-6, "mg"}, "g": {uMass, 1e-3, "g"}, "kg": {uMass, 1, "kg"},
	"t": {uMass, 1000, "t"}, "tonne": {uMass, 1000, "t"}, "tonnes": {uMass, 1000, "t"},
	"oz": {uMass, 0.028349523125, "oz"},
	"lb": {uMass, 0.45359237, "lb"}, "lbs": {uMass, 0.45359237, "lb"}, "pound": {uMass, 0.45359237, "lb"}, "pounds": {uMass, 0.45359237, "lb"},

	// Temperature (special affine conversion)
	"c": {uTemp, 0, "°C"}, "°c": {uTemp, 0, "°C"}, "degc": {uTemp, 0, "°C"}, "celsius": {uTemp, 0, "°C"},
	"f": {uTemp, 0, "°F"}, "°f": {uTemp, 0, "°F"}, "degf": {uTemp, 0, "°F"}, "fahrenheit": {uTemp, 0, "°F"},
	"k": {uTemp, 0, "K"}, "kelvin": {uTemp, 0, "K"},

	// Time (base: second)
	"ns": {uTime, 1e-9, "ns"}, "us": {uTime, 1e-6, "μs"}, "μs": {uTime, 1e-6, "μs"}, "ms": {uTime, 1e-3, "ms"},
	"s": {uTime, 1, "s"}, "sec": {uTime, 1, "s"}, "secs": {uTime, 1, "s"}, "second": {uTime, 1, "s"}, "seconds": {uTime, 1, "s"},
	"min": {uTime, 60, "min"}, "mins": {uTime, 60, "min"}, "minute": {uTime, 60, "min"}, "minutes": {uTime, 60, "min"},
	"h": {uTime, 3600, "h"}, "hr": {uTime, 3600, "h"}, "hrs": {uTime, 3600, "h"}, "hour": {uTime, 3600, "h"}, "hours": {uTime, 3600, "h"},
	"d": {uTime, 86400, "d"}, "day": {uTime, 86400, "d"}, "days": {uTime, 86400, "d"},
	"wk": {uTime, 604800, "wk"}, "week": {uTime, 604800, "wk"}, "weeks": {uTime, 604800, "wk"},

	// Area (base: m²)
	"mm2": {uArea, 1e-6, "mm²"}, "mm²": {uArea, 1e-6, "mm²"},
	"cm2": {uArea, 1e-4, "cm²"}, "cm²": {uArea, 1e-4, "cm²"},
	"m2": {uArea, 1, "m²"}, "m²": {uArea, 1, "m²"}, "sqm": {uArea, 1, "m²"},
	"km2": {uArea, 1e6, "km²"}, "km²": {uArea, 1e6, "km²"},
	"ha": {uArea, 1e4, "ha"}, "hectare": {uArea, 1e4, "ha"}, "hectares": {uArea, 1e4, "ha"},
	"acre": {uArea, 4046.8564224, "acre"}, "acres": {uArea, 4046.8564224, "acre"},
	"in2": {uArea, 0.00064516, "in²"}, "in²": {uArea, 0.00064516, "in²"},
	"ft2": {uArea, 0.09290304, "ft²"}, "ft²": {uArea, 0.09290304, "ft²"}, "sqft": {uArea, 0.09290304, "ft²"},
	"mi2": {uArea, 2589988.110336, "mi²"}, "mi²": {uArea, 2589988.110336, "mi²"},

	// Volume (base: liter)
	"ml": {uVolume, 1e-3, "mL"}, "l": {uVolume, 1, "L"}, "liter": {uVolume, 1, "L"}, "liters": {uVolume, 1, "L"}, "litre": {uVolume, 1, "L"}, "litres": {uVolume, 1, "L"},
	"m3": {uVolume, 1000, "m³"}, "m³": {uVolume, 1000, "m³"},
	"tsp": {uVolume, 0.00492892159375, "tsp"}, "tbsp": {uVolume, 0.01478676478125, "tbsp"},
	"floz": {uVolume, 0.0295735295625, "fl oz"}, "cup": {uVolume, 0.2365882365, "cup"}, "cups": {uVolume, 0.2365882365, "cup"},
	"pt": {uVolume, 0.473176473, "pt"}, "qt": {uVolume, 0.946352946, "qt"},
	"gal": {uVolume, 3.785411784, "gal"}, "gallon": {uVolume, 3.785411784, "gal"}, "gallons": {uVolume, 3.785411784, "gal"},

	// Speed (base: m/s)
	"m/s": {uSpeed, 1, "m/s"}, "mps": {uSpeed, 1, "m/s"},
	"km/h": {uSpeed, 1.0 / 3.6, "km/h"}, "kph": {uSpeed, 1.0 / 3.6, "km/h"}, "kmh": {uSpeed, 1.0 / 3.6, "km/h"},
	"mph": {uSpeed, 0.44704, "mph"}, "mi/h": {uSpeed, 0.44704, "mph"},
	"ft/s": {uSpeed, 0.3048, "ft/s"}, "fps": {uSpeed, 0.3048, "ft/s"},
	"kn": {uSpeed, 1852.0 / 3600.0, "kn"}, "knot": {uSpeed, 1852.0 / 3600.0, "kn"}, "knots": {uSpeed, 1852.0 / 3600.0, "kn"},

	// Angle (base: radian)
	"rad": {uAngle, 1, "rad"}, "radian": {uAngle, 1, "rad"}, "radians": {uAngle, 1, "rad"},
	"deg": {uAngle, math.Pi / 180, "deg"}, "°": {uAngle, math.Pi / 180, "°"}, "degree": {uAngle, math.Pi / 180, "deg"}, "degrees": {uAngle, math.Pi / 180, "deg"},
	"grad": {uAngle, math.Pi / 200, "grad"}, "turn": {uAngle, 2 * math.Pi, "turn"},

	// Data (base: byte)
	"bit": {uData, 0.125, "bit"}, "bits": {uData, 0.125, "bit"},
	"b": {uData, 1, "B"}, "byte": {uData, 1, "B"}, "bytes": {uData, 1, "B"},
	"kb": {uData, 1e3, "KB"}, "mb": {uData, 1e6, "MB"}, "gb": {uData, 1e9, "GB"}, "tb": {uData, 1e12, "TB"}, "pb": {uData, 1e15, "PB"},
	"kib": {uData, 1024, "KiB"}, "mib": {uData, 1024 * 1024, "MiB"}, "gib": {uData, 1024 * 1024 * 1024, "GiB"}, "tib": {uData, 1024 * 1024 * 1024 * 1024, "TiB"},

	// Energy (base: joule)
	"j": {uEnergy, 1, "J"}, "kj": {uEnergy, 1e3, "kJ"}, "mj": {uEnergy, 1e6, "MJ"},
	"cal": {uEnergy, 4.184, "cal"}, "kcal": {uEnergy, 4184, "kcal"},
	"wh": {uEnergy, 3600, "Wh"}, "kwh": {uEnergy, 3.6e6, "kWh"},
	"btu": {uEnergy, 1055.05585262, "BTU"}, "ev": {uEnergy, 1.602176634e-19, "eV"},

	// Pressure (base: pascal)
	"pa": {uPressure, 1, "Pa"}, "kpa": {uPressure, 1e3, "kPa"}, "mpa": {uPressure, 1e6, "MPa"},
	"bar": {uPressure, 1e5, "bar"}, "mbar": {uPressure, 100, "mbar"},
	"psi": {uPressure, 6894.757293168, "psi"}, "atm": {uPressure, 101325, "atm"},
}

func evalConversion(s string, env map[string]float64) (float64, string, bool) {
	lhs, rhs, ok := splitConversion(s)
	if !ok {
		return 0, "", false
	}
	toUnit, ok := unitTable[strings.ToLower(strings.TrimSpace(rhs))]
	if !ok {
		return 0, "", false
	}
	exprStr, fromStr := splitTrailingUnit(lhs)
	fromUnit, ok := unitTable[strings.ToLower(fromStr)]
	if !ok || fromUnit.kind != toUnit.kind {
		return 0, "", false
	}
	val, _, ok := evalMath(exprStr, env)
	if !ok {
		return 0, "", false
	}
	if fromUnit.kind == uTemp {
		return convertTemp(val, fromUnit.label, toUnit.label), toUnit.label, true
	}
	return val * fromUnit.scale / toUnit.scale, toUnit.label, true
}

// UnitCategory groups display unit names for the interactive unit converter.
type UnitCategory struct {
	Name  string
	Units []string
}

// UnitCategories lists all unit groups supported by ConvertUnit.
var UnitCategories = []UnitCategory{
	{"Length", []string{"mm", "cm", "m", "km", "in", "ft", "yd", "mi", "nmi"}},
	{"Mass", []string{"mg", "g", "kg", "t", "oz", "lb"}},
	{"Temp", []string{"°C", "°F", "K"}},
	{"Time", []string{"ms", "s", "min", "h", "d", "wk"}},
	{"Speed", []string{"m/s", "km/h", "mph", "ft/s", "kn"}},
	{"Area", []string{"mm²", "cm²", "m²", "km²", "ha", "acre", "ft²", "mi²"}},
	{"Volume", []string{"mL", "L", "m³", "tsp", "tbsp", "cup", "pt", "qt", "gal"}},
	{"Data", []string{"bit", "B", "KB", "MB", "GB", "TB", "KiB", "MiB", "GiB", "TiB"}},
	{"Energy", []string{"J", "kJ", "cal", "kcal", "Wh", "kWh", "BTU", "eV"}},
	{"Pressure", []string{"Pa", "kPa", "MPa", "bar", "psi", "atm"}},
	{"Angle", []string{"deg", "rad", "grad", "turn"}},
}

// ConvertUnit converts val from unit fromName to unit toName.
func ConvertUnit(val float64, fromName, toName string) (float64, bool) {
	fromUnit, ok1 := unitTable[strings.ToLower(strings.TrimSpace(fromName))]
	toUnit, ok2 := unitTable[strings.ToLower(strings.TrimSpace(toName))]
	if !ok1 || !ok2 || fromUnit.kind != toUnit.kind {
		return 0, false
	}
	if fromUnit.kind == uTemp {
		return convertTemp(val, fromUnit.label, toUnit.label), true
	}
	return val * fromUnit.scale / toUnit.scale, true
}

func splitConversion(s string) (lhs, rhs string, ok bool) {
	low := strings.ToLower(s)
	bestIdx, bestLen := -1, 0
	for _, sep := range []string{" to ", " in ", " as ", " -> ", " → "} {
		if i := strings.LastIndex(low, sep); i > bestIdx {
			bestIdx, bestLen = i, len(sep)
		}
	}
	if bestIdx < 0 {
		// Also support compact arrows without spaces, e.g. "5km->mi" or "5km→mi".
		for _, sep := range []string{"->", "→"} {
			if i := strings.LastIndex(low, sep); i > bestIdx {
				bestIdx, bestLen = i, len(sep)
			}
		}
	}
	if bestIdx <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(s[:bestIdx]), strings.TrimSpace(s[bestIdx+bestLen:]), true
}

// splitTrailingUnit peels the longest unit token (like "km", "°F", "m/s",
// "km/h", "m²") off the end of lhs, leaving the numeric expression before it.
func splitTrailingUnit(lhs string) (expr, unit string) {
	s := strings.TrimSpace(lhs)
	r := []rune(s)
	start := max(1, len(r)-12)
	for i := start; i < len(r); i++ {
		if unicode.IsLetter(r[i-1]) || r[i-1] == '_' {
			continue
		}
		u := string(r[i:])
		if _, ok := unitTable[strings.ToLower(u)]; ok {
			return strings.TrimSpace(string(r[:i])), u
		}
	}
	return "", ""
}

func convertTemp(v float64, from, to string) float64 {
	var c float64
	switch from {
	case "°C":
		c = v
	case "°F":
		c = (v - 32) * 5 / 9
	case "K":
		c = v - 273.15
	}
	switch to {
	case "°C":
		return c
	case "°F":
		return c*9/5 + 32
	case "K":
		return c + 273.15
	}
	return c
}
