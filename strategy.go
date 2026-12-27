package appdimens

import "math"

// Strategy is a built-in way to scale. The comments give the factor that multiplies the value, for an axis of d logical
// pixels.
type Strategy uint8

const (
	// Scaled is d / 300. Names without a prefix, such as sdp.
	Scaled Strategy = iota
	// Auto is d / 300 up to 480 and then grows slowly. Prefix a. Good for apps that run on phones and desktops.
	Auto
	// Percent is d / 300, the same law as [Scaled]. Prefix p.
	Percent
	// Power is (d / 300)^0.75. Prefix pw.
	Power
	// Fluid is 0.8 up to 320, 1.2 from 768, and a straight line between. Prefix f.
	Fluid
	// Interpolated has half of the growth of [Scaled]. Prefix i.
	Interpolated
	// Logarithmic is 1 + 0.4 × ln(d / 300). Prefix log. Negative below about 24.6.
	Logarithmic
	// Diagonal is the diagonal of the window / 611.6305. Prefix dg. Ignores the axis.
	Diagonal
	// Perimeter is the width plus the height / 833. Prefix pr. Ignores the axis.
	Perimeter
	// Fit is the smaller of the ratios of the two sides to 300 × 533. Prefix ft. Ignores the axis. Good for games.
	Fit
	// Fill is the larger of those two ratios. Prefix fl. Ignores the axis.
	Fill
	// Density is the density of the screen. Prefix d. Ignores the axis.
	Density
)

const strategyCount = int(Density) + 1

var strategies = [strategyCount]struct{ name, prefix string }{
	{"scaled", ""}, {"auto", "a"}, {"percent", "p"}, {"power", "pw"}, {"fluid", "f"}, {"interpolated", "i"},
	{"logarithmic", "log"}, {"diagonal", "dg"}, {"perimeter", "pr"}, {"fit", "ft"}, {"fill", "fl"}, {"density", "d"},
}

// Strategies returns the 12 strategies, in the order of the family.
func Strategies() []Strategy {
	all := make([]Strategy, strategyCount)
	for i := range all {
		all[i] = Strategy(i)
	}
	return all
}

// String returns the name of the strategy, such as "scaled".
func (s Strategy) String() string {
	if int(s) < strategyCount {
		return strategies[s].name
	}
	return "unknown"
}

// Prefix returns the letters before the axis in the short names, such as "a" in asdp.
func (s Strategy) Prefix() string {
	if int(s) < strategyCount {
		return strategies[s].prefix
	}
	return ""
}

// Qualifier is the side of the window that drives the size.
type Qualifier uint8

const (
	SmallWidth Qualifier = iota // SmallWidth is the shorter side of the device: sdp.
	Height                      // Height is the height of the window: hdp.
	Width                       // Width is the width of the window: wdp.
)

// String returns the name of the side, such as "height".
func (q Qualifier) String() string {
	return nameOf([]string{"smallest width", "height", "width"}, int(q))
}

func (q Qualifier) read(m *Metrics) float32 {
	switch q {
	case Height:
		return m.Height
	case Width:
		return m.Width
	}
	return m.SmallestWidth
}

// Inverter reads another side in one orientation only. It does nothing on another side or in the other orientation.
type Inverter uint8

const (
	NoInverter Inverter = iota // NoInverter changes nothing.
	PhToLw                     // PhToLw is the height, but the width in landscape: hdpLw.
	PwToLh                     // PwToLh is the width, but the height in landscape: wdpLh.
	LhToPw                     // LhToPw is the height, but the width in portrait: hdpPw.
	LwToPh                     // LwToPh is the width, but the height in portrait: wdpPh.
	SwToLh                     // SwToLh is the smallest side, but the height in landscape: sdpLh.
	SwToLw                     // SwToLw is the smallest side, but the width in landscape: sdpLw.
	SwToPh                     // SwToPh is the smallest side, but the height in portrait: sdpPh.
	SwToPw                     // SwToPw is the smallest side, but the width in portrait: sdpPw.
)

var inverters = [...]struct {
	on        Qualifier
	landscape bool
	reads     Qualifier
	suffix    string
}{
	PhToLw: {Height, true, Width, "Lw"},
	PwToLh: {Width, true, Height, "Lh"},
	LhToPw: {Height, false, Width, "Pw"},
	LwToPh: {Width, false, Height, "Ph"},
	SwToLh: {SmallWidth, true, Height, "Lh"},
	SwToLw: {SmallWidth, true, Width, "Lw"},
	SwToPh: {SmallWidth, false, Height, "Ph"},
	SwToPw: {SmallWidth, false, Width, "Pw"},
}

func (i Inverter) apply(q Qualifier, landscape bool) Qualifier {
	if i == NoInverter || inverters[i].on != q || inverters[i].landscape != landscape {
		return q
	}
	return inverters[i].reads
}

const (
	baseWidth     = 300.0
	baseHeight    = 533.0
	baseDiagonal  = 611.6305
	basePerimeter = 833.0
	referenceAR   = 1.78
	adjustment    = 0.1 / 30

	// Sensitivity is how much the flag a follows the aspect ratio by default.
	Sensitivity = 0.08 / 30
)

// logAspectRatio is ln(long / short / 1.78), or 0 for a window without area.
func logAspectRatio(m *Metrics) float64 {
	if m.ShortSide() <= 0 {
		return 0
	}
	return math.Log(float64(m.LongSide()) / float64(m.ShortSide()) / referenceAR)
}

// factors gives the factor for an axis of d: plain, and with the aspect ratio. kLog is the sensitivity times
// logAspectRatio.
//
// It works in 64 bits and rounds once, so the small differences between processors disappear in the result.
func factors(s Strategy, d float64, m *Metrics, kLog float64) (plain, withAspectRatio float32) {
	ratio := d / baseWidth
	short, long := float64(m.ShortSide()), float64(m.LongSide())
	f := ratio
	switch s {
	case Scaled, Percent:
		// Here the aspect ratio is added to the slope. In the others it multiplies the factor.
		return float32(ratio), float32(1 + (d-baseWidth)*(adjustment+kLog))
	case Auto:
		if d > 480 {
			f = 1.6 + 0.4*math.Log(1+(d-480)/baseWidth)
		}
	case Power:
		f = math.Pow(ratio, 0.75)
	case Fluid:
		f = 0.8 + 0.4*min(max((d-320)/(768-320), 0), 1)
	case Interpolated:
		f = 1 + (ratio-1)*0.5
	case Logarithmic:
		f = 1 // before the first layout, because minus infinity would break one
		if d > 0 {
			f = 1 + 0.4*math.Log(ratio)
		}
	case Diagonal:
		f = hypot(short, long) / baseDiagonal
	case Perimeter:
		f = (short + long) / basePerimeter
	case Fit:
		f = min(short/baseWidth, long/baseHeight)
	case Fill:
		f = max(short/baseWidth, long/baseHeight)
	case Density:
		f = float64(m.Density)
	}
	return float32(f), float32(f * (1 + kLog))
}
