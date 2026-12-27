package appdimens

import "math"

// Unit is a unit of length.
//
// Millimeters, centimeters and inches are only true when [Metrics.PPI] is the real number of the panel. For one monitor,
// that is its width in pixels divided by its width in inches.
type Unit uint8

const (
	UnitMM   Unit = iota // UnitMM is a millimeter.
	UnitCM               // UnitCM is a centimeter.
	UnitInch             // UnitInch is an inch.
	UnitDp               // UnitDp is a logical pixel.
	UnitPx               // UnitPx is a physical pixel.
)

// String returns the abbreviation, such as "mm".
func (u Unit) String() string { return nameOf([]string{"mm", "cm", "inch", "dp", "px"}, int(u)) }

func (d *Dimens) length(value float32, u Unit) float64 {
	inches, density := float64(value), float64(d.full.Density)
	switch u {
	case UnitDp:
		return inches
	case UnitPx:
		return inches / density
	case UnitMM:
		inches /= 25.4
	case UnitCM:
		inches /= 2.54
	}
	return inches * float64(d.full.PPI) / density
}

// ToDp converts a length to logical pixels.
func (d *Dimens) ToDp(value float32, from Unit) float32 { return float32(d.length(value, from)) }

// ToPx converts a length to physical pixels.
func (d *Dimens) ToPx(value float32, from Unit) float32 {
	return float32(d.length(value, from) * float64(d.full.Density))
}

// ToSp converts a length for a toolkit that multiplies text by the font scale itself. It is divided by it here, so that
// the text keeps its physical size.
func (d *Dimens) ToSp(value float32, from Unit) float32 {
	return float32(d.length(value, from) / float64(d.full.FontScale))
}

// MM returns millimeters on the panel in logical pixels.
func (d *Dimens) MM(value float32) float32 { return d.ToDp(value, UnitMM) }

// CM returns centimeters on the panel in logical pixels.
func (d *Dimens) CM(value float32) float32 { return d.ToDp(value, UnitCM) }

// Inch returns inches on the panel in logical pixels.
func (d *Dimens) Inch(value float32) float32 { return d.ToDp(value, UnitInch) }

// Radius returns the radius, in logical pixels, of a circle with this diameter.
func (d *Dimens) Radius(diameter float32, from Unit) float32 {
	return float32(d.length(diameter, from) / 2)
}

// RadiusFromCircumference returns the radius, in logical pixels, of a circle with this circumference.
func (d *Dimens) RadiusFromCircumference(circumference float32, from Unit) float32 {
	return float32(d.length(circumference, from) / (2 * math.Pi))
}
