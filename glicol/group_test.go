package glicol

import (
	"fmt"
	"strings"
	"testing"
)

func TestGroupLines(t *testing.T) {
	code := "// c1 c2 sends 0.3 to hall\n// c1 c2 level 0.8\n// the c1 plays loud\n// c1 c2 c9 plays sfz piano\n// bus hall reverb\nc1: sin 440\nc2: sin 660\n"
	s := Parse(code)
	if n := len(s.Sends); n != 2 {
		t.Errorf("%d sends, want one for each chain", n)
	}
	lv := 0
	for _, m := range s.Moves {
		if m.Kind == "level" && m.Beat == 0 && m.Value == 0.8 {
			lv++
		}
	}
	if lv != 2 {
		t.Errorf("%d level lines at beat 0, want 2", lv)
	}
	if got := ungroup("// the c1 plays loud", s.names()); got != nil {
		t.Errorf("a line of words was read as a group: %v", got)
	}
	if m := s.groupMistakes(); len(m) != 1 || m[0].Line != 4 {
		t.Errorf("mistakes %v, want one for line 4 (c9)", m)
	}
}

func TestProseIsNotAPlugin(t *testing.T) {
	s := Parse("// lead through MaGigaverb; a choir-like pad.\n// lead through MaGigaverb\nlead: sin 440\n")
	if len(s.Plugs) != 1 || s.Plugs[0].Line != 2 {
		t.Errorf("plug-ins %v, want the one of line 2", s.Plugs)
	}
	found := false
	for _, m := range s.Mistakes() {
		found = found || m.Line == 1
	}
	if !found {
		t.Error("check says nothing of the sentence on line 1")
	}
}

func TestChordsFor(t *testing.T) {
	code := ChordsFor("keys", "Am  F", "sfz piano", "x _", [][]int{{57, 60, 64}, {53, 57, 60}})
	s := Parse(code)
	if len(s.Mistakes()) != 0 || len(s.Heard) != 3 || len(s.Plugs) != 3 {
		t.Errorf("mistakes %v, %d heard, %d plug lines; want none, 3, 3\n%s", s.Mistakes(), len(s.Heard), len(s.Plugs), code)
	}
}

func TestUnmatchedSetLines(t *testing.T) {
	s := Parse("// a through ZamComp\n// set \"ZamComp\" \"Ratio\" 4\n// set \"ZamCmp\" \"Knee\" 2\n// set \"clap:ZamComp\" \"Knee\" 2\n// move 4 set \"Nobody\" \"Gain\" 1\na: sin 440\n")
	var lines []int
	for _, h := range s.hints() {
		if strings.Contains(h.Text, "no plug-in called that") {
			lines = append(lines, h.Line)
		}
	}
	if fmt.Sprint(lines) != "[3 4 5]" {
		t.Errorf("flagged lines %v, want [3 4 5]", lines)
	}
}

func TestVary(t *testing.T) {
	code := "// bass every 4: 36 _ 48 _\nbass: seq 33 _ 45 _ >> sawsynth 0.01 0.2 >> mul 0.3\n"
	got, bad := Vary(code)
	want := "// bass every 4: 36 _ 48 _\nbass: speed 0.25 >> seq 33 _ 45 _ 33 _ 45 _ 33 _ 45 _ 36 _ 48 _ >> sawsynth 0.01 0.2 >> mul 0.3\n"
	if got != want || len(bad) != 0 {
		t.Errorf("got\n%s\nwant\n%s\n%v", got, want, bad)
	}
	if again, _ := Vary(got); again != got {
		t.Errorf("run again it changed:\n%s", again)
	}
	if len(Parse(code).hints()) == 0 || len(Parse(got).hints()) != 0 {
		t.Error("check should note a chain not yet varied, and nothing once it is")
	}
	if _, bad := Vary("// bass every 4: 36 _\nbass: seq 33 _ 45 _\n"); len(bad) != 1 {
		t.Errorf("a bar of 2 steps against 4: %v", bad)
	}
}

func TestGroupLinesMakeCopies(t *testing.T) {
	s := Parse("// c1 c2 c3 plays Kars\n// set \"Kars\" \"Release\" 2\n// p1 p2 plays sfz piano\n// c1 c2 c3 through reverb room 0.8\n// x1 x2 through ZamDelay sidechain c1\nc1: sin 1\nc2: sin 2\nc3: sin 3\np1: sin 4\np2: sin 5\nx1: sin 6\nx2: sin 7\n")
	var names []string
	for _, u := range s.Plugs {
		names = append(names, u.Part+"="+u.Name+"/"+u.Key)
	}
	want := "[c1=Kars/ c2=Kars#2/ c3=Kars#3/ p1=piano/ p2=piano/ c1=reverb/ c2=reverb/ c3=reverb/ x1=ZamDelay/c1 x2=ZamDelay#2/c1]"
	if fmt.Sprint(names) != want {
		t.Errorf("got  %v\nwant %s", names, want)
	}
	if c := s.Copies["kars"]; fmt.Sprint(c) != "[Kars#2 Kars#3]" {
		t.Errorf("copies %v", c)
	}
	if len(s.Mistakes()) != 0 || len(s.hints()) != 0 {
		t.Errorf("mistakes %v, hints %v", s.Mistakes(), s.hints())
	}
	r := Parse("// a plays Kars\n// b plays Kars\na: sin 1\nb: sin 2\n")
	if len(r.Mistakes()) != 1 || !strings.Contains(r.Mistakes()[0].Text, "name it Kars#2") {
		t.Errorf("repeat message %v", r.Mistakes())
	}
}

func TestPresetWithACommaIsNotProse(t *testing.T) {
	s := Parse("// a plays Surge XT preset Lead, Saw\na: sin 1\n")
	if len(s.Plugs) != 1 || len(s.Mistakes()) != 0 {
		t.Errorf("plugs %v, mistakes %v", s.Plugs, s.Mistakes())
	}
}
