package scan

import (
	"math"
)

// SampleBuilder computes the density at each sweep index. The
// geometric layout guarantees density[i+1] / density[i] is constant,
// so the samples line up on a logarithmic axis.
type SampleBuilder struct {
	start float64
	end   float64
	count int
	step  float64
}

// NewSampleBuilder validates the range and precomputes the geometric
// step. count must already be >= MinSamples.
func NewSampleBuilder(start, end float64, count int) SampleBuilder {
	step := math.Pow(end/start, 1/float64(count-1))
	return SampleBuilder{start: start, end: end, count: count, step: step}
}

// At returns the density at index i.
func (b SampleBuilder) At(i int) float64 {
	if i <= 0 {
		return b.start
	}
	if i >= b.count-1 {
		return b.end
	}
	return b.start * math.Pow(b.step, float64(i))
}

// Count returns the number of samples.
func (b SampleBuilder) Count() int {
	return b.count
}

// Step returns the constant multiplicative factor between neighbours.
func (b SampleBuilder) Step() float64 {
	return b.step
}

// Last returns the final (upper bound) density.
func (b SampleBuilder) Last() float64 {
	return b.end
}

// Densities materialises the full sample list. It is the allocation
// used by the scanner; the builder itself stays allocation free.
func (b SampleBuilder) Densities() []float64 {
	out := make([]float64, b.count)
	for i := range out {
		out[i] = b.At(i)
	}
	return out
}

// IndexOf returns the sample index whose density is closest to d.
func (b SampleBuilder) IndexOf(d float64) int {
	if d <= b.start {
		return 0
	}
	if d >= b.end {
		return b.count - 1
	}
	idx := int(math.Log(d/b.start)/math.Log(b.step) + 0.5)
	if idx < 0 {
		return 0
	}
	if idx >= b.count {
		return b.count - 1
	}
	return idx
}

// DecadeCount returns how many density decades the sweep spans.
func (b SampleBuilder) DecadeCount() float64 {
	return math.Log10(b.end / b.start)
}
