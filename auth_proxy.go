package main

import "errors"

// controla acesso por tipo de usuário.
type AuthVideoProxy struct {
	target VideoService
	ctx    *UserContext
}

func NewAuthVideoProxy(target VideoService, ctx *UserContext) *AuthVideoProxy {
	return &AuthVideoProxy{target: target, ctx: ctx}
}

func (p *AuthVideoProxy) Stream(id string) (Video, error) {
	if p.ctx == nil || p.ctx.Role != ADMIN {
		return Video{}, errors.New("acesso negado: requer ADMIN")
	}
	return p.target.Stream(id)
}
