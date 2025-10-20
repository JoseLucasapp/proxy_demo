package main

import (
	"bytes"
	"flag"
	"fmt"
	"time"
)

func main() {
	roleFlag := flag.String("role", "admin", "admin|viewer")
	flag.Parse()

	role := ADMIN
	if *roleFlag == "viewer" {
		role = VIEWER
	}
	ctx := &UserContext{Role: role}
	fmt.Println("Tipo de usuário inicial:", map[Role]string{ADMIN: "ADMIN", VIEWER: "VIEWER"}[ctx.Role])

	// Virtual -> Cache -> Auth
	virtual := NewVirtualVideoProxy()
	cached := NewCachingVideoProxy(virtual)
	secured := NewAuthVideoProxy(cached, ctx)

	t1 := time.Now()
	v1, err := secured.Stream("trailers/ep1")
	d1 := time.Since(t1)
	if err != nil {
		fmt.Println("1ª chamada ERRO:", err)
	} else {
		fmt.Printf("Primeiro: %d ms\n", d1.Milliseconds())
		fmt.Printf("Bytes v1: %d | Cache size: %d\n", len(v1.Bytes), cached.CacheSize())
	}

	// cache
	t2 := time.Now()
	v2, err := secured.Stream("trailers/ep1")
	d2 := time.Since(t2)
	if err != nil {
		fmt.Println("2ª chamada ERRO:", err)
	} else {
		fmt.Printf("Segundo (cache): %d ms | Bytes v2: %d | Iguais? %v\n",
			d2.Milliseconds(), len(v2.Bytes), bytes.Equal(v1.Bytes, v2.Bytes))
	}

	ctx.Role = VIEWER
	fmt.Println("Tipo de usuário atual:", map[Role]string{ADMIN: "ADMIN", VIEWER: "VIEWER"}[ctx.Role])
	if _, err := secured.Stream("trailers/ep2"); err != nil {
		fmt.Println("Proteção OK:", err.Error())
	}
}
