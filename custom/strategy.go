package custom

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bodenberg/appdimens-go"
)

const referenceAR = 1.78

// Strategy is a way to scale, with an id. It is checked when it is made and never changes, so using it cannot fail and
// goroutines can share it. It is an [appdimens.Scaler].
type Strategy struct {
	id  string
	set settings
	// The rules of each ancestor and then its own. Sharing them keeps a long family small.
	rules [][]rule
}

var _ appdimens.Scaler = (*Strategy)(nil)

// New makes a strategy. The error says which setting is wrong.
func New(id string, options ...Option) (*Strategy, error) {
	return build(id, options, &Strategy{})
}

// Must returns the strategy and panics when there is an error. Use it for the variables of a package:
//
//	var hud = custom.Must(custom.New("hud", custom.By(custom.ShortSide), custom.Power(0.85)))
func Must(s *Strategy, err error) *Strategy {
	if err != nil {
		panic(err)
	}
	return s
}

// Extend makes a strategy that starts from this one. Its rules come after the ones it inherits.
func (s *Strategy) Extend(id string, options ...Option) (*Strategy, error) {
	return build(id, options, s)
}

func build(id string, options []Option, parent *Strategy) (*Strategy, error) {
	var d draft
	for _, option := range options {
		option(&d)
	}
	s, err := d.build(id, parent)
	if err != nil {
		return nil, fmt.Errorf("custom: %w", err)
	}
	return s, nil
}

func (d *draft) build(id string, parent *Strategy) (*Strategy, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("a strategy needs an id that is not blank")
	}
	s := &Strategy{id: id, set: d.set.over(&parent.set), rules: parent.rules}
	err := d.err
	if err == nil {
		err = s.set.check()
	}
	for i := range d.rules {
		if err == nil {
			err = errors.Join(d.rules[i].when.check(), d.rules[i].set.check())
			if err != nil {
				err = fmt.Errorf("rules[%d]: %w", i, err)
			}
		}
	}
	if len(d.rules) > 0 {
		// The full slice expression makes append copy, so that two children never write on each other.
		s.rules = append(parent.rules[:len(parent.rules):len(parent.rules)], d.rules)
	}
	// A rule can be right by itself and wrong together with the strategy.
	s.each(func(i int, r *rule) {
		if err == nil {
			together := settings{factor: r.set.factor.or(s.set.factor), value: r.set.value.or(s.set.value)}
			if err = together.checkLimits(); err != nil {
				err = fmt.Errorf("rule %s: %w", r.title(i), err)
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	return s, nil
}

func (s *Strategy) each(visit func(i int, r *rule)) {
	i := 0
	for _, part := range s.rules {
		for j := range part {
			visit(i, &part[j])
			i++
		}
	}
}

func (r *rule) title(i int) string {
	if r.name != "" {
		return r.name
	}
	return fmt.Sprintf("#%d", i)
}

// ID returns the id.
func (s *Strategy) ID() string { return s.id }

// Resolve computes the strategy for one window. Do it once per window and keep the result while drawing.
func (s *Strategy) Resolve(window appdimens.Metrics) *Resolved {
	r := &Resolved{}
	r.compute(s, window)
	return r
}

// Scale returns the size for layout and for text, as [Resolved.Dp] and [Resolved.Sp] do. It computes the strategy on
// each call.
func (s *Strategy) Scale(value float32, window appdimens.Metrics) (dp, sp float32) {
	var r Resolved
	r.compute(s, window)
	return r.Dp(value), r.Sp(value)
}

// Resolved is a strategy computed for one window. Goroutines can share it.
type Resolved struct {
	strategy    *Strategy
	window      appdimens.Metrics
	now         settings // after the rules, with every default
	axis        float32
	reference   float32
	curveFactor float32
	ratioFactor float32
	factor      float32
	finite      bool
	plain       bool // the size is only a multiplication
	fontScale   float32
}

func (r *Resolved) compute(s *Strategy, window appdimens.Metrics) {
	r.strategy, r.window = s, window.Complete()
	r.now = s.set.over(&defaults)
	s.each(func(_ int, rule *rule) {
		if rule.when.matches(&r.window) {
			r.now = rule.set.over(&r.now)
		}
	})
	now := &r.now
	r.axis = now.axis.v.read(&r.window)
	design := appdimens.Metrics{Width: now.reference.v.width, Height: now.reference.v.height}.Complete()
	r.reference = now.axis.v.read(&design)
	r.curveFactor, r.ratioFactor, r.factor, r.finite = 1, 1, 1, true
	r.fontScale = now.font.v.scale(r.window.FontScale)

	if now.ignoreMulti.v && r.window.MultiWindow {
		now.final.ok = false
	} else {
		in := r.inputs(0, 0)
		r.curveFactor = now.curve.v.factor(&in)
		if now.aspectRatio.v {
			r.ratioFactor = 1 + float32(now.sensitivity.v*ln(r.window.AspectRatio()/referenceAR))
		}
		factor := now.factor.apply(r.curveFactor * now.multiplier.v * r.ratioFactor)
		r.finite = isFinite(factor)
		if r.finite {
			r.factor = factor
		}
	}
	r.plain = !now.final.ok && now.value == limits{}
}

func (r *Resolved) inputs(base, scaled float32) inputs {
	return inputs{
		window: &r.window, axis: r.axis, reference: r.reference, design: r.now.reference.v,
		base: base, scaled: scaled, factor: r.factor,
	}
}

// Dp returns a layout size in logical pixels.
func (r *Resolved) Dp(base float32) float32 {
	if r.plain {
		return base * r.factor
	}
	return r.general(base)
}

func (r *Resolved) general(base float32) float32 {
	if f := r.now.final; f.ok && f.v.code != nil {
		return f.v.code(base, r.window)
	}
	// The limits act on the size and keep the sign, so a negative margin stays negative.
	scaled := base * r.factor
	switch {
	case scaled > 0:
		scaled = r.now.value.apply(scaled)
	case scaled < 0:
		scaled = -r.now.value.apply(-scaled)
	}
	if !r.now.final.ok {
		return scaled
	}
	in := r.inputs(base, scaled)
	return r.now.final.v.formula.evaluate(&in)
}

// Sp returns a text size in logical pixels, with the font scale that the strategy allows.
func (r *Resolved) Sp(base float32) float32 { return r.Dp(base) * r.fontScale }

// DpPx is [Resolved.Dp] in physical pixels.
func (r *Resolved) DpPx(base float32) float32 { return r.Dp(base) * r.window.Density }

// SpPx is [Resolved.Sp] in physical pixels.
func (r *Resolved) SpPx(base float32) float32 { return r.Sp(base) * r.window.Density }

// SpUnscaled returns a text size for a toolkit that multiplies by the font scale of the system itself.
func (r *Resolved) SpUnscaled(base float32) float32 { return r.Sp(base) / r.window.FontScale }

// Factor returns the factor, before the limits of the value and the formula.
func (r *Resolved) Factor() float32 { return r.factor }

// IsFinite is false when the strategy gave a factor that is not a finite number, such as a division by zero. The factor
// is then 1, so that the interface can still be drawn.
//
// It says nothing about a formula of the final value, whose result is given as it is.
func (r *Resolved) IsFinite() bool { return r.finite }

// Rules returns the rules that matched, by name or, without one, by position, such as "#0".
func (r *Resolved) Rules() []string {
	var names []string
	r.strategy.each(func(i int, rule *rule) {
		if rule.when.matches(&r.window) {
			names = append(names, rule.title(i))
		}
	})
	return names
}

// String explains in one line how the factor came out.
func (r *Resolved) String() string {
	now, out := &r.now, &strings.Builder{}
	fmt.Fprintf(out, "[%s] %s %s=%v / %v -> %s = %v",
		r.strategy.id, r.window.Device, now.axis.v, r.axis, r.reference, &now.curve.v, r.curveFactor)
	if now.multiplier.v != 1 {
		fmt.Fprintf(out, " × %v", now.multiplier.v)
	}
	if now.aspectRatio.v {
		fmt.Fprintf(out, " × aspect ratio %v", r.ratioFactor)
	}
	if now.factor.min.ok {
		fmt.Fprintf(out, ", at least %v", now.factor.min.v)
	}
	if now.factor.max.ok {
		fmt.Fprintf(out, ", at most %v", now.factor.max.v)
	}
	fmt.Fprintf(out, " => factor %v", r.factor)
	if !r.finite {
		out.WriteString(" (it was not finite)")
	}
	if now.ignoreMulti.v && r.window.MultiWindow {
		out.WriteString(" (it ignores the shared screen)")
	}
	if f := now.final; f.ok && f.v.formula != nil {
		fmt.Fprintf(out, ", then %s", f.v.formula.source)
	} else if f.ok {
		out.WriteString(", then code")
	}
	if rules := r.Rules(); len(rules) > 0 {
		fmt.Fprintf(out, ", rules: %s", strings.Join(rules, ", "))
	}
	return out.String()
}
