package plasma

// evalPipe is closed before the caller receives the result; a
// follow-up tag write after Close panics.
type evalPipe struct {
	closed bool
	tags   map[string]float64
}

func (p *evalPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *evalPipe) tagLength(key string, length float64) {
	p.tags[key] = length
}

func sealEvalPipe(res Result) {
	p := &evalPipe{tags: map[string]float64{}}
	defer p.Close()
	p.Close()
	p.tagLength(res.Input.Key(), res.DebyeLength)
}
