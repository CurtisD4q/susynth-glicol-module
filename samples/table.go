package main

import (
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// row is one line of samples.tsv: a sample, what it is made from, and what
// is done to that.
type row struct {
	Name    string  // as a set names it: 808bd
	Is      string  // what it is
	From    string  // the file in from/ it is made from
	Maker   string  // who made that file
	Licence string  // its licence, in short: CC0-1.0
	Words   string  // the licence, in the source's own words
	Said    string  // the link to where it says so
	Link    string  // the link to the file itself
	SHA256  string  // of the file in from/
	Mono    bool    // its channels are made into one
	Start   float64 // seconds into the file where the sample begins
	Speed   float64 // how much faster it is played: 2 is an octave up
	Seconds float64 // how long the sample is
	Fade    float64 // the seconds at its end in which it falls to nothing
	Gain    float64 // what its level is multiplied by
	Differs string  // how it is not like the sample that had the name before
}

var columns = []string{"name", "what it is", "from", "maker", "licence", "the source's words", "where it says so", "the file", "sha256", "channels", "start", "speed", "seconds", "fade", "level", "how it differs"}

var goodName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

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
			if strings.TrimSpace(v) == "" && columns[j] != "how it differs" {
				return nil, bad("%s has no %s", c[0], columns[j])
			}
		}
		r := row{Name: c[0], Is: c[1], From: c[2], Maker: c[3], Licence: c[4], Words: c[5], Said: c[6], Link: c[7], SHA256: c[8], Mono: c[9] == "1", Differs: c[15]}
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
		if c[9] != "1" && c[9] != "as it was" {
			return nil, bad("%s: channels is %q, not 1 or as it was", r.Name, c[9])
		}
		for j, v := range []*float64{&r.Start, &r.Speed, &r.Seconds, &r.Fade, &r.Gain} {
			f, err := strconv.ParseFloat(c[10+j], 64)
			if err != nil || f < 0 || f > 60 || math.IsNaN(f) {
				return nil, bad("%s: %s is %q", r.Name, columns[10+j], c[10+j])
			}
			*v = f
		}
		if r.Speed == 0 || r.Gain == 0 || r.Seconds == 0 || r.Fade > r.Seconds {
			return nil, bad("%s: a speed, a level or a length of nothing, or a fade longer than the sample", r.Name)
		}
		rows = append(rows, r)
	}
	return rows, nil
}

// done is what was done to the file, in words.
func (r row) done() string {
	var w []string
	if r.Mono {
		w = append(w, "both channels made into one")
	}
	if r.Speed != 1 {
		w = append(w, fmt.Sprintf("played %s times as fast (%+.1f semitones)", number(r.Speed), 12*math.Log2(r.Speed)))
	}
	cut := number(r.Seconds) + " s"
	if r.Start > 0 {
		cut += " from " + number(r.Start) + " s in"
	}
	w = append(w, cut)
	if r.Fade > 0 {
		w = append(w, "a fade of "+number(r.Fade)+" s at the end")
	}
	return strings.Join(append(w, fmt.Sprintf("level × %s (%+.1f dB)", number(r.Gain), 20*math.Log10(r.Gain))), ", ")
}

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// page is SAMPLES.md: the table, for people to read.
func page(rows []row) string {
	var b strings.Builder
	count, makers := map[string]int{}, map[string]bool{}
	for _, r := range rows {
		count[r.Licence]++
		makers[r.Maker] = true
	}
	fmt.Fprintf(&b, `# Where each sample is from

Written by `+"`go run .`"+` in `+"`samples/`"+`, from `+"`samples/samples.tsv`"+`; do not change it by hand.
It is a list of what the sources say. It is not legal advice.

%d samples, by %d makers.`, len(rows), len(makers))
	for _, l := range free {
		fmt.Fprintf(&b, " %d are under %s.", count[l], l)
	}
	b.WriteString(`

None of these sounds is from Dirt-Samples, where the samples that had these names before were
from. Each row says how the sound differs from the one that had its name, where it is not close.
The words between quotation marks are the source's own.

| Name | What it is | From the file | Its maker | Licence | In the source's words | What was done to it | How it differs from the one before |
| --- | --- | --- | --- | --- | --- | --- | --- |
`)
	cell := strings.NewReplacer("|", "\\|").Replace
	for _, r := range rows {
		fmt.Fprintf(&b, "| `%s` | %s | [%s](%s) | %s | %s | [“%s”](%s) | %s | %s |\n",
			r.Name, cell(r.Is), cell(r.From[strings.LastIndex(r.From, "/")+1:]), r.Link, cell(r.Maker), r.Licence, cell(r.Words), r.Said, r.done(), cell(r.Differs))
	}
	b.WriteString(notes)
	return b.String()
}

const notes = `
## Not here

| Name | Why |
| --- | --- |
| ` + "`latibro`" + ` | What it was is not known: a short, steady buzz on D sharp and A sharp, by its measurements. No sound could be called one of its kind. The module says so of a set that names it. |

## The sources

- **Sonic Pi** (https://github.com/sonic-pi-net/sonic-pi). Its ` + "`LICENSE.md`" + ` says all its samples are
  “individually licensed” under CC0 1.0, and its ` + "`etc/samples/README.md`" + ` links each to the page on
  freesound.org it is from, where its maker put it. Those pages were read, for every one here but
  ` + "`tbd_pad_1`" + `, which The Black Dog gave to Sonic Pi. The files are Sonic Pi's, which are cut and
  levelled already.
- **The Versilian Community Sample Library** (https://github.com/sgossner/VCSL), by Versilian Studios LLC.
- **FreePats** (https://github.com/freepats): its synthesizer percussion, its Synth Bass 1 and its Spanish
  classical guitar, made by Roberto.
- **samples-flbass** and **sounds-wavestab**, of the Clean-Samples list
  (https://github.com/tidalcycles/Clean-Samples).
- **The Meadowlark factory library**'s bass drums, which its maker made with Kickmess.
- **The Motion Monkey**'s Free Retro Arcade Sounds Pack 1.0.5. Its maker's own page
  (https://www.themotionmonkey.co.uk/free-resources/retro-arcade-sounds/), read on 27 December 2026, says
  that the pack is made by them and is “now under CC0”, and offers the same version. The files here are from a
  copy of the pack at https://github.com/lavenderdotpet/CC0-Public-Domain-Sounds, with the maker's README.
  The owner downloaded the maker's own pack that day (` + "`MMRetroArcadeSoundsPack1_0_5.zip`" + `, SHA-256
  ` + "`260da5677294af545815ee998f311ad25c37b6d6ad0105c55e26cc34e9aaac8e`" + `), and the six files here are the
  same as in it, byte for byte.

` + "`samples/from/`" + ` has the files as their sources give them, and the table has the SHA-256 of each.

## Looked at and not taken

- **sounds-tr808-fischer**, of the Clean-Samples list, and in Dirt-Samples too. It is marked CC0 by those
  who packed it. Its maker's own text, of 1994, says the samples are “absolutely free” and names no
  licence, and nothing found says that he put them under one.
- **sounds-Dirty**: its own notes call its licence an interpretation.
- **Sonic Pi's ` + "`hat_noiz`" + `**: its page on freesound.org is marked CC0, and says it is the hi-hat of a
  Daft Punk track.
- **Sonic Pi's ` + "`bd_haus`" + `**: its page is marked CC0, and says it is two other bass drums mixed, which
  it does not name.
- **Sonic Pi's ` + "`loop_amen`" + ` and ` + "`loop_amen_full`" + `**, and what the maker of the first has besides.
- **samples-cello-plucked**: marked CC0 by the one who packed it, who is not the one who played it.
- **Ben Burnes's Small Can pack**, which ` + "`can`" + ` was from in 0.5.0. A copy of the pack has a README that
  says CC0, but the maker's own page for it (https://ben-burnes.gumroad.com/l/MicroPacks), read on 27
  December 2026, states no licence.
- **uzu-drumkit**: under the Unlicense as a whole, with parts by several makers.
- **sampled** (https://github.com/oramics/sampled): “Public Domain” is its own word for drum machines
  recorded by others.

## Not checked

- Nobody has listened to these samples. They were chosen by what their makers call them, by their pictures
  (spectrograms) and by measurement: length, level, pitch and how the sound is spread. What the voices say is
  from their files' names.
- The makers were not asked. What is here is what their pages and files say.
`
