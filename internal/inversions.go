package internal

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// invertNotes returns a new slice with the chord notes rotated so that the
// note at position `inversion` becomes the first (lowest) note and the
// following notes maintain their order wrapping around.
func invertNotes(notes []ScaleNote, inversion int) []ScaleNote {
	n := len(notes)
	if n == 0 {
		return nil
	}
	inv := ((inversion % n) + n) % n
	res := make([]ScaleNote, 0, n)
	for i := 0; i < n; i++ {
		res = append(res, notes[(inv+i)%n])
	}
	return res
}

// WriteChordProgressionXMLFromNoteLists builds MusicXML from explicit note
// lists for each measure (one measure per chord). It mirrors
// WriteChordProgressionXML but accepts pre-ordered notes for each measure.
func WriteChordProgressionXMLFromNoteLists(noteLists [][]ScaleNote) (string, error) {
	if len(noteLists) == 0 {
		return "", fmt.Errorf("no note lists provided")
	}

	// Build minimal ScorePartwise struct similar to WriteChordProgressionXML
	sp := ScorePartwise{Version: "4.0"}
	sp.PartList = PartList{ScorePart: ScorePart{ID: "P1", PartName: "Part"}}
	p := Part{ID: "P1"}

	for i, notes := range noteLists {
		meas := Measure{Number: i + 1}
		if i == 0 {
			meas.Attributes = &Attributes{Divisions: 1, Key: Key{Fifths: 0}, Time: Time{Beats: 4, BeatType: 4}, Clef: Clef{Sign: "F", Line: 4}}
		}

		// Assign ascending octaves within the measure (root lowest)
		prevAbs := -100000
		rootOctave := 3
		for _, sn := range notes {
			step := sn.naturalNote.String()
			var alterPtr *int
			if sn.isDoubleSharp {
				v := 2
				alterPtr = &v
			} else if sn.isDoubleFlat {
				v := -2
				alterPtr = &v
			} else if sn.isSharp {
				v := 1
				alterPtr = &v
			} else if sn.isFlat {
				v := -1
				alterPtr = &v
			}

			base := semitoneOf(sn)
			oct := rootOctave
			abs := base + oct*12
			for abs <= prevAbs {
				oct++
				abs = base + oct*12
			}

			note := Note{Pitch: &Pitch{Step: step, Alter: alterPtr, Octave: oct}, Duration: 1, Voice: 1, Type: "quarter"}
			meas.Notes = append(meas.Notes, note)
			prevAbs = abs
		}

		p.Measures = append(p.Measures, meas)
	}

	sp.Part = p

	out, err := xml.MarshalIndent(sp, "", "  ")
	if err != nil {
		return "", err
	}
	return xml.Header + string(out) + "\n", nil
}

// WriteProgressionInversionFiles generates all inversion combinations for the
// supplied progression and writes one MusicXML file per combination into
// `outDir`. It returns a slice of report lines describing each combination
// and the corresponding filename.
func WriteProgressionInversionFiles(root ScaleNote, mode Mode, degrees []int, outDir string) ([]string, error) {
	if len(degrees) == 0 {
		return nil, fmt.Errorf("no degrees provided")
	}

	scale := BuildMode(root, mode)
	chords := BuildHarmonicField(scale)

	// build the list of chords for the requested degrees
	progression := make([]Chord, 0, len(degrees))
	for _, d := range degrees {
		if d < 1 || d > len(chords) {
			return nil, fmt.Errorf("degree out of range: %d", d)
		}
		progression = append(progression, chords[d-1])
	}

	// total combinations = 4^len(progression) (each chord has 4 inversion choices)
	m := len(progression)
	total := 1
	for i := 0; i < m; i++ {
		total *= 4
	}

	if err := os.MkdirAll(outDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create outDir: %w", err)
	}

	reports := make([]string, 0, total)

	for idx := 0; idx < total; idx++ {
		// decode idx into base-4 digits for inversions
		invs := make([]int, m)
		x := idx
		parts := make([]string, m)
		noteLists := make([][]ScaleNote, 0, m)
		for i := 0; i < m; i++ {
			inv := x % 4
			invs[i] = inv
			parts[i] = fmt.Sprintf("%d", inv)
			x = x / 4
		}
		// build note lists in progression order
		for i := 0; i < m; i++ {
			notes := progression[i].Notes
			invNotes := invertNotes(notes, invs[i])
			noteLists = append(noteLists, invNotes)
		}

		comboStr := strings.Join(parts, "-")
		filename := fmt.Sprintf("exercise_inv_%s.xml", comboStr)
		path := filepath.Join(outDir, filename)

		xmlStr, err := WriteChordProgressionXMLFromNoteLists(noteLists)
		if err != nil {
			return nil, fmt.Errorf("failed to build xml for combo %s: %w", comboStr, err)
		}
		if err := os.WriteFile(path, []byte(xmlStr), 0644); err != nil {
			return nil, fmt.Errorf("failed to write file %s: %w", path, err)
		}

		reports = append(reports, fmt.Sprintf("[%s] -> %s", comboStr, filename))
	}

	return reports, nil
}
