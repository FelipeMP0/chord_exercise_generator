package internal

import (
	"encoding/xml"
	"fmt"
)

type ScorePartwise struct {
	XMLName  xml.Name `xml:"score-partwise"`
	Version  string   `xml:"version,attr,omitempty"`
	PartList PartList `xml:"part-list"`
	Part     Part     `xml:"part"`
}

type PartList struct {
	ScorePart ScorePart `xml:"score-part"`
}

type ScorePart struct {
	ID       string `xml:"id,attr"`
	PartName string `xml:"part-name"`
}

type Part struct {
	ID       string    `xml:"id,attr"`
	Measures []Measure `xml:"measure"`
}

type Measure struct {
	Number     int         `xml:"number,attr"`
	Attributes *Attributes `xml:"attributes,omitempty"`
	Notes      []Note      `xml:"note,omitempty"`
}

type Attributes struct {
	Divisions int  `xml:"divisions"`
	Key       Key  `xml:"key"`
	Time      Time `xml:"time"`
	Clef      Clef `xml:"clef,omitempty"`
}

type Key struct {
	Fifths int `xml:"fifths"`
}

type Time struct {
	Beats    int `xml:"beats"`
	BeatType int `xml:"beat-type"`
}

type Clef struct {
	Sign string `xml:"sign"`
	Line int    `xml:"line"`
}

type Note struct {
	Pitch    *Pitch `xml:"pitch,omitempty"`
	Duration int    `xml:"duration"`
	Voice    int    `xml:"voice"`
	Type     string `xml:"type"`
}

type Pitch struct {
	Step   string `xml:"step"`
	Alter  *int   `xml:"alter,omitempty"`
	Octave int    `xml:"octave"`
}

// WriteChordProgressionXML builds a minimal MusicXML representation for the
// provided chord progression (degrees are 1-based). Each chord's notes are
// written as individual quarter notes in their own measure. The returned
// string contains the MusicXML document.
func WriteChordProgressionXML(scale []ScaleNote, degrees []int) (string, error) {
	if len(scale) == 0 {
		return "", fmt.Errorf("empty scale")
	}
	if len(degrees) == 0 {
		return "", fmt.Errorf("no degrees provided")
	}

	chords := BuildHarmonicField(scale)
	if len(chords) == 0 {
		return "", fmt.Errorf("could not build harmonic field")
	}

	sp := ScorePartwise{Version: "4.0"}
	sp.PartList = PartList{ScorePart: ScorePart{ID: "P1", PartName: "Part"}}
	p := Part{ID: "P1"}

	// For each requested degree, emit a measure with the chord notes as quarter notes
	for i, deg := range degrees {
		if deg < 1 || deg > len(chords) {
			return "", fmt.Errorf("degree out of range: %d", deg)
		}
		chord := chords[deg-1]

		meas := Measure{Number: i + 1}
		// Put attributes only in the first measure (avoid an empty attributes-only measure)
		if i == 0 {
			meas.Attributes = &Attributes{
				Divisions: 1,
				Key:       Key{Fifths: 0},
				Time:      Time{Beats: 4, BeatType: 4},
				Clef:      Clef{Sign: "F", Line: 4},
			}
		}
		// Compute octaves so notes ascend: root is lowest, others are adjusted upward as needed.
		prevAbs := -100000
		rootOctave := 2
		for _, sn := range chord.Notes {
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

			note := Note{
				Pitch:    &Pitch{Step: step, Alter: alterPtr, Octave: oct},
				Duration: 1,
				Voice:    1,
				Type:     "quarter",
			}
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
	// include XML header
	return xml.Header + string(out) + "\n", nil
}
