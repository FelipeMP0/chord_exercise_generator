package internal

import "testing"

func TestBuildHarmonicField_Ionian_C(t *testing.T) {
	scale := BuildMode(noteStringToScaleNote("C"), Ionian)
	chords := BuildHarmonicField(scale)
	want := []string{"maj7", "m7", "m7", "maj7", "7", "m7", "m7b5"}
	if len(chords) != 7 {
		t.Fatalf("expected 7 chords, got %d", len(chords))
	}
	for i := range want {
		if chords[i].Quality != want[i] {
			t.Fatalf("degree %d: want quality %s, got %s", i+1, want[i], chords[i].Quality)
		}
	}
}

func TestBuildHarmonicField_Aeolian_A(t *testing.T) {
	scale := BuildMode(noteStringToScaleNote("A"), Aeolian)
	chords := BuildHarmonicField(scale)
	want := []string{"m7", "m7b5", "maj7", "m7", "m7", "maj7", "7"}
	if len(chords) != 7 {
		t.Fatalf("expected 7 chords, got %d", len(chords))
	}
	for i := range want {
		if chords[i].Quality != want[i] {
			t.Fatalf("degree %d: want quality %s, got %s", i+1, want[i], chords[i].Quality)
		}
	}
}
