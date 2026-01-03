package internal

import (
	"encoding/xml"
	"testing"
)

func TestWriteChordProgressionXML_CMajor(t *testing.T) {
	root := NewScaleNote(NATURAL_NOTE_C, false, false, false, false)
	scale := BuildMode(root, Ionian)

	xmlStr, err := WriteChordProgressionXML(scale, []int{2, 5, 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var sp ScorePartwise
	if err := xml.Unmarshal([]byte(xmlStr), &sp); err != nil {
		t.Fatalf("failed to unmarshal xml: %v", err)
	}

	// Expect one measure per chord (3 measures)
	expectedMeasures := 3
	if len(sp.Part.Measures) != expectedMeasures {
		t.Fatalf("expected %d measures, got %d", expectedMeasures, len(sp.Part.Measures))
	}

	// Check each chord measure has 4 notes and the first note is the chord root (D, G, C)
	expectedRoots := []string{"D", "G", "C"}
	for i, rootStep := range expectedRoots {
		meas := sp.Part.Measures[i]
		if len(meas.Notes) != 4 {
			t.Fatalf("expected 4 notes in measure %d, got %d", meas.Number, len(meas.Notes))
		}
		if meas.Notes[0].Pitch == nil {
			t.Fatalf("note pitch missing in measure %d", meas.Number)
		}
		if meas.Notes[0].Pitch.Step != rootStep {
			t.Fatalf("expected root %s in measure %d, got %s", rootStep, meas.Number, meas.Notes[0].Pitch.Step)
		}

		// verify absolute pitch ascends within the chord (accounting for alter and octave)
		lastAbs := -100000
		for j, n := range meas.Notes {
			if n.Pitch == nil {
				t.Fatalf("note pitch missing in measure %d index %d", meas.Number, j)
			}
			step := n.Pitch.Step
			var base int
			switch step {
			case "C":
				base = 0
			case "D":
				base = 2
			case "E":
				base = 4
			case "F":
				base = 5
			case "G":
				base = 7
			case "A":
				base = 9
			case "B":
				base = 11
			default:
				t.Fatalf("unknown step %s", step)
			}
			if n.Pitch.Alter != nil {
				base += *n.Pitch.Alter
			}
			abs := base + n.Pitch.Octave*12
			if abs <= lastAbs {
				t.Fatalf("expected ascending pitches in measure %d, but note %d abs %d <= previous %d", meas.Number, j, abs, lastAbs)
			}
			lastAbs = abs
		}
	}
}
