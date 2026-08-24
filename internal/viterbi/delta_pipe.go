package viterbi

type vitPipe struct {
	open bool
	tags map[int]string
}

func newVitPipe() *vitPipe {
	return &vitPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *vitPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *vitPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealVitPipe(n int) {
	p := newVitPipe()
	p.Close()
	p.tag(0, "delta")
	_ = n
}
