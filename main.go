package main

import (
	"embed"

	"github.com/issy20/lexi/cmd"
)

//go:embed data
var dataFS embed.FS

func main() {
	cmd.DataFS = dataFS
	cmd.Execute()
}
