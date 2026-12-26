package glicol

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/CurtisD4q/susynth/kit/plan"
	"github.com/CurtisD4q/susynth/kit/score"
)

// A set built a part at a time: AddPart writes one part of a plan into a
// set that is there, and leaves every other line of it as it was, whoever
// wrote it. So a plan and a set can grow together, by turns, with changes
// made by hand in between.

// AddPart is code with part name of the plan in it, and the chains the part
// is. The part's own lines, if it is in the set already, are written over
// only when over says so. code "" begins the set. The parts are the chains'
// own, as FromPlan gives them.
func AddPart(code string, p *plan.Plan, name string, over bool) (string, map[string]*plan.Part, error) {
	i := slices.IndexFunc(p.Parts, func(o *plan.Part) bool { return o.Name == name })
	if i < 0 {
		var all []string
		for _, o := range p.Parts {
			all = append(all, o.Name)
		}
		return "", nil, fmt.Errorf("the plan has no part %s: it has %s", name, strings.Join(all, ", "))
	}
	w := &planWriter{p: p, bar: score.BarBeats(p.Num, p.Den), rooms: map[float64]string{}}
	song := w.playings()
	w.split(song)
	w.chains = slices.DeleteFunc(w.chains, func(c planChain) bool { return c.part.Name != name })
	if len(w.chains) == 0 {
		return "", nil, fmt.Errorf("part %s is in no section of the plan", name)
	}
	if strings.TrimSpace(code) == "" {
		h := &planWriter{p: p}
		h.head()
		code = strings.Join(h.lines, "\n") + "\n"
	}
	set := Parse(code)
	if err := agree(set, p); err != nil {
		return "", nil, err
	}
	// what the set has of this part: a chain of its name, and those it had
	// for the sections it sounds otherwise in
	mine := map[string]bool{}
	for _, c := range set.Chains {
		for _, o := range p.Parts {
			if o.Name == c.Name && o.Name != name {
				goto next
			}
		}
		if c.Name == name {
			mine[c.Name] = true
		}
		for _, s := range p.Sections {
			if c.Name == name+"_"+s.Name {
				mine[c.Name] = true
			}
		}
	next:
	}
	for _, c := range w.chains {
		if set.has(c.name) {
			mine[c.name] = true
		}
	}
	if len(mine) > 0 && !over {
		return "", nil, fmt.Errorf("the set has %s already: say so if its lines are to be written over", name)
	}
	lines := set.without(mine)
	lines, err := w.sections(lines, song, mine)
	if err != nil {
		return "", nil, err
	}
	// the part's own lines, last: where the set grows
	for _, b := range set.Buses { // a room that is there is used
		for _, c := range w.chains {
			if size := c.part.Sound.Set["room"]; size > 0 && b.Name == roomName(size) && b.FX == "reverb" {
				w.rooms[size] = b.Name
			}
		}
	}
	w.lines = nil
	var chains []string
	parts := map[string]*plan.Part{}
	for _, c := range w.chains {
		middle, err := w.notes(c, song)
		if err != nil {
			return "", nil, err
		}
		text, err := w.sound(c, middle)
		if err != nil {
			return "", nil, err
		}
		chains = append(chains, text)
		parts[c.name] = c.part
	}
	// a drummer comes with the first part he plays: his line in a set with
	// no drum in it is a mistake
	var drummers []string
	for _, s := range song {
		if !w.p.Drummed(s.Section, name) || !slices.Contains(s.Parts, name) || w.drummed(append(slices.Clone(lines), drummers...), s) {
			continue
		}
		l := "// drummer " + w.p.Drummer
		if s.Drummer != "" {
			l = "// " + s.as + " drummer " + s.Drummer
		}
		drummers = append(drummers, l)
	}
	w.lines = append(drummers, w.lines...)
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	lines = append(append(lines, ""), w.lines...)
	return strings.Join(append(lines, chains...), "\n") + "\n", parts, nil
}

// head writes what a plan says of the whole song but its sections.
func (w *planWriter) head() {
	p := w.p
	if p.Title != "" {
		w.say("title %s", plainly(p.Title))
	}
	if p.Idea != "" {
		w.say("idea: %s", plainly(p.Idea))
	}
	w.say("glicol: fixed")
	w.say("bpm %s", num(p.BPM))
	if p.Num != 4 || p.Den != 4 {
		w.say("time %d/%d", p.Num, p.Den)
	}
	if p.Swing > 50 {
		if p.SwingOf == 16 {
			w.say("swing %s 16", num(p.Swing))
		} else {
			w.say("swing %s", num(p.Swing))
		}
	}
	if p.Loudness != 0 {
		w.say("master %s lufs", num(p.Loudness))
	}
}

// agree says where a plan and a set are of different songs, which nobody
// but whoever is writing them can settle.
func agree(set *Set, p *plan.Plan) error {
	bpm := set.Tempo
	if bpm == 0 {
		bpm = 120
	}
	if bpm != p.BPM {
		return fmt.Errorf("the set is at %s bpm and the plan at %s: change one", num(bpm), num(p.BPM))
	}
	if set.Num != p.Num || set.Den != p.Den {
		return fmt.Errorf("the set is in %d/%d and the plan in %d/%d: change one", set.Num, set.Den, p.Num, p.Den)
	}
	if !set.Fixed {
		return fmt.Errorf("add the line // glicol: fixed to the set: without it Glicol's synths play sharp of everything else")
	}
	return nil
}

// drummed reports whether lines have a drummer for a section.
func (w *planWriter) drummed(lines []string, s played) bool {
	for _, r := range score.Read(score.Comments(lines, CommentMark)) {
		if r.Kind == score.KindDrummer && r.Err == "" && (len(r.Sections) == 0 && s.Drummer == "" || slices.Contains(r.Sections, s.as)) {
			return true
		}
	}
	return false
}

// dropped are the lines that are of the chains named alone: their code,
// what is said of each, and the patterns only they play.
func (s *Set) dropped(chains map[string]bool) map[int]bool {
	drop := map[int]bool{}
	for _, c := range s.Chains {
		if chains[c.Name] {
			for n := c.First; n <= c.Last; n++ {
				drop[n] = true
			}
		}
	}
	used, others := map[string]bool{}, map[string]bool{}
	for _, r := range s.Score.Rules {
		if r.Kind != score.KindIn || r.Use == "" {
			continue
		}
		for _, n := range r.Names {
			if chains[n] {
				used[r.Use] = true
			} else {
				others[r.Use] = true
			}
		}
	}
	for i, l := range s.Lines {
		if m := aboutOne.FindStringSubmatch(l); m != nil && chains[m[1]] && s.Song.Index(m[1]) < 0 {
			drop[i+1] = true
		}
		if m := aboutPattern.FindStringSubmatch(l); m != nil && used[m[1]] && !others[m[1]] {
			drop[i+1] = true
		}
	}
	return drop
}

// without is the set's lines but the ones dropped with the chains named.
func (s *Set) without(chains map[string]bool) []string {
	if len(chains) == 0 {
		return slices.Clone(s.Lines)
	}
	drop := s.dropped(chains)
	var out []string
	for i, l := range s.Lines {
		if drop[i+1] {
			continue
		}
		if strings.TrimSpace(l) == "" && len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			continue // where the part was
		}
		out = append(out, l)
	}
	return out
}

var (
	// a line about one chain, and no other: its name, then what it says
	aboutOne     = regexp.MustCompile(`^\s*//\s*(~?[a-z][a-z0-9_]*)\s+(?:in|plays|through|sends|ducks|level|gain|vel|len|slide|arp|strum|follows|swing|humanise|humanize|sings|every)\b`)
	aboutPattern = regexp.MustCompile(`^\s*//\s*pattern\s+([a-z][a-z0-9_]*)\b`)
)

// sections has every section of the plan in lines, with the part's chains
// in those it plays in and out of the rest.
func (w *planWriter) sections(lines []string, song []played, mine map[string]bool) ([]string, error) {
	set := Parse(strings.Join(lines, "\n"))
	type block struct {
		at    int // the line it goes after
		lines []string
	}
	var added []block
	// where a section new to the set goes: after the one before it in the
	// song, or before the first there is; in a set with none, under what is
	// said of the whole song
	after := 0
	if n := len(set.Song.Sections); n == 0 {
		for after < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[after]), CommentMark) {
			after++
		}
	} else {
		after = set.Song.Sections[0].Line - 1
	}
	for _, s := range song {
		var ours []string
		for _, c := range w.chains {
			if c.in[s.as] {
				ours = append(ours, c.name)
			}
		}
		i := set.Song.Index(s.as)
		if i < 0 {
			if len(ours) == 0 {
				continue // it comes when one of its parts does
			}
			b := []string{fmt.Sprintf("// section %s %s: %s", s.as, barsSaid(s.Bars), strings.Join(ours, " "))}
			if s.Level != nil && *s.Level != 0 {
				b = append(b, fmt.Sprintf("// %s level %+g dB", s.as, *s.Level))
			}
			if len(s.Chords) > 0 {
				b = append(b, fmt.Sprintf("// %s chords %s", s.as, strings.Join(s.Chords, " ")))
			}
			added = append(added, block{after, b})
			continue
		}
		sec := set.Song.Sections[i]
		if sec.Bars != s.Bars {
			return nil, fmt.Errorf("section %s is %d bars in the set and %d in the plan: change one", s.as, sec.Bars, s.Bars)
		}
		names := sec.Parts
		if sec.All {
			names = slices.Clone(set.Heard)
		}
		names = slices.DeleteFunc(slices.Clone(names), func(n string) bool { return mine[n] || slices.Contains(ours, n) })
		names = append(names, ours...)
		if len(names) == 0 {
			names = []string{"all"}
		}
		lines[sec.Line-1] = fmt.Sprintf("// section %s %s: %s", sec.Name, barsSaid(sec.Bars), strings.Join(names, " "))
		// the lines under it that are about it are its own
		after = sec.Line
		for after < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[after]), CommentMark+" "+sec.Name+" ") {
			after++
		}
	}
	for i := len(added) - 1; i >= 0; i-- { // from the last, so the lines before stay where they are
		b := added[i]
		if len(set.Song.Sections) == 0 && i == 0 {
			b.lines = append([]string{""}, b.lines...)
		}
		lines = slices.Insert(lines, b.at, b.lines...)
	}
	return lines, nil
}

func barsSaid(n int) string {
	if n == 1 {
		return "1 bar"
	}
	return fmt.Sprintf("%d bars", n)
}
