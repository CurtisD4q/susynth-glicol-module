// Package glicoljs runs the JavaScript that code written for glicol.org
// carries between ## and #, as glicol.org runs it, and puts what it gives
// in its place.
//
// glicol.org (window.run in Glicol's js/src/glicol.js) splits the code at
// each ##...#, runs each one as a strict-mode function, and puts the
// result's text in its place: nothing when there is no result, or when it
// throws (with a warning in the console). A piece that has ; or the two
// characters \n in it is a function body (it may return), any other is an
// expression. Every piece runs, in order, comments included: a song sets
// window.mix in a comment line and reads ##mix# further down.
//
// The helpers a song can call are glicol.org's own (js/src/utils.js):
// setBPM, s (a sample's name), r (Math.random), trackAmp, log, warn,
// console.log, and those that list and add samples (helpers). The JavaScript here can do nothing else: it has no network,
// files or clock beyond Date, and a piece that runs too long is stopped.
package glicoljs

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"runtime/metrics"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dop251/goja"
)

// piece is glicol.org's own pattern: /(##.*?#)/s
var returns = regexp.MustCompile(`\breturn\b`)

var piece = regexp.MustCompile(`(?s)##.*?#`)

// Limit is how long one run's JavaScript may take, all pieces together.
const Limit = 2 * time.Second

// MemoryLimit is how much more memory one run's JavaScript may take, all
// pieces together: a set from anywhere must not be able to take the
// computer's.
const MemoryLimit = 256 << 20

// maxDepth is how deep its functions may call one another.
const maxDepth = 10000

// maxValue is the longest text a piece may put in the code.
const maxValue = 64 << 10

// watch stops the JavaScript when it has run for Limit, or taken
// MemoryLimit more memory than when it began; the function it gives stops
// the watching.
func (r *runner) watch() func() {
	heap := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	metrics.Read(heap)
	start := heap[0].Value.Uint64()
	done := make(chan struct{})
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		end := time.After(Limit)
		for {
			select {
			case <-done:
				return
			case <-end:
				r.vm.Interrupt("it ran longer than " + Limit.String())
				return
			case <-tick.C:
				metrics.Read(heap)
				if now := heap[0].Value.Uint64(); now > start && now-start > MemoryLimit {
					r.vm.Interrupt(fmt.Sprintf("it took more than %d MB of memory", MemoryLimit>>20))
					return
				}
			}
		}
	}()
	return func() { close(done) }
}

// Note is something the JavaScript said: a warning (it threw, or a helper
// was given the wrong thing) or what it logged. Line counts from 1 in the
// code as it was given.
type Note struct {
	Line int
	Warn bool
	Text string
}

// Result is the code with every ##...# replaced, and what the JavaScript
// said along the way.
type Result struct {
	Code  string
	Notes []Note
	// BPM is the last tempo setBPM was given; 0 when it was not called
	BPM float64
	// Wants are the samples it asked for from the web (addSampleFiles)
	Wants []Want
	// Map takes places in Code to where they were written
	Map *Map
}

// Has says whether code has any JavaScript for Run to do.
func Has(code string) bool { return strings.Contains(code, "##") }

// Run runs each ##...# in code, in order, and puts its value in its place.
// samples are the names s() picks from, in a fixed order (glicol.org's is
// the order its samples happened to load in).
func Run(code string, samples []string) Result {
	return RunSeeded(code, samples, rand.Uint64())
}

// RunSeeded is Run with the seed its random numbers begin from: the same
// seed, the same code.
func RunSeeded(code string, samples []string, seed uint64) Result {
	if !Has(code) {
		return Result{Code: code}
	}
	r := &runner{vm: goja.New(), samples: samples, seed: seed}
	r.vm.SetMaxCallStackSize(maxDepth)
	r.setup()
	defer r.watch()()

	var b strings.Builder
	where := &Map{lines: strings.Split(code, "\n")}
	last := 0
	in, at := Pos{1, 0}, Pos{1, 0} // where code[last] is, and b's end
	for _, m := range piece.FindAllStringIndex(code, -1) {
		b.WriteString(code[last:m[0]])
		in, at = in.after(code[last:m[0]]), at.after(code[last:m[0]])
		r.line = in.Line
		v := r.piece(code[m[0]:m[1]])
		b.WriteString(v)
		e := edit{out0: at, out1: at.after(v), in0: in, in1: in.after(code[m[0]:m[1]])}
		where.edits = append(where.edits, e)
		in, at, last = e.in1, e.out1, m[1]
	}
	b.WriteString(code[last:])
	out := b.String()
	if r.bpm > 0 {
		// the tempo goes where every other part of the program reads it;
		// the last // bpm line is the one that counts
		if !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		out += "// bpm " + strconv.FormatFloat(r.bpm, 'f', -1, 64) + "\n"
	}
	return Result{Code: out, Notes: r.notes, BPM: r.bpm, Wants: r.wants, Map: where}
}

type runner struct {
	vm      *goja.Runtime
	samples []string
	line    int
	notes   []Note
	bpm     float64
	wants   []Want
	seed    uint64
}

func (r *runner) say(warn bool, text string) {
	r.notes = append(r.notes, Note{Line: r.line, Warn: warn, Text: text})
}

// piece runs one ##...# as glicol.org does and gives the text that goes in
// its place.
func (r *runner) piece(p string) string {
	body := strings.ReplaceAll(p, "#", "")
	var src string
	if strings.Contains(body, `\n`) || strings.Contains(body, ";") {
		src = "'use strict'; (()=>{" + body + "\n})()"
	} else {
		src = "'use strict'; (()=>(" + body + "\n))()"
	}
	v, err := r.vm.RunString(src)
	if err != nil {
		var ie *goja.InterruptedError
		if errors.As(err, &ie) {
			r.say(true, fmt.Sprintf("JavaScript stopped: %v", ie.Value()))
			// the runtime stays interrupted: nothing after this runs
			return ""
		}
		r.say(true, "JavaScript failed, so it is left out (as on glicol.org): "+firstLine(err.Error()))
		return ""
	}
	if v == nil || goja.IsUndefined(v) {
		// as on glicol.org, which says nothing of it: the chains it was to
		// write are not there. A block that only sets things up has no code in it
		if strings.Contains(body, ">>") && !returns.MatchString(body) {
			r.say(true, "this ##...# has code in it and gives none, so nothing of it is heard: a block of several statements gives what it says to return")
		}
		return ""
	}
	if out := v.String(); len(out) <= maxValue {
		return out
	}
	r.say(true, fmt.Sprintf("JavaScript gave more than %d KB of code, so it is left out", maxValue>>10))
	return ""
}

func (r *runner) setup() {
	vm := r.vm
	g := vm.GlobalObject()
	g.Set("window", g)
	// glicol.org's random numbers are the browser's; here, too, a fresh set
	// each run (Run), unless whoever runs it gives the seed
	seed := r.seed
	src := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	vm.SetRandSource(src.Float64)

	logf := func(warn bool) func(goja.FunctionCall) goja.Value {
		return func(c goja.FunctionCall) goja.Value {
			var parts []string
			for _, a := range c.Arguments {
				parts = append(parts, strings.ReplaceAll(a.String(), "%c", ""))
			}
			r.say(warn, strings.Join(parts, " "))
			return goja.Undefined()
		}
	}
	console := vm.NewObject()
	console.Set("log", logf(false))
	console.Set("info", logf(false))
	console.Set("warn", logf(true))
	console.Set("error", logf(true))
	g.Set("console", console)
	g.Set("log", logf(false))
	g.Set("warn", logf(true))

	g.Set("setBPM", func(c goja.FunctionCall) goja.Value {
		v := c.Argument(0).Export()
		bpm, ok := toFloat(v)
		if !ok {
			r.say(true, "BPM should be a number.")
			return goja.Undefined()
		}
		if !(bpm >= 20 && bpm <= 999) { // NaN (0/0) is no tempo either
			r.say(true, fmt.Sprintf("setBPM(%g): the tempo is from 20 to 999", bpm))
			return goja.Undefined()
		}
		r.bpm = bpm
		r.say(false, fmt.Sprintf("BPM set to: %g", bpm))
		return goja.Undefined()
	})
	g.Set("trackAmp", func(c goja.FunctionCall) goja.Value {
		a, ok := toFloat(c.Argument(0).Export())
		switch {
		case !ok:
			r.say(true, "Amplitude should be a number.")
		case !(a <= 1): // NaN too
			r.say(true, "Amplitude should not exceed 1.0.")
		default:
			// glicol.org says this and gives the number to its engine,
			// which keeps it and never uses it (Glicol 0.13.4): the sound
			// is the same there with it and without
			r.say(false, fmt.Sprintf("The amplitude of each track is set to: %g", a))
		}
		return goja.Undefined()
	})
	r.helpers()
	math := g.Get("Math").ToObject(vm)
	g.Set("r", math.Get("random"))
	g.Set("s", r.pickSample)
	g.Set("getRandSample", r.pickSample)
}

// helpers are the rest of what glicol.org gives a song's JavaScript
// (js/src/utils.js): the samples and nodes there are, and adding samples.
// What draws on the page there (help, the visualizer) says nothing here,
// so a song that calls it still plays.
func (r *runner) helpers() {
	vm, g := r.vm, r.vm.GlobalObject()
	const more = "👇" // what glicol.org's own return, to be read in its console
	names := func() []string {
		out := append([]string(nil), r.samples...)
		for _, w := range r.wants {
			if !slices.Contains(out, w.Name) {
				out = append(out, w.Name)
			}
		}
		return out
	}
	g.Set("allSamples", func() []string { return names() })
	g.Set("showAllSamples", func() string {
		r.say(false, strings.Join(names(), " "))
		return more
	})
	sayNodes := func() {
		for _, k := range nodeKinds {
			r.say(false, k.kind+": "+strings.Join(k.nodes, " "))
		}
	}
	g.Set("allNodes", func() goja.Value {
		o := vm.NewObject()
		for _, k := range nodeKinds {
			o.Set(k.kind, k.nodes)
		}
		return o
	})
	g.Set("showAllNodes", func() string {
		sayNodes()
		return more
	})
	g.Set("d", func() string {
		sayNodes()
		r.say(false, strings.Join(names(), " "))
		return more
	})
	// window.sampleBuffers: a song may count or list its names
	bufs := vm.NewObject()
	for _, n := range r.samples {
		bufs.Set(n, true)
	}
	g.Set("sampleBuffers", bufs)
	g.Set("rnds", r.pickSample)

	// the samples glicol.org loads are here already
	g.Set("loadSamples", func() {})
	g.Set("addSampleFiles", func(c goja.FunctionCall) goja.Value {
		name, isName := c.Argument(0).Export().(string)
		url, isURL := c.Argument(1).Export().(string)
		switch {
		case !isName && !isURL:
			r.say(true, "addSampleFiles() opens a file picker on glicol.org: here, put the files in your samples folder, and each is a sample by its name")
		case !isName || !isURL:
			r.say(true, `addSampleFiles takes a name and where it is: addSampleFiles("kick", "https://example.com/kick.wav")`)
		case !sampleName.MatchString(name):
			r.say(true, fmt.Sprintf("addSampleFiles(%q, ...): a sample's name is lower-case letters, digits and _", name))
		default:
			r.wants = append(r.wants, Want{Name: name, URL: url, Line: r.line})
			bufs.Set(name, true)
		}
		return goja.Undefined()
	})
	g.Set("addSampleFolder", func() {
		r.say(true, "addSampleFolder() opens a folder picker on glicol.org: here, put the folder in your samples folder, and it is a bank by its name")
	})

	// the page's own: nothing to do here
	quiet := func(goja.FunctionCall) goja.Value { return goja.Undefined() }
	for _, n := range []string{"help", "h", "v", "table", "clearConsole", "displayInfo", "visualizeTimeDomainData", "visualizeFrequencyData"} {
		g.Set(n, quiet)
	}
	g.Set("stop", func() { r.say(true, "stop() stops the sound on glicol.org: here, ^G does") })
	g.Set("emoj", more)
}

// sampleName is a name a sample may be added under.
var sampleName = regexp.MustCompile(`^[a-z0-9][a-z0-9_]{0,30}$`)

// nodeKinds are Glicol's nodes by kind, as glicol.org's allNodes() gives
// them (js/src/utils.js), in its order.
var nodeKinds = []struct {
	kind  string
	nodes []string
}{
	{"oscillator", []string{"sin", "squ", "saw", "tri"}},
	{"sequencing", []string{"seq", "choose"}},
	{"sampling", []string{"sp", "buf(wip)"}},
	{"signal", []string{"constsig", "imp", "noise"}},
	{"operator", []string{"mul", "add"}},
	{"envelope", []string{"envperc", "shape(wip)"}},
	{"filter", []string{"lpf", "hpf", "onepole", "apfgain"}},
	{"effect", []string{"pan(wip)", "balance"}},
	{"dynamic", []string{"meta"}},
	{"extension", []string{"plate", "bd", "sn", "hh", "sawsynth", "squsynth", "trisynth"}},
}

// Want is a sample the JavaScript asked for from the web, with
// addSampleFiles(name, url): its name, where it is, and the line that asked.
type Want struct {
	Name, URL string
	Line      int
}

// pickSample is glicol.org's s(): s() any sample, s(n) the nth (wrapping),
// s(a, b) one from a to b, s("word") one whose name has it, s("a", "b") one
// whose name has both. Where there is none it is a name no sample has, so that
// the set plays, silent there, and the person is told: nothing else is
// picked in its place. (glicol.org gives undefined, and refuses the set.)
func (r *runner) pickSample(c goja.FunctionCall) goja.Value {
	// in the order given: Glicol's own first, as glicol.org has them, so
	// s(42) is the sample it is there
	names := append([]string(nil), r.samples...)
	first, second := c.Argument(0).Export(), c.Argument(1).Export()
	f1, n1 := toFloat(first)
	f2, n2 := toFloat(second)
	s1, str1 := first.(string)
	s2, str2 := second.(string)
	rnd := r.vm.Get("Math").ToObject(r.vm).Get("random")
	random := func() float64 {
		fn, _ := goja.AssertFunction(rnd)
		v, _ := fn(goja.Undefined())
		return v.ToFloat()
	}
	filter := func(words ...string) {
		var out []string
		for _, n := range names {
			ok := true
			for _, w := range words {
				ok = ok && strings.Contains(n, w)
			}
			if ok {
				out = append(out, n)
			}
		}
		names = out
	}
	var idx int
	switch {
	case len(names) == 0:
	case n1 && second == nil:
		idx = jsMod(int(f1), len(names))
	case n1 && n2:
		idx = jsMod(int(jsRound(random()*(f2-f1))+f1), len(names))
	case str1 && second == nil:
		filter(s1)
		idx = int(random() * float64(len(names)))
	case str1 && str2:
		filter(s1, s2)
		idx = int(random() * float64(len(names)))
	default:
		idx = int(random() * float64(len(names)))
	}
	if idx < 0 || idx >= len(names) {
		none, what := "no_sample", "there is no sample for s() to pick"
		if str1 {
			words := []string{s1}
			if str2 {
				words = append(words, s2)
			}
			what = fmt.Sprintf("there is no sample with %s in its name for s() to pick", strings.Join(quoted(words), " and "))
			for _, w := range words {
				if w = notInName.ReplaceAllString(strings.ToLower(w), ""); w != "" && len(w) <= 20 {
					none += "_" + w
				}
			}
		}
		r.say(true, what+": it is silent there")
		return r.vm.ToValue(none)
	}
	r.say(false, names[idx])
	return r.vm.ToValue(names[idx])
}

// notInName is what a sample's name in Glicol cannot have.
var notInName = regexp.MustCompile(`[^a-z0-9_]`)

func quoted(words []string) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = strconv.Quote(w)
	}
	return out
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int64:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

// jsMod is JavaScript's %, whose result has the sign of the left side, as
// glicol.org's index has; a negative index finds no sample there either.
func jsMod(a, n int) int {
	if n == 0 {
		return -1
	}
	return a % n
}

// jsRound is Math.round: .5 goes up.
func jsRound(x float64) float64 {
	f := float64(int64(x))
	if x < 0 && f != x {
		f--
	}
	if x-f >= 0.5 {
		f++
	}
	return f
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
