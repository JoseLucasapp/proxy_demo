package main

import (
	"fmt"
	"time"
)

type RealVideoService struct{}

func (r *RealVideoService) Stream(id string) (Video, error) {
	fmt.Println(">> RealVideoService iniciado (download do CDN)...")
	time.Sleep(1200 * time.Millisecond) // Simula latência (download pesado)
	b := []byte(fmt.Sprintf("VIDEO::%s::%d", id, time.Now().UnixNano()))
	return Video{ID: id, Bytes: b}, nil
}
