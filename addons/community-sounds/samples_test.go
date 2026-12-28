package main

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The sounds and the page that are here are the ones the table makes, and
// nothing else is with them.
func TestBuildsWhatIsHere(t *testing.T) {
	rows, err := readTable("samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	made, text, err := build(".", rows)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range made {
		if here, err := os.ReadFile("sounds/" + name); err != nil || !bytes.Equal(here, b) {
			t.Errorf("sounds/%s is not what the table makes: go run . (%v)", name, err)
		}
	}
	here, err := os.ReadDir("sounds")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range here {
		if made[f.Name()] == nil {
			t.Errorf("sounds/%s has no row in the table", f.Name())
		}
	}
	if here, err := os.ReadFile("README.md"); err != nil || string(here) != text {
		t.Errorf("README.md is not what the table makes: go run . (%v)", err)
	}
	used := map[string]bool{}
	for _, r := range rows {
		used[r.From] = true
	}
	dirs, err := os.ReadDir("from")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		files, err := os.ReadDir("from/" + d.Name())
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if name := d.Name() + "/" + f.Name(); !used[name] {
				t.Errorf("from/%s has no row in the table", name)
			}
		}
	}
}

// A row that does not say whose a sound is, or under what licence, is
// refused, and so is a file that is not the one the row means.
func TestRefuses(t *testing.T) {
	head := strings.Join(columns, "\t") + "\n"
	good := []string{"kick", "a kick", "a/k.wav", "A Maker", "CC0-1.0", "CC0", "https://a", "https://b", strings.Repeat("ab", 32), "0"}
	line := func(i int, v string) string {
		c := append([]string(nil), good...)
		if i >= 0 {
			c[i] = v
		}
		return head + strings.Join(c, "\t") + "\n"
	}
	if _, err := parseTable(line(-1, "")); err != nil {
		t.Fatalf("a row with all of it: %v", err)
	}
	for i, v := range map[int]string{0: "../kick", 3: "", 4: "", 5: " ", 6: "", 7: "a friend", 8: "abc", 9: "-1"} {
		if _, err := parseTable(line(i, v)); err == nil {
			t.Errorf("%s of %q was taken", columns[i], v)
		}
	}
	if _, err := parseTable(line(4, "CC-BY-NC-4.0")); err == nil {
		t.Error("a licence that is not on the list was taken")
	}
	if _, err := parseTable(line(-1, "") + strings.Join(good, "\t") + "\n"); err == nil {
		t.Error("a name twice was taken")
	}
	rows, err := readTable("samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	r := rows[0]
	r.SHA256 = strings.Repeat("ab", 32)
	if _, _, err := make1(".", r); err == nil {
		t.Error("another file than the one the row means was taken")
	}
	r = rows[0]
	r.Start = 59
	if _, _, err := make1(".", r); err == nil {
		t.Error("a sample that begins after its end was made")
	}
}

// Every block of every file says the rate its head says: seven once said
// 48,000 in the head and 44,100 in the blocks. The reader refuses such a
// file, and here one is made to see that it does.
func TestEveryBlockSaysTheRateOfTheHead(t *testing.T) {
	files, err := filepath.Glob("sounds/*.flac")
	if err != nil || len(files) == 0 {
		t.Fatal("no sounds", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, _, err := decodeFLAC(b); err != nil {
			t.Errorf("%s: %v", f, err)
		}
		// the head's rate, changed: the blocks now say another
		b[18] ^= 0x10
		if _, _, _, err := decodeFLAC(b); err == nil || !strings.Contains(err.Error(), "a block says") {
			t.Errorf("%s: with another rate in its head: %v", f, err)
		}
	}
}

// Each is as loud at its loudest as the page says, and none is cut off.
func TestLoudest(t *testing.T) {
	rows, err := readTable("samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		b, err := os.ReadFile("sounds/" + r.Name + ".flac")
		if err != nil {
			t.Fatal(err)
		}
		s, err := decode(b)
		if err != nil {
			t.Fatal(err)
		}
		most := 0.0
		for _, ch := range s.ch {
			for _, v := range ch {
				most = max(most, math.Abs(v))
			}
		}
		if math.Abs(most-top) > 0.0001 {
			t.Errorf("%s: %.4f at its loudest, and not %.4f", r.Name, most, top)
		}
	}
}

// The names glicol.org and Sonic Pi have for samples of their own: no sound
// here stands in for one of those.
func TestNamesAreTheirOwn(t *testing.T) {
	rows, err := readTable("samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	theirs := strings.Fields("808bd 808ch 808clap 808ht 808lt 808oh 808sd bass3 bin blip boip bong bpblart can casiohigh casiolow casionoise cb closedhh clubkick crash echo fat808sub giveit glass guitar hit1 hit2 hit3 industrial junglesine kick1 kick2 latibro moog openhh pad perc1 perc2 pluck ride rm sax sid snare1 snare2 stab talk1 talk2 tink tok ufo whoosh wind")
	sonicPi := strings.Fields("ambi_ arovane_ bass_ bd_ drum_ elec_ glitch_ guit_ hat_ loop_ mehackit_ misc_ perc_ ride_ sn_ tabla_ tbd_ vinyl_")
	for _, r := range rows {
		if slices.Contains(theirs, r.Name) || slices.ContainsFunc(sonicPi, func(p string) bool { return strings.HasPrefix(r.Name, p) }) {
			t.Errorf("%s is a name of glicol.org's or of Sonic Pi's", r.Name)
		}
	}
}

// What the encoder writes, the reader reads back: silence, a tone, noise as
// loud as can be, one sample, and lengths about a block's.
func TestFLACIsLossless(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{1, 2, 5, 4095, 4096, 4097, 9000} {
		for kind := range 4 {
			for channels := 1; channels <= 2; channels++ {
				ch := make([][]int16, channels)
				for c := range ch {
					ch[c] = make([]int16, n)
					for i := range ch[c] {
						ch[c][i] = [...]int16{0, int16(i * (c + 1) % 700), int16(r.IntN(1<<16) - 1<<15), int16((i/1000%2*2 - 1) * 32767)}[kind]
					}
				}
				want := []int{44100, 48000, 96000, 11025}[(n+kind)%4] // the last has no number of its own
				got, depth, rate, err := decodeFLAC(encodeFLAC(ch, want))
				if err != nil || depth != 16 || rate != want || len(got) != channels {
					t.Fatalf("%d samples, kind %d: %d bits at %d, %v", n, kind, depth, rate, err)
				}
				for c := range ch {
					if fmt.Sprint(got[c]) != fmt.Sprint(ch[c]) {
						t.Fatalf("%d samples, kind %d, channel %d came back changed", n, kind, c)
					}
				}
			}
		}
	}
}
