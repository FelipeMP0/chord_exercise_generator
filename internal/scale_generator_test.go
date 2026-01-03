package internal

import (
	"fmt"
	"testing"
)

// noteStringToScaleNote converts a string like "C#", "Db", "F##" to a ScaleNote for comparison
func noteStringToScaleNote(noteStr string) ScaleNote {
	var naturalName NaturalNoteName
	var isFlat, isSharp, isDoubleFlat, isDoubleSharp bool

	if len(noteStr) > 0 {
		switch noteStr[0] {
		case 'A':
			naturalName = A
		case 'B':
			naturalName = B
		case 'C':
			naturalName = C
		case 'D':
			naturalName = D
		case 'E':
			naturalName = E
		case 'F':
			naturalName = F
		case 'G':
			naturalName = G
		}
	}

	// Parse accidentals
	for i := 1; i < len(noteStr); i++ {
		switch noteStr[i] {
		case '#':
			if isSharp {
				isDoubleSharp = true
				isSharp = false
			} else {
				isSharp = true
			}
		case 'b':
			if isFlat {
				isDoubleFlat = true
				isFlat = false
			} else {
				isFlat = true
			}
		}
	}

	return NewScaleNote(findNaturalNoteByName(naturalName), isFlat, isSharp, isDoubleFlat, isDoubleSharp)
}

func TestBuildMode_AllKeys(t *testing.T) {
	cases := []struct {
		name     string
		root     ScaleNote
		expected []string
	}{
		{"C", noteStringToScaleNote("C"), []string{"C", "D", "E", "F", "G", "A", "B"}},
		{"C#", noteStringToScaleNote("C#"), []string{"C#", "D#", "E#", "F#", "G#", "A#", "B#"}},
		{"Db", noteStringToScaleNote("Db"), []string{"Db", "Eb", "F", "Gb", "Ab", "Bb", "C"}},
		{"D", noteStringToScaleNote("D"), []string{"D", "E", "F#", "G", "A", "B", "C#"}},
		{"D#", noteStringToScaleNote("D#"), []string{"D#", "E#", "F##", "G#", "A#", "B#", "C##"}},
		{"Eb", noteStringToScaleNote("Eb"), []string{"Eb", "F", "G", "Ab", "Bb", "C", "D"}},
		{"E", noteStringToScaleNote("E"), []string{"E", "F#", "G#", "A", "B", "C#", "D#"}},
		{"F", noteStringToScaleNote("F"), []string{"F", "G", "A", "Bb", "C", "D", "E"}},
		{"F#", noteStringToScaleNote("F#"), []string{"F#", "G#", "A#", "B", "C#", "D#", "E#"}},
		{"Gb", noteStringToScaleNote("Gb"), []string{"Gb", "Ab", "Bb", "Cb", "Db", "Eb", "F"}},
		{"G", noteStringToScaleNote("G"), []string{"G", "A", "B", "C", "D", "E", "F#"}},
		{"G#", noteStringToScaleNote("G#"), []string{"G#", "A#", "B#", "C#", "D#", "E#", "F##"}},
		{"Ab", noteStringToScaleNote("Ab"), []string{"Ab", "Bb", "C", "Db", "Eb", "F", "G"}},
		{"A", noteStringToScaleNote("A"), []string{"A", "B", "C#", "D", "E", "F#", "G#"}},
		{"A#", noteStringToScaleNote("A#"), []string{"A#", "B#", "C##", "D#", "E#", "F##", "G##"}},
		{"Bb", noteStringToScaleNote("Bb"), []string{"Bb", "C", "D", "Eb", "F", "G", "A"}},
		{"B", noteStringToScaleNote("B"), []string{"B", "C#", "D#", "E", "F#", "G#", "A#"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := BuildMode(c.root, Ionian)
			if len(got) != 7 {
				t.Fatalf("expected 7 notes, got %d", len(got))
			}

			for i := 0; i < 7; i++ {
				expectedNote := noteStringToScaleNote(c.expected[i])
				gotNote := got[i]

				// Compare natural note names
				if expectedNote.naturalNote.name != gotNote.naturalNote.name {
					t.Fatalf("%s degree %d: expected natural note %v, got %v", c.name, i+1, expectedNote.naturalNote.name, gotNote.naturalNote.name)
				}

				// Compare accidentals
				if expectedNote.isFlat != gotNote.isFlat {
					t.Fatalf("%s degree %d: expected isFlat=%v, got %v (note %s)", c.name, i+1, expectedNote.isFlat, gotNote.isFlat, c.expected[i])
				}
				if expectedNote.isSharp != gotNote.isSharp {
					t.Fatalf("%s degree %d: expected isSharp=%v, got %v (note %s)", c.name, i+1, expectedNote.isSharp, gotNote.isSharp, c.expected[i])
				}
				if expectedNote.isDoubleFlat != gotNote.isDoubleFlat {
					t.Fatalf("%s degree %d: expected isDoubleFlat=%v, got %v (note %s)", c.name, i+1, expectedNote.isDoubleFlat, gotNote.isDoubleFlat, c.expected[i])
				}
				if expectedNote.isDoubleSharp != gotNote.isDoubleSharp {
					t.Fatalf("%s degree %d: expected isDoubleSharp=%v, got %v (note %s)", c.name, i+1, expectedNote.isDoubleSharp, gotNote.isDoubleSharp, c.expected[i])
				}
			}
		})
	}
}

// semitoneOfScaleNote computes the absolute semitone (0-11) of a ScaleNote.
func semitoneOfScaleNote(sn ScaleNote) int {
	base := baseSemitone(sn.naturalNote.name)
	offset := 0
	if sn.isDoubleSharp {
		offset += 2
	}
	if sn.isDoubleFlat {
		offset -= 2
	}
	if sn.isSharp {
		offset += 1
	}
	if sn.isFlat {
		offset -= 1
	}
	s := (base + offset) % 12
	if s < 0 {
		s += 12
	}
	return s
}

// TestBuildMode_AllModes_AllKeys verifies that for every Greek mode and every
// root key the produced scale degrees' semitones match the mode interval pattern.
func TestBuildMode_AllModes_AllKeys(t *testing.T) {
	roots := []struct {
		name string
		note ScaleNote
	}{
		{"C", noteStringToScaleNote("C")},
		{"C#", noteStringToScaleNote("C#")},
		{"Db", noteStringToScaleNote("Db")},
		{"D", noteStringToScaleNote("D")},
		{"D#", noteStringToScaleNote("D#")},
		{"Eb", noteStringToScaleNote("Eb")},
		{"E", noteStringToScaleNote("E")},
		{"F", noteStringToScaleNote("F")},
		{"F#", noteStringToScaleNote("F#")},
		{"Gb", noteStringToScaleNote("Gb")},
		{"G", noteStringToScaleNote("G")},
		{"G#", noteStringToScaleNote("G#")},
		{"Ab", noteStringToScaleNote("Ab")},
		{"A", noteStringToScaleNote("A")},
		{"A#", noteStringToScaleNote("A#")},
		{"Bb", noteStringToScaleNote("Bb")},
		{"B", noteStringToScaleNote("B")},
	}

	modes := []Mode{Ionian, Dorian, Phrygian, Lydian, Mixolydian, Aeolian, Locrian}

	for _, m := range modes {
		for _, r := range roots {
			name := fmt.Sprintf("%v/%s", m, r.name)
			t.Run(name, func(t *testing.T) {
				got := BuildMode(r.note, m)
				if len(got) != 7 {
					t.Fatalf("expected 7 notes, got %d", len(got))
				}
				rootSem := semitoneOfScaleNote(r.note)
				pattern := modePatterns[m]
				for i := 0; i < 7; i++ {
					want := (rootSem + pattern[i]) % 12
					gotSem := semitoneOfScaleNote(got[i])
					if gotSem != want {
						t.Fatalf("mode %v root %s degree %d: want semitone %d, got %d", m, r.name, i+1, want, gotSem)
					}
				}
			})
		}
	}
}

// TestDumpExpected prints the spelled scales for all modes and roots.
// This is a helper used locally to generate the expected table; it's not
// executed by default CI because we won't reference it elsewhere.
func TestBuildMode_Exhaustive_Spelled(t *testing.T) {
	expected := map[Mode]map[string][]string{
		Ionian: {
			"C":  {"C", "D", "E", "F", "G", "A", "B"},
			"C#": {"C#", "D#", "E#", "F#", "G#", "A#", "B#"},
			"Db": {"Db", "Eb", "F", "Gb", "Ab", "Bb", "C"},
			"D":  {"D", "E", "F#", "G", "A", "B", "C#"},
			"D#": {"D#", "E#", "F##", "G#", "A#", "B#", "C##"},
			"Eb": {"Eb", "F", "G", "Ab", "Bb", "C", "D"},
			"E":  {"E", "F#", "G#", "A", "B", "C#", "D#"},
			"F":  {"F", "G", "A", "Bb", "C", "D", "E"},
			"F#": {"F#", "G#", "A#", "B", "C#", "D#", "E#"},
			"Gb": {"Gb", "Ab", "Bb", "Cb", "Db", "Eb", "F"},
			"G":  {"G", "A", "B", "C", "D", "E", "F#"},
			"G#": {"G#", "A#", "B#", "C#", "D#", "E#", "F##"},
			"Ab": {"Ab", "Bb", "C", "Db", "Eb", "F", "G"},
			"A":  {"A", "B", "C#", "D", "E", "F#", "G#"},
			"A#": {"A#", "B#", "C##", "D#", "E#", "F##", "G##"},
			"Bb": {"Bb", "C", "D", "Eb", "F", "G", "A"},
			"B":  {"B", "C#", "D#", "E", "F#", "G#", "A#"},
		},
		Dorian: {
			"C":  {"C", "D", "Eb", "F", "G", "A", "Bb"},
			"C#": {"C#", "D#", "E", "F#", "G#", "A#", "B"},
			"Db": {"Db", "Eb", "Fb", "Gb", "Ab", "Bb", "Cb"},
			"D":  {"D", "E", "F", "G", "A", "B", "C"},
			"D#": {"D#", "E#", "F#", "G#", "A#", "B#", "C#"},
			"Eb": {"Eb", "F", "Gb", "Ab", "Bb", "C", "Db"},
			"E":  {"E", "F#", "G", "A", "B", "C#", "D"},
			"F":  {"F", "G", "Ab", "Bb", "C", "D", "Eb"},
			"F#": {"F#", "G#", "A", "B", "C#", "D#", "E"},
			"Gb": {"Gb", "Ab", "Bbb", "Cb", "Db", "Eb", "Fb"},
			"G":  {"G", "A", "Bb", "C", "D", "E", "F"},
			"G#": {"G#", "A#", "B", "C#", "D#", "E#", "F#"},
			"Ab": {"Ab", "Bb", "Cb", "Db", "Eb", "F", "Gb"},
			"A":  {"A", "B", "C", "D", "E", "F#", "G"},
			"A#": {"A#", "B#", "C#", "D#", "E#", "F##", "G#"},
			"Bb": {"Bb", "C", "Db", "Eb", "F", "G", "Ab"},
			"B":  {"B", "C#", "D", "E", "F#", "G#", "A"},
		},
		Phrygian: {
			"C":  {"C", "Db", "Eb", "F", "G", "Ab", "Bb"},
			"C#": {"C#", "D", "E", "F#", "G#", "A", "B"},
			"Db": {"Db", "Ebb", "Fb", "Gb", "Ab", "Bbb", "Cb"},
			"D":  {"D", "Eb", "F", "G", "A", "Bb", "C"},
			"D#": {"D#", "E", "F#", "G#", "A#", "B", "C#"},
			"Eb": {"Eb", "Fb", "Gb", "Ab", "Bb", "Cb", "Db"},
			"E":  {"E", "F", "G", "A", "B", "C", "D"},
			"F":  {"F", "Gb", "Ab", "Bb", "C", "Db", "Eb"},
			"F#": {"F#", "G", "A", "B", "C#", "D", "E"},
			"Gb": {"Gb", "Abb", "Bbb", "Cb", "Db", "Ebb", "Fb"},
			"G":  {"G", "Ab", "Bb", "C", "D", "Eb", "F"},
			"G#": {"G#", "A", "B", "C#", "D#", "E", "F#"},
			"Ab": {"Ab", "Bbb", "Cb", "Db", "Eb", "Fb", "Gb"},
			"A":  {"A", "Bb", "C", "D", "E", "F", "G"},
			"A#": {"A#", "B", "C#", "D#", "E#", "F#", "G#"},
			"Bb": {"Bb", "Cb", "Db", "Eb", "F", "Gb", "Ab"},
			"B":  {"B", "C", "D", "E", "F#", "G", "A"},
		},
		Lydian: {
			"C":  {"C", "D", "E", "F#", "G", "A", "B"},
			"C#": {"C#", "D#", "E#", "F##", "G#", "A#", "B#"},
			"Db": {"Db", "Eb", "F", "G", "Ab", "Bb", "C"},
			"D":  {"D", "E", "F#", "G#", "A", "B", "C#"},
			"D#": {"D#", "E#", "F##", "G##", "A#", "B#", "C##"},
			"Eb": {"Eb", "F", "G", "A", "Bb", "C", "D"},
			"E":  {"E", "F#", "G#", "A#", "B", "C#", "D#"},
			"F":  {"F", "G", "A", "B", "C", "D", "E"},
			"F#": {"F#", "G#", "A#", "B#", "C#", "D#", "E#"},
			"Gb": {"Gb", "Ab", "Bb", "C", "Db", "Eb", "F"},
			"G":  {"G", "A", "B", "C#", "D", "E", "F#"},
			"G#": {"G#", "A#", "B#", "C##", "D#", "E#", "F##"},
			"Ab": {"Ab", "Bb", "C", "D", "Eb", "F", "G"},
			"A":  {"A", "B", "C#", "D#", "E", "F#", "G#"},
			"A#": {"A#", "B#", "C##", "D##", "E#", "F##", "G##"},
			"Bb": {"Bb", "C", "D", "E", "F", "G", "A"},
			"B":  {"B", "C#", "D#", "E#", "F#", "G#", "A#"},
		},
		Mixolydian: {
			"C":  {"C", "D", "E", "F", "G", "A", "Bb"},
			"C#": {"C#", "D#", "E#", "F#", "G#", "A#", "B"},
			"Db": {"Db", "Eb", "F", "Gb", "Ab", "Bb", "Cb"},
			"D":  {"D", "E", "F#", "G", "A", "B", "C"},
			"D#": {"D#", "E#", "F##", "G#", "A#", "B#", "C#"},
			"Eb": {"Eb", "F", "G", "Ab", "Bb", "C", "Db"},
			"E":  {"E", "F#", "G#", "A", "B", "C#", "D"},
			"F":  {"F", "G", "A", "Bb", "C", "D", "Eb"},
			"F#": {"F#", "G#", "A#", "B", "C#", "D#", "E"},
			"Gb": {"Gb", "Ab", "Bb", "Cb", "Db", "Eb", "Fb"},
			"G":  {"G", "A", "B", "C", "D", "E", "F"},
			"G#": {"G#", "A#", "B#", "C#", "D#", "E#", "F#"},
			"Ab": {"Ab", "Bb", "C", "Db", "Eb", "F", "Gb"},
			"A":  {"A", "B", "C#", "D", "E", "F#", "G"},
			"A#": {"A#", "B#", "C##", "D#", "E#", "F##", "G#"},
			"Bb": {"Bb", "C", "D", "Eb", "F", "G", "Ab"},
			"B":  {"B", "C#", "D#", "E", "F#", "G#", "A"},
		},
		Aeolian: {
			"C":  {"C", "D", "Eb", "F", "G", "Ab", "Bb"},
			"C#": {"C#", "D#", "E", "F#", "G#", "A", "B"},
			"Db": {"Db", "Eb", "Fb", "Gb", "Ab", "Bbb", "Cb"},
			"D":  {"D", "E", "F", "G", "A", "Bb", "C"},
			"D#": {"D#", "E#", "F#", "G#", "A#", "B", "C#"},
			"Eb": {"Eb", "F", "Gb", "Ab", "Bb", "Cb", "Db"},
			"E":  {"E", "F#", "G", "A", "B", "C", "D"},
			"F":  {"F", "G", "Ab", "Bb", "C", "Db", "Eb"},
			"F#": {"F#", "G#", "A", "B", "C#", "D", "E"},
			"Gb": {"Gb", "Ab", "Bbb", "Cb", "Db", "Ebb", "Fb"},
			"G":  {"G", "A", "Bb", "C", "D", "Eb", "F"},
			"G#": {"G#", "A#", "B", "C#", "D#", "E", "F#"},
			"Ab": {"Ab", "Bb", "Cb", "Db", "Eb", "Fb", "Gb"},
			"A":  {"A", "B", "C", "D", "E", "F", "G"},
			"A#": {"A#", "B#", "C#", "D#", "E#", "F#", "G#"},
			"Bb": {"Bb", "C", "Db", "Eb", "F", "Gb", "Ab"},
			"B":  {"B", "C#", "D", "E", "F#", "G", "A"},
		},
		Locrian: {
			"C":  {"C", "Db", "Eb", "F", "Gb", "Ab", "Bb"},
			"C#": {"C#", "D", "E", "F#", "G", "A", "B"},
			"Db": {"Db", "Ebb", "Fb", "Gb", "Abb", "Bbb", "Cb"},
			"D":  {"D", "Eb", "F", "G", "Ab", "Bb", "C"},
			"D#": {"D#", "E", "F#", "G#", "A", "B", "C#"},
			"Eb": {"Eb", "Fb", "Gb", "Ab", "Bbb", "Cb", "Db"},
			"E":  {"E", "F", "G", "A", "Bb", "C", "D"},
			"F":  {"F", "Gb", "Ab", "Bb", "Cb", "Db", "Eb"},
			"F#": {"F#", "G", "A", "B", "C", "D", "E"},
			"Gb": {"Gb", "Abb", "Bbb", "Cb", "Dbb", "Ebb", "Fb"},
			"G":  {"G", "Ab", "Bb", "C", "Db", "Eb", "F"},
			"G#": {"G#", "A", "B", "C#", "D", "E", "F#"},
			"Ab": {"Ab", "Bbb", "Cb", "Db", "Ebb", "Fb", "Gb"},
			"A":  {"A", "Bb", "C", "D", "Eb", "F", "G"},
			"A#": {"A#", "B", "C#", "D#", "E", "F#", "G#"},
			"Bb": {"Bb", "Cb", "Db", "Eb", "Fb", "Gb", "Ab"},
			"B":  {"B", "C", "D", "E", "F", "G", "A"},
		},
	}

	for m, roots := range expected {
		for r, exp := range roots {
			t.Run(fmt.Sprintf("%v/%s", m, r), func(t *testing.T) {
				got := BuildMode(noteStringToScaleNote(r), m)
				if len(got) != 7 {
					t.Fatalf("expected 7 notes, got %d", len(got))
				}
				for i := 0; i < 7; i++ {
					if got[i].String() != exp[i] {
						t.Fatalf("mode %v root %s degree %d: expected %s, got %s", m, r, i+1, exp[i], got[i].String())
					}
				}
			})
		}
	}
}
