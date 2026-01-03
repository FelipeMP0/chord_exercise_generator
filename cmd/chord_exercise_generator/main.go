package main

import (
	"fmt"
	"os"

	"github.com/FelipeMP0/chord_exercise_generator/internal"
)

func main() {
	root := internal.NewScaleNote(internal.NATURAL_NOTE_C, false, false, false, false)
	outDir := "out"
	reports, err := internal.WriteProgressionInversionFiles(root, internal.Ionian, []int{2, 5, 1}, outDir)
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}

	for _, r := range reports {
		fmt.Println(r)
	}
	fmt.Printf("Wrote %d files to %s\n", len(reports), outDir)
}
