package main

import (
	_ "embed"

	"clash-moon/internal/app"
)

//go:embed mygo.json
var manifest []byte

func main() { app.Run(manifest) }
