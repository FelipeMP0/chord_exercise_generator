package internal

import "fmt"

type ScaleNote struct {
	naturalNote   NaturalNote
	isFlat        bool
	isSharp       bool
	isDoubleFlat  bool
	isDoubleSharp bool
}

func NewScaleNote(naturalNote NaturalNote, isFlat, isSharp, isDoubleFlat, isDoubleSharp bool) ScaleNote {
	return ScaleNote{
		naturalNote:   naturalNote,
		isFlat:        isFlat,
		isSharp:       isSharp,
		isDoubleFlat:  isDoubleFlat,
		isDoubleSharp: isDoubleSharp,
	}
}

func (scaleNote ScaleNote) String() string {
	var accidentals string
	if scaleNote.isFlat {
		accidentals += "b"
	}
	if scaleNote.isSharp {
		accidentals += "#"
	}
	if scaleNote.isDoubleFlat {
		accidentals += "bb"
	}
	if scaleNote.isDoubleSharp {
		accidentals += "##"
	}
	return fmt.Sprintf("%s%s", scaleNote.naturalNote.String(), accidentals)
}
