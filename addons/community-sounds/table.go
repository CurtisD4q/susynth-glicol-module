package main

import (
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// row is one line of samples.tsv: a sample, and what it is made from.
type row struct {
	Name    string  // as a set names it: bell_tree
	Is      string  // what it is
	From    string  // the file in from/ it is made from
	Maker   string  // who made that file
	Licence string  // its licence, in short: CC0-1.0
	Words   string  // the licence, in the source's own words
	Said    string  // the link to where it says so
	Link    string  // the link to the file itself
	SHA256  string  // of the file in from/
	Start   float64 // seconds into the file where the sound begins
}

var columns = []string{"name", "what it is", "from", "maker", "licence", "the source's words", "where it says so", "the file", "sha256", "start"}

var goodName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)

// free are the licences a sample here may have: those that let it be
// changed and given out, with nothing asked in return.
var free = []string{"CC0-1.0"}

// readTable reads samples.tsv, and refuses a row that does not say where
// its sound is from and under what licence.
func readTable(path string) ([]row, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseTable(string(b))
}

func parseTable(text string) ([]row, error) {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if lines[0] != strings.Join(columns, "\t") {
		return nil, fmt.Errorf("samples.tsv: its first line is not the names of its %d columns", len(columns))
	}
	var rows []row
	for i, line := range lines[1:] {
		bad := func(format string, a ...any) error {
			return fmt.Errorf("samples.tsv, line %d: %s", i+2, fmt.Sprintf(format, a...))
		}
		c := strings.Split(line, "\t")
		if len(c) != len(columns) {
			return nil, bad("it has %d columns, and the table has %d", len(c), len(columns))
		}
		for j, v := range c {
			if strings.TrimSpace(v) == "" {
				return nil, bad("%s has no %s", c[0], columns[j])
			}
		}
		r := row{Name: c[0], Is: c[1], From: c[2], Maker: c[3], Licence: c[4], Words: c[5], Said: c[6], Link: c[7], SHA256: c[8]}
		if !goodName.MatchString(r.Name) {
			return nil, bad("%q is not a name a sample can have", r.Name)
		}
		if len(rows) > 0 && rows[len(rows)-1].Name >= r.Name {
			return nil, bad("%s is not after %s: the rows are in order of name, each once", r.Name, rows[len(rows)-1].Name)
		}
		if !slices.Contains(free, r.Licence) {
			return nil, bad("%s: its licence is %q, and a sample here has one of %s", r.Name, r.Licence, strings.Join(free, ", "))
		}
		for _, l := range []string{r.Said, r.Link} {
			if !strings.HasPrefix(l, "https://") {
				return nil, bad("%s: %q is not a link", r.Name, l)
			}
		}
		if b, err := hex.DecodeString(r.SHA256); err != nil || len(b) != 32 {
			return nil, bad("%s: %q is not a SHA-256", r.Name, r.SHA256)
		}
		f, err := strconv.ParseFloat(c[9], 64)
		if err != nil || f < 0 || f > 60 || math.IsNaN(f) {
			return nil, bad("%s: its start is %q", r.Name, c[9])
		}
		r.Start = f
		rows = append(rows, r)
	}
	return rows, nil
}

// done is what was done to the file, in words.
func (r row) done(m made) string {
	w := fmt.Sprintf("its level × %.2f (%+.1f dB)", m.gain, 20*math.Log10(m.gain))
	if r.Start > 0 {
		w = fmt.Sprintf("the first %.0f ms left out, ", 1000*r.Start) + w
	}
	return w
}

// page is README.md: what the pack is, and the table, for people to read.
func page(rows []row, did []made) string {
	var b strings.Builder
	makers := map[string]int{}
	for _, r := range rows {
		makers[r.Maker]++
	}
	fmt.Fprintf(&b, head, len(rows), len(makers))
	for _, m := range slices.Sorted(maps.Keys(makers)) {
		fmt.Fprintf(&b, "- %s: %d\n", m, makers[m])
	}
	b.WriteString(how)
	cell := strings.NewReplacer("|", "\\|").Replace
	for i, r := range rows {
		fmt.Fprintf(&b, "| `%s` | %s | %.2f | %s | [%s](%s) | %s | [“%s”](%s) | %s |\n",
			r.Name, cell(r.Is), did[i].seconds, cell(r.Maker), cell(r.From[strings.LastIndex(r.From, "/")+1:]), r.Link, r.Licence, cell(r.Words), r.Said, r.done(did[i]))
	}
	b.WriteString(notes)
	return b.String()
}

const head = `# Community sounds: an add-on

%d sounds by %d makers outside Glicol and susynth. **They are not Glicol's sounds**, they are not in the
module or in its download, and nothing adds them by itself. Each maker has put theirs under
[CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/) (its text is in ` + "`CC0-1.0.txt`" + `):

`

const how = `
## Add them

Copy the files in ` + "`sounds/`" + ` (the files, not the folder) into susynth's samples folder. Settings shows
where that is; on Linux it is ` + "`~/.local/share/susynth/samples`" + ` unless you have chosen another.

` + "```sh" + `
git clone https://github.com/CurtisD4q/susynth-glicol-module
mkdir -p ~/.local/share/susynth/samples
cp susynth-glicol-module/addons/community-sounds/sounds/*.flac ~/.local/share/susynth/samples/
` + "```" + `

Then start susynth again, and a set plays each by its name below:

` + "```" + `
beat: seq 60 _ 60 _ >> sp \kickmess_deep_4 >> mul 0.6
` + "```" + `

To take one away, delete its file. No name here is one that glicol.org or Sonic Pi has for a sample of its
own, so none of these plays in the place of another sound.

## What they are

This page is written by ` + "`go run .`" + ` from ` + "`samples.tsv`" + `; do not change it by hand. It is a list of what the
sources say, and is not legal advice. The words between quotation marks are the source's own.

| Name | What it is | Seconds | Its maker | From the file | Licence | In the source's words | What was done to it |
| --- | --- | --- | --- | --- | --- | --- | --- |
`

const notes = `
Every sound is the maker's from where it begins to its end, at the maker's pitch, with its loudest moment put
at 1 dB below the most a file can hold, and written as FLAC at 16 bits.

## The sources

- **The Versilian Community Sample Library** (https://github.com/sgossner/VCSL), by Versilian Studios LLC.
- **FreePats** (https://github.com/freepats): its synthesizer percussion, its Synth Bass 1 and its Spanish
  classical guitar, made by Roberto.
- **samples-flbass** by Bernard Gray, of the Clean-Samples list
  (https://github.com/tidalcycles/Clean-Samples).
- **The Meadowlark factory library**'s bass drums, which its maker, Billy Messenger, made with Kickmess.

` + "`from/`" + ` has the files as their sources give them, and the table has the SHA-256 of each.

## Get it from its maker

- **Free Retro Arcade Sounds**, by The Motion Monkey:
  https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/. Over 300 sounds of the kind old games have:
  explosions, weapons, hits, speech, vehicles, coins and beeps, as WAV (24 bits), OGG and M4A. The page says that they are
  “now under CC0”. It asks those who share them to share the page and not the files, so that people get the
  newest version: none of the files is here. (Read on 27 December 2026, at version 1.0.5.) To play one, copy it
  into the samples folder: ` + "`Hit10.wav`" + ` there is ` + "`sp \\Hit10`" + `.

## Looked at and not taken

- **sounds-wavestab** by Zach Lannes, of the Clean-Samples list: marked CC0. Its maker does not say which
  wavetable the sound was made with, or where that is from.
- **sounds-tr808-fischer**, of the Clean-Samples list. It is marked CC0 by those who packed it. Its maker's
  own text, of 1994, says the samples are “absolutely free” and names no licence, and nothing found says that
  he put them under one.
- **sounds-Dirty**: its own notes call its licence an interpretation.
- **samples-cello-plucked**: marked CC0 by the one who packed it, who is not the one who played it.
- **Ben Burnes's Small Can pack**. A copy of the pack has a README that says CC0, but the maker's own page
  for it (https://ben-burnes.gumroad.com/l/MicroPacks), read on 27 December 2026, states no licence.
- **uzu-drumkit**: under the Unlicense as a whole, with parts by several makers.
- **sampled** (https://github.com/oramics/sampled): “Public Domain” is its own word for drum machines
  recorded by others.

## Not checked

- Nobody has listened to these. They were chosen by what their makers call them, by their pictures
  (spectrograms) and by measurement.
- The makers were not asked. What is here is what their pages and files say.

## Change them

Put a file in ` + "`from/`" + `, write its row in ` + "`samples.tsv`" + `, and run ` + "`go run .`" + `. A row without a maker, a licence, its
words or a link is refused, and so is a licence other than CC0 1.0.
`
