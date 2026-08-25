package scan

import (
	"math"
)

type SampleBuilder struct {
	start float64
	end   float64
	count int
	step  float64
}

func NewSampleBuilder(start, end float64, count int) SampleBuilder {
	step := math.Pow(end/start, 1/float64(count-1))
	return SampleBuilder{start: start, end: end, count: count, step: step}
}

func (b SampleBuilder) At(i int) float64 {
	if i <= 0 {
		return b.start
	}
	if i >= b.count-1 {
		return b.end
	}
	return b.start * math.Pow(b.step, float64(i))
}

func (b SampleBuilder) Count() int {
	return b.count
}

func (b SampleBuilder) Step() float64 {
	return b.step
}

func (b SampleBuilder) Last() float64 {
	return b.end
}

func (b SampleBuilder) Densities() []float64 {
	out := make([]float64, b.count)
	for i := range out {
		out[i] = b.At(i)
	}
	return out
}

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

func (b SampleBuilder) DecadeCount() float64 {
	return math.Log10(b.end / b.start)
}
