package glicol

import (
	"archive/zip"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

// glicolOrg are the 54 samples glicol.org loads.
const glicolOrg = "808bd 808ch 808clap 808ht 808lt 808oh 808sd bass3 bin blip boip bong bpblart can casiohigh casiolow casionoise cb closedhh clubkick crash echo fat808sub giveit glass guitar hit1 hit2 hit3 industrial junglesine kick1 kick2 latibro moog openhh pad perc1 perc2 pluck ride rm sax sid snare1 snare2 stab talk1 talk2 tink tok ufo whoosh wind"

// sampleTable is samples/samples.tsv: a map for each row, by its columns.
func sampleTable(t *testing.T) map[string]map[string]string {
	t.Helper()
	b, err := os.ReadFile("../samples/samples.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	names := strings.Split(lines[0], "\t")
	out := map[string]map[string]string{}
	for _, l := range lines[1:] {
		row := map[string]string{}
		for i, v := range strings.Split(l, "\t") {
			row[names[i]] = strings.TrimSpace(v)
		}
		out[row["name"]] = row
	}
	return out
}

// unlicensed says what is wrong with the files of an archive: one that has
// no row in the table, or a row that gives no licence, no words of its
// source, no maker or no link.
func unlicensed(files []string, table map[string]map[string]string) []string {
	var bad []string
	for _, f := range files {
		name, flac := strings.CutSuffix(f, ".flac")
		row, ok := table[name]
		if !flac || !ok {
			bad = append(bad, f+" has no row in samples/samples.tsv")
			continue
		}
		for _, c := range []string{"maker", "licence", "the source's words", "where it says so", "the file"} {
			if row[c] == "" || (c == "where it says so" || c == "the file") && !strings.HasPrefix(row[c], "https://") {
				bad = append(bad, f+": its row does not give "+c)
			}
		}
	}
	return bad
}

// Every sample the module gives out has a row that says whose it is, under
// what licence, and where that is said; every row is in the archive; and
// the samples glicol.org has are here or are said to be gone.
func TestSamplesHaveALicence(t *testing.T) {
	z, err := zip.OpenReader("../samples.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	table := sampleTable(t)
	var files, names []string
	for _, f := range z.File {
		files = append(files, f.Name)
		names = append(names, strings.TrimSuffix(f.Name, ".flac"))
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if b, err := io.ReadAll(r); err != nil || !strings.HasPrefix(string(b), "fLaC") {
			t.Errorf("%s is not a FLAC file (%v)", f.Name, err)
		}
		r.Close()
	}
	for _, bad := range unlicensed(files, table) {
		t.Error(bad)
	}
	for name := range table {
		if !slices.Contains(names, name) {
			t.Errorf("%s has a row in samples/samples.tsv and is not in samples.zip", name)
		}
	}
	page, err := os.ReadFile("../SAMPLES.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Fields(glicolOrg) {
		_, gone := noLongerHere[name]
		if gone == slices.Contains(names, name) {
			t.Errorf("%s: in samples.zip %v, said to be gone %v", name, !gone, gone)
		}
		if !strings.Contains(string(page), "`"+name+"`") {
			t.Errorf("SAMPLES.md does not name %s", name)
		}
	}
	if want := len(strings.Fields(glicolOrg)) - len(noLongerHere); len(names) != want {
		t.Errorf("samples.zip has %d samples, want %d", len(names), want)
	}
}

// The check above can fail: a file with no row, a row with no licence, and
// a row whose link is not one.
func TestUnlicensedIsFound(t *testing.T) {
	good := map[string]string{"maker": "a", "licence": "CC0-1.0", "the source's words": "b", "where it says so": "https://c", "the file": "https://d"}
	with := func(column, v string) map[string]string {
		row := map[string]string{}
		for k, was := range good {
			row[k] = was
		}
		row[column] = v
		return row
	}
	table := map[string]map[string]string{"kick": good, "bare": with("licence", ""), "lost": with("where it says so", "a friend"), "gone": with("the file", "")}
	if bad := unlicensed([]string{"kick.flac"}, table); len(bad) != 0 {
		t.Errorf("a sample with all of it: %v", bad)
	}
	for _, f := range []string{"stray.flac", "kick.wav", "bare.flac", "lost.flac", "gone.flac"} {
		if bad := unlicensed([]string{"kick.flac", f}, table); len(bad) != 1 || !strings.HasPrefix(bad[0], f) {
			t.Errorf("%s was not found: %v", f, bad)
		}
	}
}

// A set that names a sample the module has no more is told so, on its line,
// and one that names the others is not.
func TestASampleThatIsGone(t *testing.T) {
	got := Mistakes("a: seq 60 >> sp \\808bd\nb: seq 60 >> sp \\latibro\n// \\latibro in a comment\n")
	if len(got) != 1 || got[0].Line != 2 || !strings.Contains(got[0].Text, "\\latibro") || !strings.Contains(got[0].Text, "no longer") {
		t.Errorf("got %v", got)
	}
	for _, name := range strings.Fields(glicolOrg) {
		if _, gone := noLongerHere[name]; !gone && len(Mistakes("a: seq 60 >> sp \\"+name+"\n")) != 0 {
			t.Errorf("%s: %v", name, Mistakes("a: seq 60 >> sp \\"+name+"\n"))
		}
	}
}
