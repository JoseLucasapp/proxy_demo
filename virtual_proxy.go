package main

import "sync"

// Adia a criação do RealVideoService até o primeiro uso.
type VirtualVideoProxy struct {
	once sync.Once
	real *RealVideoService
}

func NewVirtualVideoProxy() *VirtualVideoProxy { return &VirtualVideoProxy{} }

func (p *VirtualVideoProxy) Stream(id string) (Video, error) {
	p.once.Do(func() {
		p.real = &RealVideoService{}
	})
	return p.real.Stream(id)
}
