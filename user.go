package main

type Role int

const (
	ADMIN Role = iota
	VIEWER
)

type UserContext struct{ Role Role }
