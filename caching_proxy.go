package main

import "sync"

// armazena em memória os resultados por ID.
type CachingVideoProxy struct {
	target VideoService
	mu     sync.RWMutex
	cache  map[string]Video
}

func NewCachingVideoProxy(target VideoService) *CachingVideoProxy {
	return &CachingVideoProxy{target: target, cache: make(map[string]Video)}
}

func (p *CachingVideoProxy) Stream(id string) (Video, error) {
	p.mu.RLock()
	if v, ok := p.cache[id]; ok {
		p.mu.RUnlock()
		return v, nil
	}
	p.mu.RUnlock()

	v, err := p.target.Stream(id)
	if err != nil {
		return Video{}, err
	}

	p.mu.Lock()
	p.cache[id] = v
	p.mu.Unlock()
	return v, nil
}

func (p *CachingVideoProxy) CacheSize() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.cache)
}
