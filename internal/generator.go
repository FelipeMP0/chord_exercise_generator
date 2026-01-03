package internal

import (
	"fmt"
	"os"
)

// WriteProgressionToFile builds a scale from the provided root and mode,
// generates MusicXML for the supplied progression degrees and writes it to
// the given file path.
func WriteProgressionToFile(root ScaleNote, mode Mode, degrees []int, path string) error {
	scale := BuildMode(root, mode)
	xmlStr, err := WriteChordProgressionXML(scale, degrees)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(xmlStr), 0644); err != nil {
		return fmt.Errorf("write error: %w", err)
	}
	return nil
}
