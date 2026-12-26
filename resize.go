package appdimens

import "math"

// MaxSteps is the most candidates a [ResizeRange] can have. What lies beyond them, the maximum included, is dropped.
const MaxSteps = 4096

// ResizeRange is a range of sizes from which to pick the largest that fits, such as the font size of a title in its box.
//
// The candidates are min, min + step, min + 2 × step, … and always max, up to [MaxSteps]. Nothing is allocated, and a
// search measures at most 13 times.
type ResizeRange struct {
	min, max, step float32
	more           int // candidates after the first
}

// NewResizeRange makes a range. The limits may come in any order. A step that is not positive leaves only the smaller.
func NewResizeRange(from, to, step float32) ResizeRange {
	if to < from {
		from, to = to, from
	}
	r := ResizeRange{min: from, max: to, step: step}
	if step > 0 && to > from {
		lo, hi, step := float64(from), float64(to), float64(step)
		whole := math.Floor((hi-lo)/step + 1e-4)
		// A last step very close to the maximum counts as the maximum.
		if lo+float64(whole*step) < hi-float64(step*1e-4) {
			whole++
		}
		r.more = int(min(whole, MaxSteps-1)) // limited before the conversion, which would not say that it overflowed
	}
	return r
}

// Len returns how many candidates there are. Never 0.
func (r ResizeRange) Len() int { return r.more + 1 }

// At returns the candidate at this position, in growing order. Outside the range it is the first or the last one.
func (r ResizeRange) At(i int) float32 {
	i = min(i, r.more)
	if i <= 0 {
		return r.min
	}
	// From the start each time, because adding the step again and again drifts.
	step := float64(r.step)
	value := float64(r.min) + float64(float64(i)*step)
	if value >= float64(r.max)-float64(step*1e-4) {
		return r.max
	}
	return float32(value)
}

// Largest returns the largest candidate for which fits is true, and false when there is none. fits must go from true to
// false only once as the size grows.
func (r ResizeRange) Largest(fits func(size float32) bool) (float32, bool) {
	low, high := 0, r.Len()
	for low < high {
		if middle := (low + high) / 2; fits(r.At(middle)) {
			low = middle + 1
		} else {
			high = middle
		}
	}
	if low == 0 {
		return 0, false
	}
	return r.At(low - 1), true
}

// FitBox returns the largest candidate whose measure fits in the box, or the smallest one when none does.
func (r ResizeRange) FitBox(width, height float32, measure func(size float32) (width, height float32)) float32 {
	size, ok := r.Largest(func(size float32) bool {
		w, h := measure(size)
		return w <= width && h <= height
	})
	if !ok {
		return r.min
	}
	return size
}
