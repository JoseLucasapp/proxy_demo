package main

type VideoService interface {
	Stream(id string) (Video, error)
}
