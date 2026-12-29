package glicol

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/plan"
	"github.com/CurtisD4q/susynth/kit/score"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// Lang is Glicol as the program asks a language to be (kit/lang): its
// Reader, which also writes a chain's notes. It answers from the same
// reading the rest of this package gives (Parse), so the two agree.
//
// The half that plays (lang.Engine) is not here: Glicol's engine is run by
// internal/glicolvm and kept in step by internal/live, and comes behind the
// interface when internal/live is split.
var Lang lang.PartWriter = asLang{}

type asLang struct{}

func (asLang) Describe() lang.Description { return described() }

// described is Glicol's description, made once: it is asked for at every
// line the editor draws.
var described = sync.OnceValue(func() lang.Description {
	d := lang.Description{
		Name: "glicol", Title: "Glicol", NotesWord: "seq", Groups: groups, Kind: lang.Sound, Version: DefaultVersion, Versions: slices.Clone(Versions),
		Extensions: []string{".glicol"}, CommentMark: inGlicol.Mark, PartWord: inGlicol.Part, MinTempo: minBPM, MaxTempo: maxBPM,
	}
	for n := range Nodes {
		d.Words = append(d.Words, lang.Word{Text: n, Group: "node"})
	}
	slices.SortFunc(d.Words, func(a, b lang.Word) int { return strings.Compare(a.Text, b.Text) })
	return d
})

// Read gives what Glicol itself has in a set: its chains, its comments,
// the samples it names. The tempo is 0, for Glicol's code has no word for
// one: a set says it in a comment, which the program reads. Its mistakes
// are those of the lines that choose the engine; what the engine says of
// the code comes when it is run (lang.Player's Update).
func (asLang) Read(code string) lang.Reading {
	s := Parse(code)
	var r lang.Reading
	for _, c := range s.Chains {
		r.Parts = append(r.Parts, lang.Part{Name: c.Name, First: c.First, Last: c.Last, Heard: slices.Contains(s.Heard, c.Name)})
	}
	for _, c := range score.Comments(s.Lines, CommentMark) {
		r.Comments = append(r.Comments, lang.Comment{Line: c.No, Text: c.Text})
	}
	for _, u := range s.Samples {
		r.Samples = append(r.Samples, u.Name)
	}
	r.Input = s.Input
	for _, m := range s.engineMistakes() {
		r.Mistakes = append(r.Mistakes, lang.Mistake{Line: m.Line, Text: m.Text})
	}
	return r
}

// PartNotes is the notes a chain is written with: one seq into a synth, a
// drum or sp (Set.part says what else is refused).
func (asLang) PartNotes(code, part string) (score.Part, error) {
	w, err := Parse(code).part(part)
	return w.part, err
}

// WritePart has a chain play notes: its seq, and the speed before it, are
// written anew (writeSeq), and its synth and all after it stay. Only a
// chain on one line with no comment after it is written: one over several
// lines is its writer's to lay out.
func (asLang) WritePart(code, part string, notes score.Part) ([]lang.Edit, error) {
	s := Parse(code)
	w, err := s.part(part)
	if err != nil {
		return nil, err
	}
	c, _ := s.Chain(part)
	if c.First != c.Last {
		return nil, fmt.Errorf("%s is written over %d lines: only a chain on one line is rewritten", part, c.Last-c.First+1)
	}
	line := s.Lines[c.First-1]
	if stripComment(line) != line {
		return nil, fmt.Errorf("%s has a comment after it on its line, which rewriting it would lose", part)
	}
	nodes := []string{writeSeq(notes, s.Bar())}
	if w.synth != "" {
		nodes = append(nodes, w.synth)
	}
	nodes = append(nodes, w.after...)
	return []lang.Edit{{First: c.First, Last: c.First, Lines: []string{part + ": " + strings.Join(nodes, " >> ")}}}, nil
}

// SongSet is the set code makes, as the song model has it: Glicol's own,
// with its engine line and what it says of a chain that is missing.
func (asLang) SongSet(code string) *songmodel.Set { return &Parse(code).Set }

// Mistakes, Hints and Aimless are the Glicol set's own (lang.Checker).
func (asLang) Mistakes(code string) []lang.Mistake { return asMistakes(Parse(code).Mistakes()) }
func (asLang) Hints(code string) []lang.Mistake    { return asMistakes(Parse(code).hints()) }
func (asLang) Aimless(code string) []lang.Mistake  { return asMistakes(Parse(code).midiAimless()) }

func asMistakes(ms []Mistake) []lang.Mistake {
	var out []lang.Mistake
	for _, m := range ms {
		out = append(out, lang.Mistake{Line: m.Line, Text: m.Text})
	}
	return out
}

// edits gives a change Glicol made as line edits of the text it was made
// of, which is how a change leaves a language.
func edits(r *Rewrite, err error) ([]lang.Edit, error) {
	if err != nil {
		return nil, err
	}
	return r.Edits(), nil
}

// songmodel.Stepper: a chain's seq as a grid of steps.
func (asLang) Grid(code, part string) songmodel.Grid              { return Parse(code).Grid(part) }
func (asLang) GridDoubled(g songmodel.Grid) []string              { return GridDoubled(g) }
func (asLang) GridHalved(g songmodel.Grid) ([]string, bool)       { return GridHalved(g) }
func (asLang) GridNotesBefore(g songmodel.Grid, i int) (int, int) { return GridNotesBefore(g, i) }

// songmodel.NoteWriter: the notes of a seq.
func (asLang) TypeNotes(code string, line, col int, notes []int) ([]lang.Edit, bool) {
	r := Parse(code).Rewrite()
	if !r.TypeNotes(line, col, notes) {
		return nil, false
	}
	return r.Edits(), true
}

func (asLang) SlideNotes(code string, line, from, to int) ([]lang.Edit, string, bool) {
	r := Parse(code).Rewrite()
	said, ok := r.SlideNotes(line, from, to)
	if !ok {
		return nil, said, false
	}
	return r.Edits(), said, true
}

func (asLang) Transpose(code string, first, last, semitones int) ([]lang.Edit, int, error) {
	r, n, err := Parse(code).Transpose(first, last, semitones)
	if err != nil {
		return nil, 0, err
	}
	return r.Edits(), n, nil
}

func (asLang) NoteAt(code string, line, col int) ([]string, int, string, bool) {
	chains, i, note, ok := Parse(code).NoteAt(line, col)
	return chains, i, note.Span.Text, ok
}

func (asLang) NoteCount(code, part string) int                  { return Parse(code).NoteCount(part) }
func (asLang) FreeName(code, base string) string                { return Parse(code).FreeName(base) }
func (asLang) ScaleCode(name, label string, notes []int) string { return ScaleCode(name, label, notes) }
func (asLang) ChordsCode(name, label string, c [][]int) string  { return ChordsCode(name, label, c) }

// songmodel.TakeKeeper: what is played by hand, written as a seq.
func (asLang) TakeLimits() (steps, maxBars, voices int) { return TakeSteps, MaxTakeBars, TakeVoices }
func (asLang) TakeBars(beats, bar float64) int          { return TakeBars(beats, bar) }
func (asLang) TakeNotes(code string) int                { return TakeNotes(code) }

func (asLang) TakeCode(notes []songmodel.HandNote, bars int, bar float64) (string, []int, int) {
	return TakeSeq(notes, bars, bar)
}

func (asLang) KeptTakes(code, part string) ([]songmodel.KeptTake, int) {
	return Parse(code).PlayedTakes(part)
}

func (asLang) AddTake(code, part, take string, vel []int, lenSteps float64) ([]lang.Edit, int, error) {
	r, n, err := Parse(code).AddTake(part, take, vel, lenSteps)
	if err != nil {
		return nil, 0, err
	}
	return r.Edits(), n, nil
}

func (asLang) UseTake(code, part string, n int) ([]lang.Edit, error) {
	return edits(Parse(code).UseTake(part, n))
}

// songmodel.PartMover: a chain taken out whole, or put in.
func (asLang) Lift(code, part string) (string, bool) { return Lift(code, part) }
func (asLang) FitIn(preset, into string) string      { return FitIn(preset, into) }
func (asLang) Uses(code, part string) []string       { return Parse(code).Uses(part) }
func (asLang) Alone(now, before, part string) (string, []string, bool) {
	return Alone(now, before, part)
}

// PlugExample is a chain called name that plays plug-in plug, or goes
// through it.
func (asLang) PlugExample(name string, effect bool, plug, preset string) string {
	line := PlugLine(name, plug, effect, preset)
	if effect {
		return line + "\n" + name + ": seq 60 _ _ 60 _ _ 60 _ >> sn 0.1 >> mul 0.5"
	}
	return line + "\n" + name + ": seq 52 _ 55 _ 59 _ 55 _ >> sawsynth 0.01 0.4 >> mul 0.2"
}

// songmodel.SiteWriter: glicol.org.
func (asLang) Site() string { return "glicol.org" }
func (asLang) ForSite(code string) (string, []lang.Mistake) {
	text, notes := Web(code)
	return text, asMistakes(notes)
}

// songmodel.FXNamer.
func (asLang) FXNames() []string { return FXNames() }

// lang.EffectTaker.
func (asLang) TakesEffects(names []string) []lang.Taken { return TakesEffects(names) }

// lang.SetWriter: a plan, or a song of notes, written as a set.
func partsOf(parts map[string]*plan.Part) []lang.PartOf {
	out := make([]lang.PartOf, 0, len(parts))
	for name, p := range parts {
		out = append(out, lang.PartOf{Part: name, Of: p.Name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Part < out[j].Part })
	return out
}

func (asLang) FromPlan(text string) (string, []lang.PartOf, error) {
	p, problems := plan.Read(text)
	if plan.Failed(problems) {
		return "", nil, errors.New("the plan cannot be made as it is")
	}
	code, parts, err := FromPlan(p)
	return code, partsOf(parts), err
}

func (asLang) AddPart(code, text, name string, over bool) (string, []lang.PartOf, error) {
	p, problems := plan.Read(text)
	if plan.Failed(plan.ProblemsOf(problems, name)) {
		return "", nil, errors.New("the plan cannot be made as it is")
	}
	out, parts, err := AddPart(code, p, name, over)
	return out, partsOf(parts), err
}

// DocInstruments are the sampled instruments FromDoc would have play a
// part of d, if they are there.
func (asLang) DocInstruments(d score.Doc) []string {
	var out []string
	for _, p := range d.Parts {
		if p.Drum > 0 {
			continue
		}
		if _, sfz := soundOf(p.Program); sfz != "" && !slices.Contains(out, sfz) {
			out = append(out, sfz)
		}
	}
	return out
}

func (asLang) FromDoc(d score.Doc, title string, has []string) string {
	return FromDoc(d, title, func(sfz string) bool { return slices.Contains(has, sfz) })
}

func (asLang) ChordsFor(name, label, plays, hits string, chords [][]int) string {
	return ChordsFor(name, label, plays, hits, chords)
}

// songmodel.Varier: the every lines.
func (asLang) Varies(code string) bool { return len(Everys(code)) > 0 }
func (asLang) Vary(code string) (string, []lang.Mistake) {
	varied, bad := Vary(code)
	return varied, asMistakes(bad)
}

// songmodel.Soloist: a section alone.
func (asLang) Apart(code string) bool         { return Parse(code).Apart() }
func (asLang) Only(code string, i int) string { return Parse(code).Only(i) }
func (asLang) OnlyOf(code string, i int, mine []string) (string, bool) {
	only := map[string]bool{}
	for _, name := range mine {
		only[name] = true
	}
	return Parse(code).OnlyOf(i, only)
}

// Glicol answers every ability the song model asks a language for.
var (
	_ songmodel.Stepper    = asLang{}
	_ songmodel.NoteWriter = asLang{}
	_ songmodel.TakeKeeper = asLang{}
	_ songmodel.PartMover  = asLang{}
	_ songmodel.SiteWriter = asLang{}
	_ songmodel.FXNamer    = asLang{}
	_ lang.SetWriter       = asLang{}
	_ songmodel.Varier     = asLang{}
	_ songmodel.Soloist    = asLang{}
	_ lang.Starter         = asLang{}
	_ lang.DrumNamer       = asLang{}
	_ songmodel.Catalog    = asLang{}
	_ lang.Exampler        = asLang{}
	_ lang.Helper          = asLang{}
	_ songmodel.Shelf      = asLang{}
	_ songmodel.Maker      = asLang{}
	_ lang.Checker         = asLang{}
)

// groups are the groups Glicol's nodes are listed in, in order, each with
// a line about it.
var groups = []lang.Group{
	{Name: "Oscillators", About: "the sound itself: a wave at a pitch in Hz"},
	{Name: "Sequences", About: "notes in time: a seq plays one bar of steps"},
	{Name: "Synths", About: "after a seq: a note for each step"},
	{Name: "Drums", About: "after a seq: a drum for each step"},
	{Name: "Effects", About: "after a sound: filters, reverb, delays, envelopes (reverb, expr and psynth play here, though Glicol 0.13.4 itself fails on them)"},
	{Name: "Mixing", About: "levels, stereo, and chains that move other chains"},
}
