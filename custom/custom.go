// Package custom scales sizes in a way of your own: from code, from a text formula, or from the JSON document that every
// AppDimens library reads.
//
//	brand := custom.Must(custom.New("brand",
//		custom.Reference(360, 640),
//		custom.Power(0.8),
//		custom.Clamp(0.85, 1.6),
//		custom.Rule("desktop", custom.Match{Devices: []appdimens.Device{appdimens.Desktop}}, custom.Logarithmic(0.4)),
//	))
//	d.Cdp(16, brand) // layout
//	d.Csp(16, brand) // text
//
//	sizes := brand.Resolve(d.Metrics()) // once per window
//	padding, title := sizes.Dp(16), sizes.Sp(24)
//
// [Set] keeps strategies by id and loads the JSON.
//
// # How it computes
//
//	ratio  = axis(window) / axis(reference)
//	factor = clamp(curve(ratio) × multiplier × aspect ratio)
//	scaled = value clamp(base × factor)
//	result = formula(base, scaled, factor, window), or scaled without a formula
//	text   = result × font scale, limited or ignored as the strategy says
//
// The arithmetic is in 32 bits, as in the reference of the family, so that a comparison at the edge of a rule or inside
// a formula takes the same side on every platform.
package custom

import (
	"errors"
	"fmt"
	"slices"

	"github.com/bodenberg/appdimens-go"
)

// Axis is the measure of the window that drives a strategy. The same measure of the reference divides it.
type Axis uint8

const (
	SmallestWidth Axis = iota // SmallestWidth is the shorter side of the device. It is the default.
	Width                     // Width is the width of the window.
	Height                    // Height is the height of the window.
	ShortSide                 // ShortSide is the shorter side of the window: "min" in JSON.
	LongSide                  // LongSide is the longer side of the window: "max" in JSON.
	Diagonal                  // Diagonal is the diagonal of the window.
	Perimeter                 // Perimeter is the width plus the height.
)

var axisNames = [...]string{"smallestWidth", "width", "height", "min", "max", "diagonal", "perimeter"}

// String returns the name used in JSON documents.
func (a Axis) String() string {
	if int(a) < len(axisNames) {
		return axisNames[a]
	}
	return "unknown"
}

func (a Axis) read(m *appdimens.Metrics) float32 {
	switch a {
	case Width:
		return m.Width
	case Height:
		return m.Height
	case ShortSide:
		return m.ShortSide()
	case LongSide:
		return m.LongSide()
	case Diagonal:
		return m.Diagonal()
	case Perimeter:
		return m.Perimeter()
	}
	return m.SmallestWidth
}

// Option is one setting of a strategy or of a rule. What no option sets keeps the value of the parent, or the default.
type Option func(*draft)

// draft is what the options fill.
type draft struct {
	set    settings
	rules  []rule
	inRule bool
	err    error
}

func (d *draft) fail(err error) {
	if d.err == nil {
		d.err = err
	}
}

// Reference is the window of the design. The default is 300 × 533.
func Reference(width, height float32) Option {
	return func(d *draft) { d.set.reference = some(size{width, height}) }
}

// By chooses the measure of the window that drives the factor.
func By(axis Axis) Option {
	return func(d *draft) { d.set.axis = some(axis) }
}

func withCurve(c curve) Option {
	return func(d *draft) { d.set.curve = some(c) }
}

// Linear makes the factor equal to the ratio between the window and the reference. It is the default.
func Linear() Option { return withCurve(curve{kind: linear}) }

// Power makes the factor ratio ^ exponent. The family uses 0.75.
func Power(exponent float32) Option { return withCurve(curve{kind: power, number: exponent}) }

// Logarithmic makes the factor 1 + k × ln(ratio). The family uses 0.4.
func Logarithmic(k float32) Option { return withCurve(curve{kind: logarithmic, number: k}) }

// Interpolated makes the factor 1 + (ratio − 1) × t. The family uses 0.5.
func Interpolated(t float32) Option { return withCurve(curve{kind: interpolated, number: t}) }

// Constant always gives this factor.
func Constant(factor float32) Option { return withCurve(curve{kind: constant, number: factor}) }

// Point is the factor for one size of the axis, in logical pixels.
type Point struct{ At, Factor float32 }

// Breakpoints draws straight lines between points, flat outside them. The points may come in any order.
func Breakpoints(points ...Point) Option {
	return withCurve(curve{kind: breakpoints, points: slices.Clone(points)})
}

// Expression gives the factor from a text formula, which cannot read base, scaled or factor.
func Expression(text string) Option {
	return func(d *draft) {
		f, err := parseFormula(text)
		if err != nil {
			d.fail(fmt.Errorf("curve: %w", err))
			return
		}
		d.set.curve = some(curve{kind: expression, formula: f})
	}
}

// FactorFunc gives the factor from a function of the ratio and the window. The function must always give the same number
// for the same window. It cannot be written to JSON.
func FactorFunc(factor func(ratio float32, window appdimens.Metrics) float32) Option {
	return func(d *draft) {
		if factor == nil {
			d.fail(errors.New("FactorFunc needs a function"))
			return
		}
		d.set.curve = some(curve{kind: code, code: factor})
	}
}

// Multiplier multiplies the factor.
func Multiplier(m float32) Option {
	return func(d *draft) { d.set.multiplier = some(m) }
}

// Clamp limits the factor.
func Clamp(lowest, highest float32) Option {
	return func(d *draft) { d.set.factor = limits{some(lowest), some(highest)} }
}

// MinFactor is the lower limit of the factor.
func MinFactor(lowest float32) Option {
	return func(d *draft) { d.set.factor.min = some(lowest) }
}

// MaxFactor is the upper limit of the factor.
func MaxFactor(highest float32) Option {
	return func(d *draft) { d.set.factor.max = some(highest) }
}

// ClampValue limits the result and keeps its sign. Useful for touch targets. The result of a formula is not limited.
func ClampValue(lowest, highest float32) Option {
	return func(d *draft) { d.set.value = limits{some(lowest), some(highest)} }
}

// MinValue is the lower limit of the result.
func MinValue(lowest float32) Option {
	return func(d *draft) { d.set.value.min = some(lowest) }
}

// MaxValue is the upper limit of the result.
func MaxValue(highest float32) Option {
	return func(d *draft) { d.set.value.max = some(highest) }
}

// AspectRatio tells whether the factor also follows the aspect ratio.
func AspectRatio(on bool) Option {
	return func(d *draft) { d.set.aspectRatio = some(on) }
}

// Sensitivity is how much the factor follows the aspect ratio. The default is [appdimens.Sensitivity].
func Sensitivity(k float32) Option {
	return func(d *draft) { d.set.sensitivity = some(k) }
}

// FollowFontScale makes text follow the font scale of the user entirely. It is the default.
func FollowFontScale() Option {
	return func(d *draft) { d.set.font = some(fontPolicy{max: infinity}) }
}

// MaxFontScale makes text follow the font scale of the user up to this scale.
func MaxFontScale(highest float32) Option {
	return func(d *draft) {
		if !(highest > 0 && highest < infinity) {
			d.fail(errors.New("fontScale: the maximum must be a finite number above 0"))
			return
		}
		d.set.font = some(fontPolicy{max: highest})
	}
}

// IgnoreFontScale makes text ignore the font scale of the user. Avoid it for text that people read.
func IgnoreFontScale() Option {
	return func(d *draft) { d.set.font = some(fontPolicy{ignore: true}) }
}

// IgnoreMultiWindow tells whether the factor is 1 while the app shares the screen.
func IgnoreMultiWindow(on bool) Option {
	return func(d *draft) { d.set.ignoreMulti = some(on) }
}

// Formula gives the final value from a text formula, such as "base * pow(sw / 360, 0.8)". It replaces the computed one.
//
// The [guide] lists the names and functions. A formula has no loops, no assignments and no access to the program, so one
// that came from the network is safe to run.
//
// [guide]: https://github.com/bodenberg/appdimens-go/blob/main/docs/CUSTOM.md#text-formulas
func Formula(text string) Option {
	return func(d *draft) {
		f, err := parseFormula(text)
		if err != nil {
			d.fail(fmt.Errorf("formula: %w", err))
			return
		}
		d.set.final = some(final{formula: f})
	}
}

// ValueFunc gives the final value from a function of the value and the window. The function must always give the same
// number for the same input. It cannot be written to JSON.
func ValueFunc(value func(base float32, window appdimens.Metrics) float32) Option {
	return func(d *draft) {
		if value == nil {
			d.fail(errors.New("ValueFunc needs a function"))
			return
		}
		d.set.final = some(final{code: value})
	}
}

// Rule adds settings that apply only in some windows. When several rules match, all apply in order and the last one
// wins, setting by setting. The name appears in [Resolved.Rules]; without one it is "#" and the position.
func Rule(name string, when Match, options ...Option) Option {
	return func(d *draft) {
		position := len(d.rules)
		if d.inRule {
			d.fail(errors.New("a rule cannot be inside another one"))
			return
		}
		inner := draft{inRule: true}
		for _, option := range options {
			option(&inner)
		}
		d.rules = append(d.rules, rule{name: name, when: when.condition(), set: inner.set})
		if inner.err != nil {
			d.fail(fmt.Errorf("rules[%d]: %w", position, inner.err))
		}
	}
}

// Match is when a rule applies. Everything set must hold, and an empty Match always does.
type Match struct {
	SmallestWidth, Width, Height Range
	// AspectRatio is the longer side divided by the shorter one.
	AspectRatio Range
	// Devices where it applies; nil for all of them.
	Devices []appdimens.Device
	// Orientation of the window; the zero value for any.
	Orientation appdimens.Orientation
	// MultiWindow is whether the app shares the screen; the zero value for any.
	MultiWindow Switch
}

// Range is an interval of sizes. The zero value has every size. Make others with [AtLeast], [Below] and [Between].
type Range struct{ min, max opt[float32] }

// AtLeast has this size and everything above it.
func AtLeast(lowest float32) Range { return Range{min: some(lowest)} }

// Below has everything under this size, without it.
func Below(highest float32) Range { return Range{max: some(highest)} }

// Between has the sizes from the lowest, included, to the highest, not included.
func Between(lowest, highest float32) Range { return Range{some(lowest), some(highest)} }

func (r Range) has(v float32) bool {
	return (!r.min.ok || v >= r.min.v) && (!r.max.ok || v < r.max.v)
}

// Switch is a condition that can be on, off or of no importance.
type Switch uint8

const (
	Either Switch = iota // Either does not matter.
	On                   // On must be true.
	Off                  // Off must be false.
)

func (m Match) condition() condition {
	c := condition{
		smallestWidth: m.SmallestWidth, width: m.Width, height: m.Height, aspectRatio: m.AspectRatio,
		orientation: m.Orientation, multi: m.MultiWindow,
	}
	if m.Devices != nil {
		c.devices = some(uint16(0))
		for _, device := range m.Devices {
			c.devices.v |= 1 << device
		}
	}
	return c
}

type condition struct {
	smallestWidth, width, height, aspectRatio Range
	devices                                   opt[uint16] // one bit per device
	orientation                               appdimens.Orientation
	multi                                     Switch
}

func (c *condition) matches(m *appdimens.Metrics) bool {
	return c.smallestWidth.has(m.SmallestWidth) && c.width.has(m.Width) && c.height.has(m.Height) &&
		c.aspectRatio.has(m.AspectRatio()) &&
		(!c.devices.ok || c.devices.v&(1<<m.Device) != 0) &&
		(c.orientation == appdimens.AutoOrientation || c.orientation == m.Orientation) &&
		(c.multi == Either || (c.multi == On) == m.MultiWindow)
}

func (c *condition) check() error {
	return errors.Join(
		finite("smallestWidth", c.smallestWidth.min, c.smallestWidth.max), finite("width", c.width.min, c.width.max),
		finite("height", c.height.min, c.height.max), finite("aspectRatio", c.aspectRatio.min, c.aspectRatio.max),
	)
}

type rule struct {
	name string
	when condition
	set  settings
}
