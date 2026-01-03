package internal

//go:generate stringer -type=Mode
type Mode uint8

const (
	Ionian     Mode = iota // Major scale
	Dorian                 // Minor scale with raised 6th
	Phrygian               // Minor scale with lowered 2nd
	Lydian                 // Major scale with raised 4th
	Mixolydian             // Major scale with lowered 7th
	Aeolian                // Natural minor scale
	Locrian                // Diminished scale with lowered 2nd and 5th
)

// modePatterns defines the semitone intervals for each Greek mode.
// Each pattern represents the scale degrees relative to the root.
var modePatterns = map[Mode][]int{
	Ionian:     {0, 2, 4, 5, 7, 9, 11}, // Major scale
	Dorian:     {0, 2, 3, 5, 7, 9, 10}, // Minor with raised 6th
	Phrygian:   {0, 1, 3, 5, 7, 8, 10}, // Minor with lowered 2nd
	Lydian:     {0, 2, 4, 6, 7, 9, 11}, // Major with raised 4th
	Mixolydian: {0, 2, 4, 5, 7, 9, 10}, // Major with lowered 7th
	Aeolian:    {0, 2, 3, 5, 7, 8, 10}, // Natural minor
	Locrian:    {0, 1, 3, 5, 6, 8, 10}, // Diminished with lowered 2nd and 5th
}

// BuildMode builds a scale of the specified Greek mode from a root ScaleNote.
// It uses natural note letters for scale degrees and computes required
// accidentals (double-flat, flat, natural, sharp, double-sharp) so each
// degree matches the target semitone for the mode pattern.
func BuildMode(root ScaleNote, mode Mode) []ScaleNote {
	// Retrieve the interval pattern for the requested mode.
	modePattern, exists := modePatterns[mode]
	if !exists {
		// Fallback to Ionian if mode is invalid (should not happen in practice).
		modePattern = modePatterns[Ionian]
	}

	// Compute the absolute semitone pitch of the root note.
	// Start with the base semitone of the natural note (C=0, D=2, ..., B=11).
	rootBase := baseSemitone(root.naturalNote.name)

	// Apply accidental offsets: double sharps/flats (±2), single sharps/flats (±1).
	rootOffset := 0
	if root.isDoubleSharp {
		rootOffset += 2
	}
	if root.isDoubleFlat {
		rootOffset -= 2
	}
	if root.isSharp {
		rootOffset += 1
	}
	if root.isFlat {
		rootOffset -= 1
	}

	// Normalize the root semitone to the 0-11 range (e.g., 12 becomes 0, -1 becomes 11).
	rootSemitone := (rootBase + rootOffset) % 12
	if rootSemitone < 0 {
		rootSemitone += 12
	}

	// Initialize the result slice and start with the root's natural note letter.
	res := make([]ScaleNote, 0, 7)
	currName := root.naturalNote.name

	// Build each of the seven scale degrees.
	for i := 0; i < 7; i++ {
		// Get the base semitone of the current natural note letter.
		base := baseSemitone(currName)

		// Calculate the target semitone for this scale degree.
		// Apply the mode's interval pattern starting from the root.
		target := (rootSemitone + modePattern[i]) % 12

		// Calculate how many semitones we need to shift from the base note.
		offset := target - base

		// Adjust offset to the range [-6, 6] to choose the most musically sensible accidental.
		// For example, B->C is 1 semitone, not 11; G->A is 2 semitones, not -10.
		if offset > 6 {
			offset -= 12
		}
		if offset < -6 {
			offset += 12
		}

		// Map the offset to accidentals: -2=double flat, -1=flat, 0=natural, +1=sharp, +2=double sharp.
		isFlat, isSharp, isDoubleFlat, isDoubleSharp := false, false, false, false
		switch offset {
		case -2:
			isDoubleFlat = true
		case -1:
			isFlat = true
		case 0:
			// natural (no accidentals)
		case 1:
			isSharp = true
		case 2:
			isDoubleSharp = true
		default:
			// Fallback for edge cases (should not occur in standard modes).
			if offset < 0 {
				isFlat = true
			} else {
				isSharp = true
			}
		}

		// Find the NaturalNote struct for the current letter and create the ScaleNote with accidentals.
		nn := findNaturalNoteByName(currName)
		res = append(res, NewScaleNote(nn, isFlat, isSharp, isDoubleFlat, isDoubleSharp))

		// Advance to the next natural note letter in sequence (C→D→E→F→G→A→B→C...).
		curr := findNaturalNoteByName(currName)
		currName = curr.next
	}

	return res
}
