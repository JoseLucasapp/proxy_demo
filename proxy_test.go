package main

import (
	"bytes"
	"testing"
)

func TestCachingProxyCachesByID(t *testing.T) {
	cached := NewCachingVideoProxy(&RealVideoService{})
	v1, err := cached.Stream("x")
	if err != nil { t.Fatalf("erro: %v", err) }
	v2, err := cached.Stream("x")
	if err != nil { t.Fatalf("erro: %v", err) }

	if cached.CacheSize() != 1 {
		t.Fatalf("esperava cache=1, obteve %d", cached.CacheSize())
	}
	if !bytes.Equal(v1.Bytes, v2.Bytes) {
		t.Fatal("cache não retornou o mesmo conteúdo")
	}
}

func TestAuthProxyBlocksViewer(t *testing.T) {
	auth := NewAuthVideoProxy(&RealVideoService{}, &UserContext{Role: VIEWER})
	if _, err := auth.Stream("secret"); err == nil {
		t.Fatal("esperava erro de permissão para VIEWER")
	}
}