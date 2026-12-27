package custom

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/bodenberg/appdimens-go"
)

var infinity = float32(math.Inf(1))

// opt is a value that may not be set.
type opt[T any] struct {
	v  T
	ok bool
}

func some[T any](v T) opt[T] { return opt[T]{v, true} }

func (o opt[T]) or(other opt[T]) opt[T] {
	if o.ok {
		return o
	}
	return other
}

func (o opt[T]) ptr() *T {
	if o.ok {
		return &o.v
	}
	return nil
}

type size struct{ width, height float32 }

type limits struct{ min, max opt[float32] }

func (l limits) or(other limits) limits { return limits{l.min.or(other.min), l.max.or(other.max)} }

func (l limits) apply(v float32) float32 {
	if l.min.ok && v < l.min.v {
		v = l.min.v
	}
	if l.max.ok && v > l.max.v {
		v = l.max.v
	}
	return v
}

func (l limits) check(name string) error {
	if err := finite(name, l.min, l.max); err != nil {
		return err
	}
	if l.min.ok && l.max.ok && l.min.v > l.max.v {
		return fmt.Errorf("%s: the minimum %v is above the maximum %v", name, l.min.v, l.max.v)
	}
	return nil
}

func isFinite(v float32) bool { return v-v == 0 }

func finite(name string, values ...opt[float32]) error {
	for _, v := range values {
		if v.ok && !isFinite(v.v) {
			return fmt.Errorf("%s: %v is not a finite number", name, v.v)
		}
	}
	return nil
}

// fontPolicy is how text follows the font scale. Following it entirely is a maximum of infinity.
type fontPolicy struct {
	ignore bool
	max    float32
}

func (p fontPolicy) scale(system float32) float32 {
	if p.ignore {
		return 1
	}
	return min(system, p.max)
}

// The kinds of curves, with their names in JSON.
const (
	linear       = "linear"
	power        = "power"
	logarithmic  = "logarithmic"
	interpolated = "interpolated"
	constant     = "constant"
	breakpoints  = "breakpoints"
	expression   = "expression"
	code         = "code" // not in JSON
)

// numberOf has the name of the number of a curve and its default.
var numberOf = map[string]struct {
	name  string
	value float32
}{power: {"exponent", 0.75}, logarithmic: {"k", 0.4}, interpolated: {"t", 0.5}, constant: {"factor", 1}}

type curve struct {
	kind    string
	number  float32
	points  []Point
	formula *formula
	code    func(ratio float32, window appdimens.Metrics) float32
}

// The conversions of products keep the compiler from joining them with the sum, which would round differently on some
// processors.
func (c *curve) factor(in *inputs) float32 {
	ratio := in.ratio()
	switch c.kind {
	case power:
		return pow(ratio, c.number)
	case logarithmic:
		if ratio <= 0 {
			return 1
		}
		return 1 + float32(c.number*ln(ratio))
	case interpolated:
		return 1 + float32((ratio-1)*c.number)
	case constant:
		return c.number
	case breakpoints:
		return interpolate(c.points, in.axis)
	case expression:
		return c.formula.evaluate(in)
	case code:
		return c.code(ratio, *in.window)
	}
	return ratio
}

func interpolate(points []Point, x float32) float32 {
	i := slices.IndexFunc(points, func(p Point) bool { return x <= p.At })
	switch i {
	case -1:
		return points[len(points)-1].Factor
	case 0:
		return points[0].Factor
	}
	a, b := points[i-1], points[i] // a.At < x <= b.At, so this never divides by zero
	return a.Factor + float32((b.Factor-a.Factor)*((x-a.At)/(b.At-a.At)))
}

// check also sorts the points.
func (c *curve) check() error {
	if err := finite("the number", some(c.number)); err != nil {
		return err
	}
	switch c.kind {
	case expression:
		if c.formula.readsValue {
			return errors.New("the formula of a curve cannot read base, scaled or factor")
		}
	case breakpoints:
		if len(c.points) == 0 {
			return errors.New("breakpoints need at least one point")
		}
		for _, p := range c.points {
			if err := finite("a point", some(p.At), some(p.Factor)); err != nil {
				return err
			}
			if p.At < 0 {
				return errors.New("a point cannot be at a negative size")
			}
		}
		slices.SortStableFunc(c.points, func(a, b Point) int { return cmp.Compare(a.At, b.At) })
	}
	return nil
}

func (c *curve) String() string {
	switch c.kind {
	case breakpoints:
		parts := make([]string, len(c.points))
		for i, p := range c.points {
			parts[i] = fmt.Sprintf("%v:%v", p.At, p.Factor)
		}
		return "breakpoints(" + strings.Join(parts, " ") + ")"
	case expression:
		return fmt.Sprintf("expression(%s)", c.formula.source)
	}
	if n, ok := numberOf[c.kind]; ok {
		return fmt.Sprintf("%s(%s=%v)", c.kind, n.name, c.number)
	}
	return c.kind
}

// final computes the final value, from a text or from a function.
type final struct {
	formula *formula
	code    func(base float32, window appdimens.Metrics) float32
}

type settings struct {
	reference     opt[size]
	axis          opt[Axis]
	curve         opt[curve]
	multiplier    opt[float32]
	factor, value limits
	aspectRatio   opt[bool]
	sensitivity   opt[float32]
	font          opt[fontPolicy]
	ignoreMulti   opt[bool]
	final         opt[final]
}

var defaults = settings{
	reference:   some(size{300, 533}),
	axis:        some(SmallestWidth),
	curve:       some(curve{kind: linear}),
	multiplier:  some(float32(1)),
	aspectRatio: some(false),
	sensitivity: some(float32(appdimens.Sensitivity)),
	font:        some(fontPolicy{max: infinity}),
	ignoreMulti: some(false),
}

// over returns these settings, with what they do not set taken from the parent.
func (s settings) over(parent *settings) settings {
	return settings{
		reference:   s.reference.or(parent.reference),
		axis:        s.axis.or(parent.axis),
		curve:       s.curve.or(parent.curve),
		multiplier:  s.multiplier.or(parent.multiplier),
		factor:      s.factor.or(parent.factor),
		value:       s.value.or(parent.value),
		aspectRatio: s.aspectRatio.or(parent.aspectRatio),
		sensitivity: s.sensitivity.or(parent.sensitivity),
		font:        s.font.or(parent.font),
		ignoreMulti: s.ignoreMulti.or(parent.ignoreMulti),
		final:       s.final.or(parent.final),
	}
}

func (s *settings) check() error {
	if r := s.reference; r.ok && !(r.v.width > 0 && r.v.height > 0 && isFinite(r.v.width) && isFinite(r.v.height)) {
		return errors.New("reference: both sides must be finite numbers above 0")
	}
	if s.axis.v > Perimeter {
		return errors.New("axis: unknown")
	}
	if s.curve.ok {
		if err := s.curve.v.check(); err != nil {
			return fmt.Errorf("curve: %w", err)
		}
	}
	if err := errors.Join(finite("multiplier", s.multiplier), finite("sensitivity", s.sensitivity)); err != nil {
		return err
	}
	return s.checkLimits()
}

func (s *settings) checkLimits() error {
	for _, v := range []opt[float32]{s.value.min, s.value.max} {
		if v.ok && v.v < 0 {
			return errors.New("valueClamp: the limits cannot be negative")
		}
	}
	if err := s.factor.check("clamp"); err != nil {
		return err
	}
	return s.value.check("valueClamp")
}
