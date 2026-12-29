package glicol

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/lang/langtest"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// Glicol passes what every language is held to, on the sets the program
// carries: the examples and the templates.
func TestGlicolIsALanguage(t *testing.T) {
	var sets []string
	for _, glob := range []string{"starters/*.glicol"} {
		files, _ := filepath.Glob(glob)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			sets = append(sets, string(b))
		}
	}
	if len(sets) < 5 {
		t.Fatalf("only %d sets found to read", len(sets))
	}
	langtest.Check(t, Lang, sets...)
}

// What Lang reads is what the rest of the package reads, said in the
// interface's words; and a chain written back plays the notes it was given.
func TestGlicolAsALanguage(t *testing.T) {
	code := "// bpm 100\n// glicol: 9.9.9\nlead: speed 2.0 >> seq 60 _ 63 67 >> sawsynth 0.01 0.2 >> lpf 800 1 >> mul 0.2\n\n// a word\n~mod: sin 2\nkick: seq 60 _ >> sp \\808bd\n  >> mul 0.5\n"
	r := Lang.Read(code)
	want := lang.Reading{
		Parts:    []lang.Part{{Name: "lead", First: 3, Last: 3, Heard: true}, {Name: "~mod", First: 6, Last: 6}, {Name: "kick", First: 7, Last: 8, Heard: true}},
		Comments: []lang.Comment{{Line: 1, Text: "bpm 100"}, {Line: 2, Text: "glicol: 9.9.9"}, {Line: 5, Text: "a word"}},
		Samples:  []string{"808bd"},
	}
	if len(r.Mistakes) != 1 || r.Mistakes[0].Line != 2 {
		t.Fatalf("mistakes %+v", r.Mistakes)
	}
	r.Mistakes = nil
	if !equalReading(r, want) {
		t.Fatalf("read\n%+v\nwant\n%+v", r, want)
	}
	notes, err := Lang.PartNotes(code, "lead")
	if err != nil || notes.Beats != 2 || len(notes.Notes) != 3 || notes.Notes[2].Pitch != 67 {
		t.Fatalf("lead's notes %+v, %v", notes, err)
	}
	notes.Notes[0].Pitch = 48
	edits, err := Lang.WritePart(code, "lead", notes)
	if err != nil {
		t.Fatal(err)
	}
	now, err := lang.Apply(code, edits)
	if err != nil {
		t.Fatal(err)
	}
	if got := Parse(now).Lines[2]; got != "lead: speed 2.0 >> seq 48 _ 63 67 >> sawsynth 0.01 0.2 >> lpf 800 1 >> mul 0.2" {
		t.Fatalf("lead is written %q", got)
	}
	if _, err := Lang.WritePart(code, "kick", notes); err == nil {
		t.Fatalf("a chain over two lines was rewritten")
	}
	if _, err := Lang.PartNotes(code, "~mod"); err == nil {
		t.Fatalf("a chain that is no seq has notes")
	}
}

func equalReading(a, b lang.Reading) bool {
	if len(a.Parts) != len(b.Parts) || len(a.Comments) != len(b.Comments) || len(a.Samples) != len(b.Samples) || a.Tempo != b.Tempo || a.Input != b.Input {
		return false
	}
	for i := range a.Parts {
		if a.Parts[i] != b.Parts[i] {
			return false
		}
	}
	for i := range a.Comments {
		if a.Comments[i] != b.Comments[i] {
			return false
		}
	}
	for i := range a.Samples {
		if a.Samples[i] != b.Samples[i] {
			return false
		}
	}
	return true
}

// Glicol checks a set beyond reading it, and says so through the
// interface: the same mistakes, hints and aimless lines its own calls give.
func TestGlicolIsAChecker(t *testing.T) {
	c, ok := Lang.(lang.Checker)
	if !ok {
		t.Fatal("glicol.Lang is not a lang.Checker")
	}
	code := "// ghost sends 0.3 to hall\n// midi note 36 next section\n// lead plays Kars\n// pad plays Kars\nlead: seq 60 >> sawsynth 0.01 0.1\npad: seq 62 >> sawsynth 0.01 0.1\n"
	through := map[string][]lang.Mistake{"mistakes": c.Mistakes(code), "hints": c.Hints(code), "aimless": c.Aimless(code)}
	for name, want := range map[string][]Mistake{"mistakes": Mistakes(code), "hints": Hints(code), "aimless": MidiAimless(code)} {
		got := through[name]
		if len(got) != len(want) {
			t.Fatalf("%s: %d through the interface, %d from Glicol", name, len(got), len(want))
		}
		for i := range want {
			if got[i].Line != want[i].Line || got[i].Text != want[i].Text {
				t.Errorf("%s %d: %+v, want %+v", name, i, got[i], want[i])
			}
		}
	}
	if len(c.Mistakes(code)) == 0 || len(c.Aimless(code)) == 0 {
		t.Errorf("the set's mistakes (%d) and aimless lines (%d) should not be none", len(c.Mistakes(code)), len(c.Aimless(code)))
	}
}

// What Glicol changes in a set it gives through the interface as line
// edits of the text it was given: made of that text, they are the change
// its own calls make.
func TestGlicolsChangesAsEdits(t *testing.T) {
	var l any = Lang
	notes, keeper := l.(songmodel.NoteWriter), l.(songmodel.TakeKeeper)
	code := "// bpm 100\n\nlead: seq 60 _ 62 _ >> sawsynth 0.01 0.2 >> mul 0.2\nbass: seq 36 36 >> sawsynth 0.01 0.2\n\n"
	made := func(what string, edits []lang.Edit, want string) {
		t.Helper()
		if got, err := lang.Apply(code, edits); err != nil || got != want || got == code {
			t.Errorf("%s: its edits %+v give\n%q (%v), and Glicol's own change\n%q", what, edits, got, err, want)
		}
	}
	edits, n, err := notes.Transpose(code, 1, 9, 3)
	own, _, _ := Parse(code).Transpose(1, 9, 3)
	if err != nil || n != 4 {
		t.Fatalf("transposed %d: %v", n, err)
	}
	made("transpose", edits, own.Text())

	edits, ok := notes.TypeNotes(code, 3, 12, []int{48, 52})
	typed := Parse(code).Rewrite()
	if !ok || !typed.TypeNotes(3, 12, []int{48, 52}) {
		t.Fatal("notes are not typed into a seq")
	}
	made("typed notes", edits, typed.Text())
	if edits, ok := notes.TypeNotes(code, 1, 2, []int{48}); ok || edits != nil {
		t.Errorf("notes typed into a comment: %+v", edits)
	}

	edits, said, ok := notes.SlideNotes(code, 3, 10, 16)
	slid := Parse(code).Rewrite()
	if _, did := slid.SlideNotes(3, 10, 16); !ok || !did || said == "" {
		t.Fatalf("no slide: %q", said)
	}
	made("a slide", edits, slid.Text())

	edits, take, err := keeper.AddTake(code, "lead", "seq 64 _ 67 _", []int{90, 70}, 2)
	added, _, _ := Parse(code).AddTake("lead", "seq 64 _ 67 _", []int{90, 70}, 2)
	if err != nil || take != 1 {
		t.Fatalf("take %d: %v", take, err)
	}
	made("a take", edits, added.Text())
	with := added.Text()
	takes, now := keeper.KeptTakes(with, "lead")
	if len(takes) != 2 || now != 1 {
		t.Fatalf("takes kept: %+v, now %d", takes, now)
	}
	edits, err = keeper.UseTake(with, "lead", 0)
	used, _ := Parse(with).UseTake("lead", 0)
	if got, applyErr := lang.Apply(with, edits); err != nil || applyErr != nil || got != used.Text() || got == with {
		t.Errorf("the first take again: %q (%v, %v), and Glicol's own %q", got, err, applyErr, used.Text())
	}
	if _, err := keeper.UseTake(with, "lead", 9); err == nil {
		t.Error("a take that is not kept is used")
	}
}

// Glicol comes with five starter sets, each a whole song that says what
// it is and names its tempo, under a file name of its own.
func TestGlicolsStarterSets(t *testing.T) {
	version, sets := asLang{}.Starters()
	if version != 1 || len(sets) != 5 {
		t.Fatalf("version %d, %d sets", version, len(sets))
	}
	for _, s := range sets {
		if !strings.HasPrefix(s.Name, "template-") || !strings.HasSuffix(s.Name, ".glicol") {
			t.Errorf("name %s", s.Name)
		}
		if !strings.HasPrefix(s.Example, "// Template: ") || !strings.Contains(s.Example, "// bpm ") || !strings.HasPrefix(s.Desc, "Template: ") {
			t.Errorf("%s: %q", s.Name, s.Desc)
		}
	}
}

// Which effects a set can name is answered by name, whether or not the module that
// brings them is here, and with what to write instead.
func TestWhichEffectsASetCanName(t *testing.T) {
	want := []lang.Taken{{Name: "reverb", Taken: true}, {Name: "ixi_techno", Instead: "wobble does the same here"},
		{Name: "nbpf", Instead: "bpf with res does the same here"}, {Name: "lpf", Instead: "lpf is Glicol's own node: put >> lpf 1000.0 1.0 on the chain"}}
	if got := (asLang{}).TakesEffects([]string{"reverb", "ixi_techno", "nbpf", "lpf"}); !slices.Equal(got, want) {
		t.Errorf("%+v", got)
	}
	for _, n := range FXNames() { // the two answers are one
		if got := TakesEffects([]string{n}); !got[0].Taken {
			t.Errorf("%s is among the names, and not taken", n)
		}
	}
	for n := range notEffects {
		if n != "record" && n != "sound_out" && n != "sound_out_stereo" && n != "scope_out" && TakesEffects([]string{n})[0].Instead == "" {
			t.Errorf("%s is not taken, and nothing is said of what to write", n)
		}
	}
}
