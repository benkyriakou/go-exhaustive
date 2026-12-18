package main

import (
	"github.com/benkyriakou/go-exhaustive/exhaustive"

	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(exhaustive.Analyzer)
}
