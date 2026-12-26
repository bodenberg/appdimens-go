package appdimens

import (
	"math"
	"strings"
)

// Device is where the interface runs.
type Device uint8

const (
	// AutoDevice is a tablet from a smallest width of 600, and a phone below it.
	AutoDevice Device = iota
	Phone             // Phone is a phone, or anything small without a better name.
	Tablet            // Tablet is a tablet or an open foldable.
	Desktop           // Desktop is a desktop or laptop computer.
	TV                // TV is a television.
	Watch             // Watch is a watch.
	Car               // Car is the screen of a car.
	VR                // VR is a virtual reality headset.
)

var deviceNames = [...]string{"auto", "phone", "tablet", "desktop", "tv", "watch", "car", "vr"}

// Devices returns every device, in the order of the family.
func Devices() []Device { return []Device{Phone, Tablet, Desktop, TV, Watch, Car, VR} }

// String returns the name used in JSON documents, such as "tv".
func (d Device) String() string { return nameOf(deviceNames[:], int(d)) }

// ParseDevice returns the device with this name, ignoring case.
func ParseDevice(name string) (Device, bool) {
	for _, d := range Devices() {
		if strings.EqualFold(d.String(), name) {
			return d, true
		}
	}
	return AutoDevice, false
}

func nameOf(names []string, i int) string {
	if i < len(names) {
		return names[i]
	}
	return "unknown"
}

// Orientation says how the window is held.
type Orientation uint8

const (
	// AutoOrientation is landscape when the window is wider than tall. A square is portrait.
	AutoOrientation Orientation = iota
	Portrait
	Landscape
)

// String returns the name used in JSON documents, such as "portrait".
func (o Orientation) String() string {
	return nameOf([]string{"auto", "portrait", "landscape"}, int(o))
}

// Metrics is a snapshot of one window. Every size depends only on this and on the value.
//
// Only Width and Height are needed. A field that is zero, negative or not finite takes the default written beside it.
// Do not compute sizes before the window has its first layout: with a side of 0, most results are 0.
type Metrics struct {
	// Width and Height of the window in logical pixels (dp), the unit of Fyne, of unit.Dp in Gio, and of the layout
	// size in Ebitengine.
	Width, Height float32
	// Density is how many physical pixels a logical one has: the scale factor of the window. Default: 1.
	Density float32
	// FontScale is the text size that the user chose in the system. Default: 1.
	FontScale float32
	// SmallestWidth is the shorter side of the device. In split screen it can be larger than both sides of the window.
	// Default: the shorter side of the window.
	SmallestWidth float32
	// PPI is how many physical pixels an inch of the panel has, for millimeters, centimeters and inches.
	// Default: 160 × Density, which is only an estimate.
	PPI float32
	// Orientation told by the system. Default: the shape of the window decides.
	Orientation Orientation
	// Device where the interface runs. Default: a phone, or a tablet from a smallest width of 600.
	Device Device
	// MultiWindow is true while the app shares the screen with another one.
	MultiWindow bool
}

// FromPixels returns the metrics of a window measured in physical pixels, with density physical pixels per logical one.
func FromPixels(width, height int, density float32) Metrics {
	density = positive(density, 1)
	return Metrics{Width: float32(width) / density, Height: float32(height) / density, Density: density}
}

func positive(v, otherwise float32) float32 {
	if v > 0 && v <= math.MaxFloat32 {
		return v
	}
	return otherwise
}

// Complete returns the metrics with every default in place of what is missing. The functions of custom strategies
// receive them like this.
//
// To change a window, change the original metrics and not the complete ones, where the smallest width, the orientation
// and the device are already decided.
func (m Metrics) Complete() Metrics {
	m = m.clean()
	m.Density = positive(m.Density, 1)
	m.FontScale = positive(m.FontScale, 1)
	m.SmallestWidth = positive(m.SmallestWidth, m.ShortSide())
	m.PPI = positive(m.PPI, positive(160*m.Density, math.MaxFloat32))
	if m.Orientation == AutoOrientation {
		m.Orientation = Portrait
		if m.Width > m.Height {
			m.Orientation = Landscape
		}
	}
	if m.Device == AutoDevice {
		m.Device = Phone
		if m.SmallestWidth >= 600 {
			m.Device = Tablet
		}
	}
	return m
}

// clean replaces what is not a size by 0, so that metrics can be compared: a NaN would never be equal to itself.
func (m Metrics) clean() Metrics {
	for _, v := range []*float32{&m.Width, &m.Height, &m.Density, &m.FontScale, &m.SmallestWidth, &m.PPI} {
		*v = positive(*v, 0)
	}
	return m
}

// ShortSide returns the shorter side of the window.
func (m Metrics) ShortSide() float32 { return min(m.Width, m.Height) }

// LongSide returns the longer side of the window.
func (m Metrics) LongSide() float32 { return max(m.Width, m.Height) }

// Diagonal returns the diagonal of the window in logical pixels.
func (m Metrics) Diagonal() float32 { return float32(hypot(float64(m.Width), float64(m.Height))) }

// Perimeter returns the width plus the height, as the family calls it.
func (m Metrics) Perimeter() float32 { return m.Width + m.Height }

// AspectRatio returns the longer side divided by the shorter one, or 1 when a side is 0.
func (m Metrics) AspectRatio() float32 {
	if m.ShortSide() > 0 {
		return m.LongSide() / m.ShortSide()
	}
	return 1
}

// IsLandscape tells whether the window is in landscape.
func (m Metrics) IsLandscape() bool {
	if m.Orientation == AutoOrientation {
		return m.Width > m.Height
	}
	return m.Orientation == Landscape
}

// hypot is the plain formula. The sides are 32-bit numbers, so their squares always fit in 64 bits. The conversions
// keep the compiler from joining the product and the sum, which would round differently on some processors.
func hypot(a, b float64) float64 { return math.Sqrt(float64(a*a) + float64(b*b)) }
