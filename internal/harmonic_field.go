package internal

import "fmt"

// Chord represents a triad built from a scale degree within a scale.
type Chord struct {
	Root    ScaleNote
	Degree  int // 1-based scale degree (1..7)
	Notes   []ScaleNote
	Quality string // e.g. "maj7", "m7", "7", "m7b5", "dim7", "aug7", "unknown"
}

// String returns a short human-readable representation of the chord,
// combining the root note spelling and the chord quality.
func (c Chord) String() string {
	return fmt.Sprintf("%s %s", c.Root.String(), c.Quality)
}

// BuildHarmonicField builds the triadic harmonic field (seven triads) from a
// seven-note diatonic scale provided as a slice of `ScaleNote` (usually from BuildMode).
// Each returned `Chord` contains the root, its degree, the three chord notes
// (root, third, fifth) and a best-effort `Quality` classification.
func BuildHarmonicField(scale []ScaleNote) []Chord {
	if len(scale) == 0 {
		return nil
	}

	// Expect a 7-note diatonic scale; if different length, still attempt modulo indexing.
	res := make([]Chord, 0, 7)
	for i := 0; i < 7 && i < len(scale); i++ {
		root := scale[i]
		third := scale[(i+2)%len(scale)]
		fifth := scale[(i+4)%len(scale)]
		seventh := scale[(i+6)%len(scale)]

		r := semitoneOf(root)
		t := semitoneOf(third)
		f := semitoneOf(fifth)
		s := semitoneOf(seventh)

		thirdInt := (t - r + 12) % 12
		fifthInt := (f - r + 12) % 12
		seventhInt := (s - r + 12) % 12

		quality := "unknown"

		// Classify common diatonic seventh-chord qualities by intervals from root.
		switch {
		case thirdInt == 4 && fifthInt == 7 && seventhInt == 11:
			quality = "maj7"
		case thirdInt == 3 && fifthInt == 7 && seventhInt == 10:
			quality = "m7"
		case thirdInt == 4 && fifthInt == 7 && seventhInt == 10:
			quality = "7"
		case thirdInt == 3 && fifthInt == 6 && seventhInt == 10:
			quality = "m7b5" // half-diminished
		case thirdInt == 3 && fifthInt == 6 && seventhInt == 9:
			quality = "dim7"
		case thirdInt == 4 && fifthInt == 8 && seventhInt == 10:
			quality = "aug7"
		default:
			// If no clear seventh-quality match, fall back to triad quality name plus seventh info.
			switch {
			case thirdInt == 4 && fifthInt == 7:
				quality = "major+?7"
			case thirdInt == 3 && fifthInt == 7:
				quality = "minor+?7"
			case thirdInt == 3 && fifthInt == 6:
				quality = "diminished+?7"
			case thirdInt == 4 && fifthInt == 8:
				quality = "augmented+?7"
			}
		}

		notes := []ScaleNote{root, third, fifth, seventh}
		res = append(res, Chord{Root: root, Degree: i + 1, Notes: notes, Quality: quality})
	}

	return res
}

// semitoneOf returns the absolute semitone value (C=0..B=11) for a ScaleNote,
// taking into account accidentals (flat/sharp/double-flat/double-sharp).
func semitoneOf(s ScaleNote) int {
	base := baseSemitone(s.naturalNote.name)
	offset := 0
	if s.isDoubleSharp {
		offset += 2
	}
	if s.isDoubleFlat {
		offset -= 2
	}
	if s.isSharp {
		offset += 1
	}
	if s.isFlat {
		offset -= 1
	}
	v := (base + offset) % 12
	if v < 0 {
		v += 12
	}
	return v
}
