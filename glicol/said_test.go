package glicol

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/CurtisD4q/susynth/kit/score"
)

// rowful is how much of what is said fits the editor's row, in a terminal of
// 120 columns, after "! line 12: ".
const rowful = 105

// What is wrong with a set is said in one row, and says what to do. Each of
// these is a line that says one thing, over chains that are as they should be;
// want is a part of what is said. That line is not said again: the row begins
// with its number.
func TestWhatIsSaidFitsTheRow(t *testing.T) {
	const chains = "\nlead: seq 60 62 >> sawsynth 0.01 0.2 >> lpf 800.0 1.0\nbass: seq 36 >> sawsynth 0.1 0.1\n~arp: seq 60 >> squsynth 0.1 0.1\nmixed: mix ~arp ~two\n~two: seq 60 >> squsynth 0.1 0.1\nfast: speed 1.5 >> seq 60 _ >> sawsynth 0.1 0.1\n"
	for line, want := range map[string]string{
		"// bpm 12":                           "write // bpm 120",
		"// link bpm 5000":                    "20 to 999",
		"// bpm lnk":                          "did you mean // bpm link?",
		"// song repaet":                      "did you mean // song repeat?",
		"// section Verse 8 bars: lead":       "write // section verse 8 bars",
		"// move 4 levle lead 0.5":            "write // move 16 level",
		`// set "Surge XT" Cutoff 0.4`:        `write // set "Surge XT" "Cutoff" 0.5`,
		`// record \riff 0 beats`:             "beats",
		"// swing 5x":                         "write // swing 58",
		"// swing 99":                         "swing",
		"// humanise 8x":                      "write // humanise 8",
		"// lead vel 5x":                      "write // lead vel 127",
		"// lead len 5x":                      "write // lead len 0.5",
		"// lead gain loud":                   "write // lead gain +6 dB",
		"// master -14x":                      "write // master -14 lufs",
		"// glicol fixed":                     "put a colon after glicol",
		"// lead sends a lot":                 "write // lead sends 0.3 to BUS",
		"// lead ducks a lot":                 "write // lead ducks under CHAIN 0.7",
		"// lead laed2 sends 0.3 to space":    "no chain called laed2",
		"// glicol: 0.14.1":                   "take the line out",
		"// glicol: quick":                    "write // glicol: fixed",
		"// glicol: fixed\n// glicol: 0.13.5": "take one of the two out",
		"// ~arp vel 100 50":                  "say it of the chain that uses it",
		"// mixed vel 100 50":                 "a chain with one seq",
		"// fast swing 60":                    "plays straight",
		"// bus lead reverb":                  "give the bus another",
		"// bus space hpf":                    "put >>",
		"// bus space rverb":                  "no effect called rverb",
		"// bus space through Hall\n// lead ducks under lead 0.5": "name another chain",
		"// lead sends 0.3 to space":                              "// bus space reverb makes one",
		"// lead ducks under kick 0.5":                            "no chain is called that",
		"// lead level +90 dB":                                    "",
		`// midi cc 20 plugin "Kars" "Decay"`:                     "the set has no plug-in called",
		"// midi cc 20 next section":                              "write // section verse 8 bars",
		"// midi notes play kick":                                 "no chain called kick",
		"// lead plays Kars\n// bass plays Kars":                  "name it Kars#2",
		`// lead plays Kars` + "\n" + `// set "Karz" "Decay" 0.5`: `did you mean "Kars"?`,
		"// lead plays Surge XT":                                  "use its fader",
		"// move 4 level lead 3":                                  "gain +6 dB for more",
		"// drummer rock":                                         "name a chain kick, snare",
		"// lead slide 0.1 in nowhere":                            "no section called nowhere",
		"// lead in all: hook":                                    "no pattern called hook",
		"// pattern hook vel 100":                                 "write // pattern hook: 60",
		"// kick lead follows roots\n// chords C":                 "no chain called kick",
		"// lead plays voice\n// lead sings ah xx":                "write ah eh ee",
		"// mixed follows roots\n// chords C":                     "it should start seq",
		"// lead follows roots":                                   "",
	} {
		set := line + chains
		s := Parse(set)
		said := append(append(s.mistakes(), s.hints()...), s.midiAimless()...)
		found := false
		for _, m := range said {
			if m.Line > strings.Count(line, "\n")+1 {
				continue
			}
			found = found || want != "" && strings.Contains(m.Text, want)
			if n := utf8.RuneCountInString(m.Text); n > rowful && !notOurs(m.Text) {
				t.Errorf("%q: %d characters: %s", line, n, m.Text)
			}
			if first, _, _ := strings.Cut(line, "\n"); strings.HasPrefix(m.Text, first) && !strings.Contains(line, "99") {
				t.Errorf("%q is said again: %s", line, m.Text)
			}
		}
		if want != "" && !found {
			t.Errorf("%q: %q is not said, but %v", line, want, said)
		}
	}
	for _, text := range []string{tooManyLines, tooManyNotes, tooManyDrums} {
		if n := utf8.RuneCountInString(text); n > rowful {
			t.Errorf("%d characters: %s", n, text)
		}
	}
}

// notOurs is what susynth's kit says, for every language alike.
func notOurs(text string) bool {
	return strings.HasPrefix(text, "midi: after the note or cc") || strings.Contains(text, score.HowChords)
}
