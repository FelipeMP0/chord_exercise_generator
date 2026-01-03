package internal

//go:generate stringer -type=NaturalNoteName
type NaturalNoteName uint8

const (
	A NaturalNoteName = iota
	B
	C
	D
	E
	F
	G
)

type NaturalNote struct {
	name NaturalNoteName
	prev NaturalNoteName
	next NaturalNoteName
}

func NewNaturalNote(name, prev, next NaturalNoteName) NaturalNote {
	return NaturalNote{
		name: name,
		prev: prev,
		next: next,
	}
}

func (nn NaturalNote) String() string {
	return nn.name.String()
}

var (
	NATURAL_NOTE_C = NewNaturalNote(C, B, D)
	NATURAL_NOTE_D = NewNaturalNote(D, C, E)
	NATURAL_NOTE_E = NewNaturalNote(E, D, F)
	NATURAL_NOTE_F = NewNaturalNote(F, E, G)
	NATURAL_NOTE_G = NewNaturalNote(G, F, A)
	NATURAL_NOTE_A = NewNaturalNote(A, G, B)
	NATURAL_NOTE_B = NewNaturalNote(B, A, C)
)

var naturalNotesSequence = []NaturalNote{
	NewNaturalNote(C, B, D),
	NewNaturalNote(D, C, E),
	NewNaturalNote(E, D, F),
	NewNaturalNote(F, E, G),
	NewNaturalNote(G, F, A),
	NewNaturalNote(A, G, B),
	NewNaturalNote(B, A, C),
}

// baseSemitone returns the semitone number (C=0) for a natural note.
func baseSemitone(n NaturalNoteName) int {
	switch n {
	case C:
		return 0
	case D:
		return 2
	case E:
		return 4
	case F:
		return 5
	case G:
		return 7
	case A:
		return 9
	case B:
		return 11
	default:
		return 0
	}
}

func findNaturalNoteByName(name NaturalNoteName) NaturalNote {
	for _, nn := range naturalNotesSequence {
		if nn.name == name {
			return nn
		}
	}
	return NewNaturalNote(name, A, A)
}
