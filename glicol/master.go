package glicol

import (
	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// How loud a set is exported (// master -14 lufs) and what it is called
// (// title Night Drive) are read by kit/songmodel, the same for
// every language. This file is Glicol's side: it hands over the comments
// of those kinds, and keeps the names the rest of the program still asks
// this package for.

// Mastering is how loud a set asks to be.
type Mastering = songmodel.Mastering

// The loudest and quietest a set may ask to be, and the peaks it may ask
// for.
const (
	MinLUFS, MaxLUFS     = songmodel.MinLUFS, songmodel.MaxLUFS
	MinPeakDB, MaxPeakDB = songmodel.MinPeakDB, songmodel.MaxPeakDB
	DefaultPeakDB        = songmodel.DefaultPeakDB
)

const howMaster = "write // master -14 lufs (-40 to -5), with peak -1 after it if you like (-9 to 0)"

// commentLines are comments as songmodel and score take them.
func commentLines(said []Comment) []score.Line {
	out := make([]score.Line, len(said))
	for i, c := range said {
		out[i] = score.Line{No: c.Line, Text: c.Text}
	}
	return out
}

// TagsOf are the set's title, artist and album, "" for each it does not
// say. The first line of each is the one.
func TagsOf(code string) (title, artist, album string) {
	return songmodel.Tags(commentLines(Parse(code).Said(KindTag)))
}

// readMaster reads a master comment; why says what is wrong with one that
// asks for what cannot be.
func readMaster(c Comment) (m Mastering, why string) {
	return songmodel.ReadMaster(score.Line{No: c.Line, Text: c.Text}, CommentMark)
}

func (s *Set) masterMistakes() []Mistake {
	_, wrong := songmodel.Master(commentLines(s.Said(KindMaster)), CommentMark)
	var out []Mistake
	for _, m := range wrong {
		out = append(out, Mistake{m.Line, m.Text})
	}
	return out
}

// MasterOf is how loud code asks to be exported, if it says.
func MasterOf(code string) *Mastering {
	if m := Parse(code).Master; m != nil {
		c := *m
		return &c
	}
	return nil
}
