package custom

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/bodenberg/appdimens-go"
)

const (
	// maxDepth limits nested parentheses, signs and ?:, because the stack of a program is not infinite and a text can
	// come from the network.
	maxDepth = 200
	// maxStack limits the values that wait at the same time during the evaluation.
	maxStack   = 256
	smallStack = 16
)

// formula is a text such as "base * pow(sw / 360, 0.8)", already turned into operations for a stack.
type formula struct {
	source     string
	ops        []op
	stack      int
	readsValue bool // it reads base, scaled or factor
}

type op struct {
	code   opcode
	number float32                    // opNumber
	read   name                       // opRead
	one    func(float32) float32      // opOne
	two    func(a, b float32) float32 // opTwo
	target int                        // jumps
}

type opcode uint8

const (
	opNumber opcode = iota
	opRead
	opOne
	opTwo
	opClamp
	opLerp
	opSmoothstep
	opJumpIfZero // goes to target when the value taken from the stack is 0
	opJump
)

// inputs is what the names of a formula mean in one window and for one value.
type inputs struct {
	window               *appdimens.Metrics
	axis, reference      float32
	design               size
	base, scaled, factor float32
}

func (in *inputs) ratio() float32 { return in.axis / in.reference }

func flag(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

var constants = map[string]float32{"pi": math.Pi, "e": math.E, "true": 1, "false": 0}

// name is what a formula reads. A device counts from readDevice.
type name uint8

const (
	readSw name = iota
	readWidth
	readHeight
	readShortSide
	readLongSide
	readDiagonal
	readPerimeter
	readAspectRatio
	readDensity
	readFontScale
	readLandscape
	readPortrait
	readMultiWindow
	readRatio
	readAxis
	readRef
	readRefWidth
	readRefHeight
	readBase
	readScaled
	readFactor
	readDevice
)

var names = map[string]name{
	"sw":          readSw,
	"width":       readWidth,
	"height":      readHeight,
	"shortSide":   readShortSide,
	"longSide":    readLongSide,
	"diagonal":    readDiagonal,
	"perimeter":   readPerimeter,
	"aspectRatio": readAspectRatio,
	"density":     readDensity,
	"fontScale":   readFontScale,
	"landscape":   readLandscape,
	"portrait":    readPortrait,
	"multiWindow": readMultiWindow,
	"ratio":       readRatio,
	"axis":        readAxis,
	"ref":         readRef,
	"refWidth":    readRefWidth,
	"refHeight":   readRefHeight,
	"base":        readBase,
	"scaled":      readScaled,
	"factor":      readFactor,
}

func findName(text string) (name, bool) {
	if n, ok := names[text]; ok {
		return n, true
	}
	for _, d := range appdimens.Devices() {
		if d.String() == text {
			return readDevice + name(d), true
		}
	}
	return 0, false
}

// read is a switch and not a table of functions, so that nothing is allocated while drawing.
func (in *inputs) read(n name) float32 {
	switch n {
	case readSw:
		return in.window.SmallestWidth
	case readWidth:
		return in.window.Width
	case readHeight:
		return in.window.Height
	case readShortSide:
		return in.window.ShortSide()
	case readLongSide:
		return in.window.LongSide()
	case readDiagonal:
		return in.window.Diagonal()
	case readPerimeter:
		return in.window.Perimeter()
	case readAspectRatio:
		return in.window.AspectRatio()
	case readDensity:
		return in.window.Density
	case readFontScale:
		return in.window.FontScale
	case readLandscape:
		return flag(in.window.IsLandscape())
	case readPortrait:
		return flag(!in.window.IsLandscape())
	case readMultiWindow:
		return flag(in.window.MultiWindow)
	case readRatio:
		return in.ratio()
	case readAxis:
		return in.axis
	case readRef:
		return in.reference
	case readRefWidth:
		return in.design.width
	case readRefHeight:
		return in.design.height
	case readBase:
		return in.base
	case readScaled:
		return in.scaled
	case readFactor:
		return in.factor
	}
	return flag(in.window.Device == appdimens.Device(n-readDevice))
}

func pow(x, y float32) float32 { return float32(math.Pow(float64(x), float64(y))) }
func ln(x float32) float32     { return float32(math.Log(float64(x))) }

func in64(f func(float64) float64) func(float32) float32 {
	return func(x float32) float32 { return float32(f(float64(x))) }
}

// functions has how many arguments each function takes and its operation. Those with 0 take one argument or more, and
// their operation joins two.
var functions = map[string]struct {
	arguments int
	op        op
}{
	"min":        {0, op{code: opTwo, two: func(a, b float32) float32 { return min(a, b) }}},
	"max":        {0, op{code: opTwo, two: func(a, b float32) float32 { return max(a, b) }}},
	"pow":        {2, op{code: opTwo, two: pow}},
	"step":       {2, op{code: opTwo, two: func(edge, x float32) float32 { return 1 - flag(x < edge) }}},
	"clamp":      {3, op{code: opClamp}},
	"lerp":       {3, op{code: opLerp}},
	"smoothstep": {3, op{code: opSmoothstep}},
	"sqrt":       {1, op{code: opOne, one: in64(math.Sqrt)}},
	"exp":        {1, op{code: opOne, one: in64(math.Exp)}},
	"abs":        {1, op{code: opOne, one: in64(math.Abs)}},
	"ln":         {1, op{code: opOne, one: ln}},
	"log":        {1, op{code: opOne, one: ln}},
	"log10":      {1, op{code: opOne, one: in64(math.Log10)}},
	"log2":       {1, op{code: opOne, one: in64(math.Log2)}},
	"floor":      {1, op{code: opOne, one: in64(math.Floor)}},
	"ceil":       {1, op{code: opOne, one: in64(math.Ceil)}},
	"round":      {1, op{code: opOne, one: func(x float32) float32 { return float32(math.Floor(float64(x + 0.5))) }}},
	"sign": {1, op{code: opOne, one: func(x float32) float32 {
		switch {
		case x > 0:
			return 1
		case x < 0:
			return -1
		}
		return x
	}}},
}

// comparison is the level of the operators that do not chain: a < b < c is an error.
const comparison = 3

// operators has the longer ones first, because "<" also begins "<=".
var operators = []struct {
	text  string
	level int
	two   func(a, b float32) float32
}{
	{"||", 1, func(a, b float32) float32 { return flag(a != 0 || b != 0) }},
	{"&&", 2, func(a, b float32) float32 { return flag(a != 0 && b != 0) }},
	{"==", comparison, func(a, b float32) float32 { return flag(a == b) }},
	{"!=", comparison, func(a, b float32) float32 { return flag(a != b) }},
	{"<=", comparison, func(a, b float32) float32 { return flag(a <= b) }},
	{">=", comparison, func(a, b float32) float32 { return flag(a >= b) }},
	{"<", comparison, func(a, b float32) float32 { return flag(a < b) }},
	{">", comparison, func(a, b float32) float32 { return flag(a > b) }},
	{"+", 4, func(a, b float32) float32 { return a + b }},
	{"-", 4, func(a, b float32) float32 { return a - b }},
	{"*", 5, func(a, b float32) float32 { return a * b }},
	{"/", 5, func(a, b float32) float32 { return a / b }},
	{"%", 5, func(a, b float32) float32 { return float32(math.Mod(float64(a), float64(b))) }},
}

func (f *formula) evaluate(in *inputs) float32 {
	// Most formulas need few places, and clearing a large array would cost more than the formula.
	if f.stack <= smallStack {
		var stack [smallStack]float32
		return f.run(in, stack[:])
	}
	var stack [maxStack]float32
	return f.run(in, stack[:])
}

func (f *formula) run(in *inputs, stack []float32) float32 {
	top := -1 // the last place in use; the parser made sure that all fit
	for next := 0; next < len(f.ops); next++ {
		switch o := &f.ops[next]; o.code {
		case opNumber:
			top++
			stack[top] = o.number
		case opRead:
			top++
			stack[top] = in.read(o.read)
		case opOne:
			stack[top] = o.one(stack[top])
		case opTwo:
			top--
			stack[top] = o.two(stack[top], stack[top+1])
		case opJumpIfZero:
			top--
			if stack[top+1] == 0 {
				next = o.target - 1
			}
		case opJump:
			next = o.target - 1
		default:
			top -= 2
			stack[top] = three(o.code, stack[top], stack[top+1], stack[top+2])
		}
	}
	return stack[0]
}

func three(code opcode, a, b, c float32) float32 {
	switch code {
	case opClamp:
		return max(b, min(c, a))
	case opLerp:
		return a + float32((b-a)*c)
	}
	t := max(0, min(1, (c-a)/(b-a)))
	return t * t * (3 - float32(2*t))
}

func parseFormula(source string) (*formula, error) {
	p := parser{formula: formula{source: source}}
	p.expression()
	p.spaces()
	if p.at < len(source) {
		p.unexpected()
	}
	if p.err != nil {
		return nil, p.err
	}
	return &p.formula, nil
}

// parser keeps the first error. After one it goes to the end of the text, where nothing matches any more.
type parser struct {
	formula
	at, depth, height int
	err               error
}

func (p *parser) fail(at int, format string, args ...any) {
	if p.err == nil {
		p.err = fmt.Errorf("invalid formula at %d: %s", at, fmt.Sprintf(format, args...))
	}
	p.at = len(p.source)
}

func (p *parser) unexpected() {
	for _, c := range p.source[p.at:] {
		p.fail(p.at, "unexpected %q", c)
		return
	}
	p.fail(p.at, "it ends too early")
}

// peek returns the next byte, or 0 at the end.
func (p *parser) peek() byte {
	if p.at < len(p.source) {
		return p.source[p.at]
	}
	return 0
}

func (p *parser) spaces() {
	for strings.IndexByte(" \t\n\r\f", p.peek()) >= 0 {
		p.at++
	}
}

func (p *parser) take(text string) bool {
	p.spaces()
	found := strings.HasPrefix(p.source[p.at:], text)
	if found {
		p.at += len(text)
	}
	return found
}

func (p *parser) need(text string) {
	if !p.take(text) {
		p.fail(p.at, "expected %q", text)
	}
}

// push adds an operation that leaves one more value.
func (p *parser) push(o op) {
	p.ops = append(p.ops, o)
	p.height++
	p.stack = max(p.stack, p.height)
	if p.height > maxStack {
		p.fail(p.at, "too complex")
	}
}

// combine adds an operation that takes count values and leaves one.
func (p *parser) combine(o op, count int) {
	p.ops = append(p.ops, o)
	p.height -= count - 1
}

func (p *parser) nested(read func()) {
	p.depth++
	if p.depth > maxDepth {
		p.fail(p.at, "nested too deeply")
	} else {
		read()
	}
	p.depth--
}

func (p *parser) expression() {
	p.nested(func() {
		p.binary(1)
		if !p.take("?") {
			return
		}
		toNo := len(p.ops)
		p.ops = append(p.ops, op{code: opJumpIfZero})
		p.height-- // it takes the test
		p.expression()
		p.need(":")
		toEnd := len(p.ops)
		p.ops = append(p.ops, op{code: opJump})
		p.height-- // only one of the two sides runs
		p.ops[toNo].target = len(p.ops)
		p.expression()
		p.ops[toEnd].target = len(p.ops)
	})
}

// binary reads operators at least as tight as level, by precedence climbing.
func (p *parser) binary(level int) {
	p.unary()
	limit := math.MaxInt
	for {
		p.spaces()
		found := -1
		for i := range operators {
			if strings.HasPrefix(p.source[p.at:], operators[i].text) {
				found = i
				break
			}
		}
		if found < 0 || operators[found].level < level || operators[found].level > limit {
			return
		}
		o := &operators[found]
		p.at += len(o.text)
		p.binary(o.level + 1)
		p.combine(op{code: opTwo, two: o.two}, 2)
		limit = o.level
		if o.level == comparison {
			limit = comparison - 1 // after one, only looser operators may follow
		}
	}
}

func (p *parser) unary() {
	p.spaces()
	sign := p.peek()
	if sign != '-' && sign != '+' && sign != '!' {
		p.power()
		return
	}
	p.at++
	p.nested(p.unary)
	switch sign {
	case '-':
		p.combine(op{code: opOne, one: func(x float32) float32 { return -x }}, 1)
	case '!':
		p.combine(op{code: opOne, one: func(x float32) float32 { return flag(x == 0) }}, 1)
	}
}

// power binds tighter than the sign before it, and to the right.
func (p *parser) power() {
	p.primary()
	if p.take("^") {
		p.nested(p.unary)
		p.combine(op{code: opTwo, two: pow}, 2)
	}
}

func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }

func (p *parser) primary() {
	p.spaces()
	switch c := p.peek(); {
	case c == '(':
		p.at++
		p.expression()
		p.need(")")
	case isDigit(c) || c == '.':
		p.number()
	case isLetter(c):
		start := p.at
		for isLetter(p.peek()) || isDigit(p.peek()) {
			p.at++
		}
		if name := p.source[start:p.at]; p.take("(") {
			p.call(name, start)
		} else {
			p.variable(name, start)
		}
	default:
		p.unexpected()
	}
}

func (p *parser) number() {
	start := p.at
	for isDigit(p.peek()) || p.peek() == '.' {
		p.at++
	}
	if c := p.peek(); c == 'e' || c == 'E' {
		// Without digits after it, the letter does not belong to the number.
		rest := strings.TrimLeft(p.source[p.at+1:], "+-")
		signs := len(p.source) - p.at - 1 - len(rest)
		if signs <= 1 && rest != "" && isDigit(rest[0]) {
			p.at += 1 + signs
			for isDigit(p.peek()) {
				p.at++
			}
		}
	}
	text := p.source[start:p.at]
	value, err := strconv.ParseFloat(text, 32)
	if err != nil {
		p.fail(start, "bad number %q", text)
		return
	}
	p.push(op{code: opNumber, number: float32(value)})
}

func (p *parser) variable(name string, start int) {
	if v, ok := constants[name]; ok {
		p.push(op{code: opNumber, number: v})
	} else if n, ok := findName(name); ok {
		// A curve cannot read these, because its result is what they come from.
		p.readsValue = p.readsValue || n == readBase || n == readScaled || n == readFactor
		p.push(op{code: opRead, read: n})
	} else {
		p.fail(start, "unknown name %q", name)
	}
}

func (p *parser) call(name string, start int) {
	f, ok := functions[name]
	if !ok {
		p.fail(start, "unknown function %q", name)
		return
	}
	count := 0
	if !p.take(")") {
		for count == 0 || p.take(",") {
			p.expression()
			count++
			// min and max join their arguments as they come, so that any number of them needs two places.
			if f.arguments == 0 && count > 1 {
				p.combine(f.op, 2)
			}
		}
		p.need(")")
	}
	switch {
	case f.arguments == 0 && count > 0:
	case f.arguments == count && count > 0:
		p.combine(f.op, count)
	default:
		p.fail(start, "%s takes %d argument(s), not %d", name, max(f.arguments, 1), count)
	}
}
