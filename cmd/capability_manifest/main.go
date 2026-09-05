package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/domye/campus/internal/composition"
)

func main() {
	metadata, err := composition.Metadata()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(metadata); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
