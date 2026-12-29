package glicol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const twoChains = "\nkick: seq 60 >> bd 0.3\npad: saw 110 >> mul 0.1\n~lfo: sin 2"

// A comment that begins as one that says something, and does not read as
// one, is said: it would otherwise do nothing, and nobody would know.
func TestACommentThatNearlySaysSomethingIsAMistake(t *testing.T) {
	for line, why := range map[string]string{
		"// bpm 12o":                                   "write // bpm 120",
		"// bpm 5":                                     "from 20 to 999",
		"// bpm 2000":                                  "from 20 to 999",
		"// BPM 120":                                   "did you mean // bpm 120?",
		"// bmp 120":                                   "did you mean // bpm 120?",
		"// bpm lnk":                                   "did you mean // bpm link?",
		"// link bpm fast":                             "link bpm 128",
		"// link bpm 5":                                "from 20 to 999",
		"// glicol 0.13.5":                             "put a colon after glicol",
		"// glicol fixed":                              "// glicol: fixed",
		"// secton intro 4 bars: kick":                 "did you mean // section intro 4 bars: kick?",
		"// Section intro 4 bars: all":                 "did you mean // section intro 4 bars: all?",
		"// section Intro 4 bars: all":                 "its name in small letters",
		"// section intro 4: kick":                     "write // section verse 8 bars",
		"// section intro 4 bars kick":                 "write // section verse 8 bars",
		"// song repeet":                               "did you mean // song repeat?",
		"// sing repeat":                               "did you mean // song repeat?",
		"// move 2 levle pad 0.5":                      "write // move 16 level",
		"// move 2 level pad":                          "write // move 16 level",
		"// move 2 mute pad maybe":                     "write // move 16 level",
		"// move 2 level pad 0.5 ovr 2":                "write // move 16 level",
		"// mvoe 2 level pad 0.5":                      "did you mean // move 2 level pad 0.5?",
		"// set \"Surge XT\" Cutoff 0.4":               `write // set "Surge XT"`,
		"// record \\take four beats":                  "write // record \\riff 4 beats",
		"// fit \\loop 4":                              "// fit \\riff 4 beats",
		"// fti \\loop 4 beats":                        "did you mean // fit \\loop 4 beats?",
		"// midi cc sets ~lfo 0 1":                     "write // midi cc 20",
		"// midi knob 74 sets ~lfo 0 1":                "write // midi cc 20",
		"// mdii cc 74 sets ~lfo 0 1":                  "did you mean // midi cc 74 sets ~lfo 0 1?",
		"// pad sends some to hall":                    "write // pad sends 0.3 to BUS",
		"// pad send 0.3 to hall":                      "did you mean // pad sends 0.3 to hall?",
		"// pad ducks kick":                            "write // pad ducks under CHAIN",
		"// pad duck under kick":                       "did you mean // pad ducks under kick?",
		"// pad trough reverb room 0.8":                "did you mean // pad through reverb room 0.8?",
		"// pad Through reverb":                        "did you mean // pad through reverb?",
		"// kick play Surge XT":                        "did you mean // kick plays Surge XT?",
		"// buss space reverb room 0.9":                "did you mean // bus space reverb room 0.9?",
		"// Bus space reverb":                          "did you mean // bus space reverb?",
		"// bus space through Valhalla Room":           "",
		"// bpm 120":                                   "",
		"// bpm: 120":                                  "",
		"// bpm link":                                  "",
		"// link bpm 128":                              "",
		"// glicol: 0.13.5":                            "",
		"// section intro 4 bars: kick pad":            "",
		"// song repeat":                               "",
		"// move 2 level pad 0.5 over 1":               "",
		"// move 4 mute pad on":                        "",
		"// pad sends 0.3 to hall\n// bus hall reverb": "",
		"// pad ducks under kick 0.8":                  "",
		"// pad through reverb room 0.8":               "",
		"// record \\take 4 beats":                     "",
		"// fit \\loop 4 beats tones":                  "",
		"// midi cc 74 sets ~lfo 0 1":                  "",
	} {
		ms := Mistakes(line + twoChains)
		switch {
		case why == "" && len(ms) != 0:
			t.Errorf("%q: %+v, and nothing is wrong with it", line, ms)
		case why != "" && (len(ms) != 1 || ms[0].Line != 1 || !strings.Contains(ms[0].Text, why)):
			t.Errorf("%q: %+v, want one mistake on line 1 with %q", line, ms, why)
		}
	}
}

// A comment that is only words is left alone, whatever words it has.
func TestACommentOfWordsIsNoMistake(t *testing.T) {
	for _, line := range []string{
		"// the kick moves the air, the bass sets the mood",
		"// this section is quiet; a bus would be too much",
		"// section two",
		"// bpm changes halfway",
		"// bpm",
		"// set the level before the show",
		"// move this up later",
		"// fit for a small room. record it one day",
		"// record everything",
		"// midi comes in on channel 2",
		"// but it was loud",
		"// more 2 come",
		"// song for a friend",
		"// link to the original: glicol.org",
		"// glicol is fun",
		"// it goes through a filter, then it plays quietly",
		"// sends nothing anywhere",
		"// kick: seq 60 60 60 60 >> bd 0.3",
		"// pad is the soft one",
		"// kick and pad",
		"// Template: house. A kick on every beat",
		"// --- Kick + half-time snare (Glicol's built-in synth drums) ---",
		"// Tempo: Glicol's clock defaults to 120 BPM",
		"//",
		"//bass",
	} {
		if ms := Mistakes(line + twoChains); len(ms) != 0 {
			t.Errorf("%q: %+v", line, ms)
		}
	}
}

// Nothing the program carries has a comment that nearly says something.
func TestTheSetsCarriedHaveNoSuchComments(t *testing.T) {
	n := 0
	for _, glob := range []string{
		"starters/*.glicol", // susynth holds the rest of them: its library, and its examples
	} {
		files, _ := filepath.Glob(glob)
		for _, f := range files {
			code, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			n++
			for _, m := range Parse(string(code)).nearlySaid() {
				t.Errorf("%s:%d: %s", f, m.Line, m.Text)
			}
		}
	}
	if n < 5 {
		t.Fatalf("only %d sets found", n)
	}
}

// Every reader gives its part of the one Set, and the same code is read once.
func TestOneReadingOfASet(t *testing.T) {
	code := "// bpm 140\r\n// glicol: fixed\r\n// section a 2 bars: kick\r\n// bus hall reverb\r\n// kick sends 0.2 to hall\r\n// pad ducks under kick\r\n// pad through tremolo depth 0.5\r\n// move 1 level pad 0.5\r\n// midi note 36 toggles pad" +
		strings.ReplaceAll(twoChains, "\n", "\r\n") + "\r\nhat: seq 60 >> sp \\808ch"
	s := Parse(code)
	if Parse(code) != s {
		t.Error("the same code was read twice")
	}
	if s.Tempo != 140 || !s.Fixed || s.Version != DefaultVersion {
		t.Errorf("tempo %v fixed %v version %s", s.Tempo, s.Fixed, s.Version)
	}
	if len(s.Chains) != 4 || len(s.Heard) != 3 || !s.Hears("hat") || s.Hears("~lfo") || !s.has("~lfo") {
		t.Errorf("chains %+v heard %v", s.Chains, s.Heard)
	}
	if c, ok := s.ChainAt(11); !ok || c.Name != "pad" {
		t.Errorf("line 11 is in %+v", c)
	}
	if len(s.Song.Sections) != 1 || len(s.Buses) != 1 || len(s.Sends) != 1 || len(s.Ducks) != 1 || len(s.Plugs) != 1 || len(s.Moves) != 1 || len(s.MidiMaps) != 1 || len(s.Samples) != 1 {
		t.Errorf("%+v", s)
	}
	if len(s.Mistakes()) != 0 {
		t.Errorf("mistakes: %+v", s.Mistakes())
	}
	if got := s.Said(KindBus); len(got) != 1 || got[0].Line != 4 || got[0].Text != "bus hall reverb" {
		t.Errorf("bus comments: %+v", got)
	}
	// what a reader gives is the caller's own
	b := Buses(code)
	b[0].Name = "changed"
	if Parse(code).Buses[0].Name != "hall" {
		t.Error("a caller changed the Set")
	}
	for i := 0; i < 2*parsedKept; i++ {
		Parse(strings.Repeat("\n", i))
	}
	if Parse(code) == s {
		t.Error("every code ever read is kept")
	}
}

// A comment being typed, that so far ends in spaces, is read without a
// panic: "// bus hall" and two spaces once stopped the program.
func TestACommentThatEndsInSpacesIsRead(t *testing.T) {
	for _, line := range []string{"// bus hall  ", "// kick through   ", "// kick plays  ", "// midi cc 74   ", "// move 1 level   ", "// bus hall \t "} {
		s := Parse(line + twoChains)
		if len(s.Buses)+len(s.Plugs)+len(s.Moves)+len(s.MidiMaps) != 0 {
			t.Errorf("%q says something: %+v %+v %+v %+v", line, s.Buses, s.Plugs, s.Moves, s.MidiMaps)
		}
	}
}

// A set says how loud it is to be exported, and what it cannot ask for is
// a mistake.
func TestASetSaysHowLoudItIsExported(t *testing.T) {
	for line, want := range map[string]Mastering{
		"// master -14 lufs":           {LUFS: -14, Peak: -1, Line: 1},
		"// master -9.5":               {LUFS: -9.5, Peak: -1, Line: 1},
		"// master -16 lufs peak -2":   {LUFS: -16, Peak: -2, Line: 1},
		"// master -23lufs peak 0":     {LUFS: -23, Peak: 0, Line: 1},
		"// master -30\n// master -12": {LUFS: -12, Peak: -1, Line: 2},
	} {
		s := Parse(line + twoChains)
		if s.Master == nil || *s.Master != want || len(s.Mistakes()) != 0 {
			t.Errorf("%q: %+v, mistakes %+v", line, s.Master, s.Mistakes())
		}
		if m := MasterOf(line + twoChains); m == nil || *m != want {
			t.Errorf("%q: MasterOf gives %+v", line, m)
		}
	}
	for line, why := range map[string]string{
		"// master 14 lufs":         "a loudness is from -40 to -5 LUFS",
		"// master -3":              "a loudness is from -40 to -5 LUFS",
		"// master -14 lufs peak 3": "a peak is from -9 to 0",
		"// master -14 db":          "write // master -14 lufs",
		"// master -14 lufs peak":   "write // master -14 lufs",
		"// Master -14 lufs":        "did you mean // master -14 lufs?",
		"// mastr -14":              "did you mean // master -14?",
	} {
		s := Parse(line + twoChains)
		if s.Master != nil || len(s.Mistakes()) != 1 || !strings.Contains(s.Mistakes()[0].Text, why) {
			t.Errorf("%q: %+v, mistakes %+v, want %q", line, s.Master, s.Mistakes(), why)
		}
	}
	for _, line := range []string{"// master of puppets", "// master", "// the master is loud", "// masters of the art"} {
		if s := Parse(line + twoChains); s.Master != nil || len(s.Mistakes()) != 0 {
			t.Errorf("%q: %+v %+v", line, s.Master, s.Mistakes())
		}
	}
	if MasterOf("a: sin 440") != nil {
		t.Error("a set that says nothing has a loudness")
	}
}
