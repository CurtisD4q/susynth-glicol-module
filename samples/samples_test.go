package main

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

// The archive and the page that are here are the ones the table makes.
func TestBuildsWhatIsHere(t *testing.T) {
	rows, err := readTable("samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	made, err := build(".", rows)
	if err != nil {
		t.Fatal(err)
	}
	if here, err := os.ReadFile("../samples.zip"); err != nil || !bytes.Equal(here, made) {
		t.Errorf("../samples.zip is not what the table makes: go run . (%v)", err)
	}
	if here, err := os.ReadFile("../SAMPLES.md"); err != nil || string(here) != page(rows) {
		t.Errorf("../SAMPLES.md is not what the table makes: go run . (%v)", err)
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
	good := []string{"kick", "a kick", "a/k.wav", "A Maker", "CC0-1.0", "CC0", "https://a", "https://b", strings.Repeat("ab", 32), "1", "0", "1", "0.5", "0.1", "1", ""}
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
	for i, v := range map[int]string{0: "../kick", 3: "", 4: "", 5: " ", 6: "", 7: "a friend", 8: "abc", 9: "2", 11: "0", 12: "x", 14: "-1"} {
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
	if _, err := make1(".", r); err == nil {
		t.Error("another file than the one the row means was taken")
	}
	r = rows[0]
	r.Gain *= 30
	if _, err := make1(".", r); err == nil {
		t.Error("a sample cut off at the top was made")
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
				got, depth, rate, err := decodeFLAC(encodeFLAC(ch, 44100))
				if err != nil || depth != 16 || rate != 44100 || len(got) != channels {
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
