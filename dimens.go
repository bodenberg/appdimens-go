package appdimens

import (
	"math"
	"strconv"
	"strings"
)

// Dimens gives the sizes of one window. Make it with [New], which computes every factor once, and keep one per window.
//
// Results are logical pixels and are not rounded. The names ending in Px give physical pixels. Round only when drawing.
//
// Everything except [Dimens.Update] only reads, so goroutines can share a Dimens that nobody updates.
type Dimens struct {
	table [strategyCount][3][2]float32 // by strategy, qualifier, and with aspect ratio
	given Metrics
	full  Metrics
}

// New computes the factors of a window. It costs well under a microsecond on a desktop.
func New(m Metrics) *Dimens {
	d := &Dimens{}
	d.compute(m)
	return d
}

func (d *Dimens) compute(m Metrics) {
	d.given, d.full = m.clean(), m.Complete()
	kLog := Sensitivity * logAspectRatio(&d.full)
	for s := range d.table {
		for q := range d.table[s] {
			f := &d.table[s][q]
			f[0], f[1] = factors(Strategy(s), float64(Qualifier(q).read(&d.full)), &d.full, kLog)
		}
	}
}

// Metrics returns the metrics that were given, without the defaults. Change them and pass them to [Dimens.Update].
func (d *Dimens) Metrics() Metrics { return d.given }

// Window returns the metrics with every default in its place. See [Metrics.Complete].
func (d *Dimens) Window() Metrics { return d.full }

// Update changes the window. It returns whether the window was different, that is, whether the layout must run again.
func (d *Dimens) Update(m Metrics) bool {
	if m.clean() == d.given {
		return false
	}
	d.compute(m)
	return true
}

// Factor returns the factor of a token, without the font scale and the density.
func (d *Dimens) Factor(t Token) float32 {
	if t.IgnoreMultiWindow && d.full.MultiWindow {
		return 1
	}
	f := &d.table[t.Strategy][t.Inverter.apply(t.Qualifier, d.full.IsLandscape())]
	if t.AspectRatio {
		return f[1]
	}
	return f[0]
}

// FactorSensitivity returns the factor of a token with the aspect ratio and a sensitivity of your own, instead of
// [Sensitivity]. It is computed on each call.
func (d *Dimens) FactorSensitivity(t Token, sensitivity float32) float32 {
	if t.IgnoreMultiWindow && d.full.MultiWindow {
		return 1
	}
	axis := t.Inverter.apply(t.Qualifier, d.full.IsLandscape()).read(&d.full)
	_, f := factors(t.Strategy, float64(axis), &d.full, float64(sensitivity)*logAspectRatio(&d.full))
	return f
}

// Resolve returns the size of a value for any token of the family.
func (d *Dimens) Resolve(value float32, t Token) float32 {
	value *= d.Factor(t)
	if t.Kind == Sp {
		value *= d.full.FontScale
	}
	if t.Px {
		value *= d.full.Density
	}
	return value
}

// Dimen returns the size of a text such as "16asdp", for themes and configuration files.
//
// Besides the short names it knows dp, px, mm, cm, inch, in, and the percentages spaceSw, spaceW, spaceH, vw and vh.
func (d *Dimens) Dimen(text string) (float32, error) {
	trimmed := strings.TrimSpace(text)
	// A name never has a digit, so the number ends at the last digit or point.
	end := strings.LastIndexAny(trimmed, "0123456789.") + 1
	number, err := strconv.ParseFloat(trimmed[:end], 32)
	if err != nil || math.IsInf(number, 0) {
		return 0, nameError(text)
	}
	value := float32(number)
	switch name := strings.TrimSpace(trimmed[end:]); name {
	case "dp":
		return value, nil
	case "px":
		return d.ToDp(value, UnitPx), nil
	case "mm":
		return d.MM(value), nil
	case "cm":
		return d.CM(value), nil
	case "in", "inch":
		return d.Inch(value), nil
	case "vw", "spaceW":
		return d.SpaceW(value), nil
	case "vh", "spaceH":
		return d.SpaceH(value), nil
	case "spaceSw":
		return d.SpaceSw(value), nil
	default:
		t, err := ParseToken(name)
		if err != nil {
			return 0, nameError(text)
		}
		return d.Resolve(value, t), nil
	}
}

// SpaceW returns a percentage of the width of the window.
func (d *Dimens) SpaceW(percent float32) float32 { return percent / 100 * d.full.Width }

// SpaceH returns a percentage of the height of the window.
func (d *Dimens) SpaceH(percent float32) float32 { return percent / 100 * d.full.Height }

// SpaceSw returns a percentage of the smallest side.
func (d *Dimens) SpaceSw(percent float32) float32 { return percent / 100 * d.full.SmallestWidth }

// Rotate returns the first value in portrait and the second in landscape.
//
//	padding := d.Sdp(appdimens.Rotate[float32](d, 16, 8))
func Rotate[T any](d *Dimens, portrait, landscape T) T {
	if d.full.IsLandscape() {
		return landscape
	}
	return portrait
}

// Mode returns special on this device and value on the others.
func Mode[T any](d *Dimens, value T, device Device, special T) T {
	if d.full.Device == device {
		return special
	}
	return value
}

// From is a value to use when a side of the window has at least Min logical pixels. See [Qualify].
type From[T any] struct {
	Min   float32
	Value T
}

// Qualify returns the value of the largest minimum that the side reaches, or value when it reaches none.
//
//	columns := appdimens.Qualify(d, 1, appdimens.Width, appdimens.From[int]{600, 2}, appdimens.From[int]{1200, 4})
func Qualify[T any](d *Dimens, value T, side Qualifier, rules ...From[T]) T {
	size, best := side.read(&d.full), float32(math.Inf(-1))
	for _, r := range rules {
		if size >= r.Min && r.Min > best {
			best, value = r.Min, r.Value
		}
	}
	return value
}

// Scaler is a way to scale of your own. The package [github.com/bodenberg/appdimens-go/custom] has one that covers
// most needs. Scale receives complete metrics and returns the size for layout and for text, in logical pixels.
type Scaler interface {
	Scale(value float32, window Metrics) (dp, sp float32)
}

// Cdp returns a layout size with a custom strategy, which is computed on each call. For many values, use Resolve of
// the strategy once per window.
func (d *Dimens) Cdp(value float32, s Scaler) float32 {
	dp, _ := s.Scale(value, d.full)
	return dp
}

// CdpPx is [Dimens.Cdp] in physical pixels.
func (d *Dimens) CdpPx(value float32, s Scaler) float32 { return d.Cdp(value, s) * d.full.Density }

// Csp returns a text size with a custom strategy, which decides how far to follow the font scale.
func (d *Dimens) Csp(value float32, s Scaler) float32 {
	_, sp := s.Scale(value, d.full)
	return sp
}

// CspPx is [Dimens.Csp] in physical pixels.
func (d *Dimens) CspPx(value float32, s Scaler) float32 { return d.Csp(value, s) * d.full.Density }
