package glicol

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestMixingComments(t *testing.T) {
	code := "// bpm 120\n" +
		"// bus space reverb room 0.8 mix 1\n" +
		"// bus hall through Dragonfly Hall Reverb\n" +
		"// bus duckbus compressor sidechain kick threshold 0.05\n" +
		"// keys sends 0.3 to space\n" +
		"// keys sends .5 to hall\n" +
		"// keys through echo phase 0.25 mix 0.3\n" +
		"// pad ducks under kick 0.6\n" +
		"// pad ducks under kick release 0.5\n" +
		"// pad through compressor sidechain kick threshold 0.05\n" +
		"// pad through Sidechain Compressor Stereo sidechain kick\n" +
		"kick: seq 60 >> bd 0.1\nkeys: saw 220 >> mul 0.1\npad: saw 110 >> mul 0.1"
	if b := Buses(code); !reflect.DeepEqual(b, []Bus{
		{Name: "space", FX: "reverb", Opts: map[string]float64{"room": 0.8, "mix": 1}, Line: 2},
		{Name: "hall", Plugin: "Dragonfly Hall Reverb", Line: 3},
		{Name: "duckbus", FX: "compressor", Opts: map[string]float64{"threshold": 0.05}, Key: "kick", Line: 4},
	}) {
		t.Errorf("buses %+v", b)
	}
	if s := Sends(code); !reflect.DeepEqual(s, []Send{{Part: "keys", Bus: "space", Level: 0.3, Line: 5}, {Part: "keys", Bus: "hall", Level: 0.5, Line: 6}}) {
		t.Errorf("sends %+v", s)
	}
	if d := Ducks(code); !reflect.DeepEqual(d, []Duck{{Part: "pad", Key: "kick", Amount: 0.6, Release: 0.25, Line: 8}, {Part: "pad", Key: "kick", Amount: 0.7, Release: 0.5, Line: 9}}) {
		t.Errorf("ducks %+v", d)
	}
	p := Plugs(code)
	if len(p) != 3 {
		t.Fatalf("plugs %+v", p)
	}
	if !reflect.DeepEqual(p[0], PlugUse{Part: "keys", Effect: true, Builtin: true, Name: "echo", Opts: map[string]float64{"phase": 0.25, "mix": 0.3}, Line: 7}) {
		t.Errorf("echo %+v", p[0])
	}
	if !reflect.DeepEqual(p[1], PlugUse{Part: "pad", Effect: true, Builtin: true, Name: "compressor", Opts: map[string]float64{"threshold": 0.05}, Key: "kick", Line: 10}) {
		t.Errorf("compressor %+v", p[1])
	}
	if !reflect.DeepEqual(p[2], PlugUse{Part: "pad", Effect: true, Name: "Sidechain Compressor Stereo", Key: "kick", Line: 11}) {
		t.Errorf("plug-in %+v", p[2])
	}
	if m := Mistakes(code); len(m) != 0 {
		t.Errorf("mistakes in good code: %+v", m)
	}
	bad := "// bus kick reverb\n// bus room revrb\n// bus wet reverb room\n// keys sends 0.3 to nowhere\n// ghost sends 0.3 to wet\n" +
		"// pad ducks under nobody\n// pad through echo phase\n// pad through compressor sidechain nobody\n" +
		"kick: seq 60 >> bd 0.1\nkeys: saw 220 >> mul 0.1\npad: saw 110 >> mul 0.1"
	var got []string
	for _, m := range Mistakes(bad) {
		got = append(got, m.Text)
	}
	all := strings.Join(got, "\n")
	for _, want := range []string{"a chain has that name", "no effect called revrb (did you mean reverb?)", "room needs a number",
		"no bus is called that", "no chain called ghost", "no chain is called that", "phase needs a number", "no chain called nobody for it to listen to"} {
		if !strings.Contains(all, want) {
			t.Errorf("no %q in\n%s", want, all)
		}
	}
}

func TestSong(t *testing.T) {
	code := "// section intro 4 bars: drums pad\n// section verse 1 bar: drums, bass\n// section chorus 8 bars: all\n// song repeat\n" +
		"drums: seq 60 >> bd 0.1\npad: saw 110\nbass: saw 55"
	s := SongOf(code)
	if !s.Repeat || len(s.Sections) != 3 || s.Sections[1].Bars != 1 || !s.Sections[2].All || s.Index("verse") != 1 {
		t.Fatalf("%+v", s)
	}
	if got := s.Silenced(0, Heard(code)); !reflect.DeepEqual(got, map[string]bool{"bass": true}) {
		t.Errorf("intro leaves out %v", got)
	}
	if got := s.Silenced(2, Heard(code)); len(got) != 0 {
		t.Errorf("chorus leaves out %v", got)
	}
	if m := Mistakes(code); len(m) != 0 {
		t.Errorf("%+v", m)
	}
	bad := "// section a 4 bars: drums ghost\n// section a 2 bars: drums\n// section b 0 bars: drums\n// section c 2 bars:\ndrums: seq 60 >> bd 0.1"
	var all []string
	for _, m := range Mistakes(bad) {
		all = append(all, m.Text)
	}
	got := strings.Join(all, "\n")
	for _, want := range []string{"no chain called ghost", "is there already", "at least 1 bar", "names no chains"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestTakesAndFits(t *testing.T) {
	code := "// record \\take 4 beats\n// fit \\guitar 2 beats\n// fit \\vox 8 beats tones\nb: seq 60 >> sp \\take // \\take here stays\nc: seq 60 >> sp \\guitar >> sp \\takeover"
	if got := Takes(code); !reflect.DeepEqual(got, []Take{{Name: "take", Beats: 4, Line: 1}}) {
		t.Errorf("%+v", got)
	}
	if got := Fits(code); !reflect.DeepEqual(got, []Fit{{Name: "guitar", Beats: 2, Pull: 1, Line: 2}, {Name: "vox", Beats: 8, Tones: true, Pull: 1, Line: 3}}) {
		t.Errorf("%+v", got)
	}
	got := RenameSamples(code, map[string]string{"take": "take__r1", "guitar": "guitar__f2"})
	want := "// record \\take 4 beats\n// fit \\guitar 2 beats\n// fit \\vox 8 beats tones\nb: seq 60 >> sp \\take__r1 // \\take here stays\nc: seq 60 >> sp \\guitar__f2 >> sp \\takeover"
	if got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestLinkAndMidiComments(t *testing.T) {
	code := "// bpm link\n// link bpm 128\n// midi cc 74 sets ~cut 200 4000\n// midi cc 1 channel 2 sets f 1 0 0 1\n" +
		"// midi note 36 next section\n// midi note 37 toggles pad\n// midi note 38 section chorus\n// midi note 39 hold\n" +
		"// section chorus 4 bars: all\npad: saw 110 >> lpf ~cut 1.0\n~cut: sig 800\nf: sin 220 >> mul 0.1"
	if !FollowsLink(code) {
		t.Error("bpm link")
	}
	if v, ok := LinkBPM(code); !ok || v != 128 {
		t.Error("link bpm", v)
	}
	got := MidiMaps(code)
	want := []MidiMap{
		{CC: true, Number: 74, Do: "sets", Part: "~cut", From: 200, To: 4000, Line: 3},
		{CC: true, Number: 1, Channel: 2, Do: "sets", Part: "f", Node: 1, From: 0, To: 1, Line: 4},
		{Number: 36, Do: "next", Line: 5},
		{Number: 37, Do: "toggles", Part: "pad", Line: 6},
		{Number: 38, Do: "section", Section: "chorus", Line: 7},
		{Number: 39, Do: "hold", Line: 8},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	if m := Mistakes(code); len(m) != 0 {
		t.Errorf("%+v", m)
	}
	// the master, and a plug-in's control
	wired := MidiMaps("// midi cc 7 master\n// midi cc 74 channel 3 plugin \"Surge XT\" \"A Filter 1 Cutoff\"\n// midi note 40 master\n// midi cc 75 plugin Dexed Cutoff\nf: sin 220")
	if len(wired) != 4 || wired[0].Do != "master" || wired[0].Bad != "" || wired[0].Text() != "master" ||
		wired[1].Do != "plugin" || wired[1].Plug != "Surge XT" || wired[1].Control != "A Filter 1 Cutoff" || wired[1].Channel != 3 ||
		wired[1].Text() != `plugin "Surge XT" "A Filter 1 Cutoff"` ||
		!strings.Contains(wired[2].Bad, "not by a note") || !strings.Contains(wired[3].Bad, "in quotes") {
		t.Errorf("master and plugin lines: %+v", wired)
	}
	bad := "// midi cc 74 sets ~nope 0 1\n// midi note 36 toggles ghost\n// midi note 36 dance\n// midi cc 200 sets f 0 1\n// midi note 1 section verse\nf: sin 220"
	var all []string
	for _, m := range Mistakes(bad) {
		all = append(all, m.Text)
	}
	s := strings.Join(all, "\n")
	for _, w := range []string{"no chain called ~nope", "no chain called ghost", "sets ~chain FROM TO", "0 to 127", "no section called verse"} {
		if !strings.Contains(s, w) {
			t.Errorf("no %q in\n%s", w, s)
		}
	}
}

// An effect Glicol has a node for is Glicol's: a comment that names it is
// told which node.
func TestGlicolsOwnEffectsAreNodes(t *testing.T) {
	for _, n := range []string{"lpf", "hpf", "rlpf", "level", "mono", "ixi_techno", "record"} {
		if IsFX(n) {
			t.Errorf("%s is a built-in effect", n)
		}
	}
	got := Mistakes("// keys through lpf cutoff 800\nkeys: saw 110 >> mul 0.1\n// bus wet hpf\n")
	if len(got) != 2 || !strings.Contains(got[0].Text, ">> lpf 1000.0 1.0") || !strings.Contains(got[1].Text, ">> hpf") {
		t.Errorf("mistakes: %v", got)
	}
}

// A midi line that is read and aimed at nothing the set has is for a
// warning: a plug-in no line plays, a move between sections in a set
// with none. What the set does have is not told of.
func TestMidiLinesAimedAtNothing(t *testing.T) {
	code := "// midi cc 75 plugin \"Surge XT\" \"Cutoff\"\n// midi cc 76 plugin \"kars\" \"Release\"\n// midi cc 77 plugin \"Dragonfly Hall Reverb\" \"Decay\"\n" +
		"// midi note 36 next section\n// midi note 37 previous section\n// midi note 38 hold\n// midi cc 20 level lead\n// midi note 39 dance\n" +
		"// lead plays Kars\n// bus hall through Dragonfly Hall Reverb\n// lead sends 0.3 to hall\nlead: seq 60 >> sawsynth 0.01 0.1\n"
	var got []string
	for _, m := range MidiAimless(code) {
		got = append(got, fmt.Sprintf("%d %s", m.Line, m.Text))
	}
	all := strings.Join(got, "\n")
	if len(got) != 4 || !strings.HasPrefix(got[0], `1 midi: the set has no plug-in called "Surge XT"`) ||
		!strings.Contains(got[0], "Kars") || !strings.Contains(got[1], "4 midi: next section does nothing without sections") || !strings.Contains(got[1], "write // section") ||
		!strings.HasPrefix(got[2], "5 ") || !strings.Contains(got[3], "hold does nothing") {
		t.Errorf("aimless:\n%s", all)
	}
	with := "// section a 4 bars: all\n" + code
	if ms := MidiAimless(with); len(ms) != 1 || ms[0].Line != 2 {
		t.Errorf("with a section, only the plug-in no line plays: %v", ms)
	}
}
