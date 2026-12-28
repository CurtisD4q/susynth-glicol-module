package glicol

import (
	"strings"

	"github.com/CurtisD4q/susynth/kit/lang"
	"github.com/CurtisD4q/susynth/kit/songmodel"
)

// What Glicol has to show a person who has not written any yet: its nodes
// with an example of each, the code that plays a sample or an instrument,
// and the set a new editor opens with (songmodel.Catalog).

// sounds are Glicol's nodes, each with an example that plays as it is
// (the tests run every one).
var sounds = []songmodel.Sound{
	{Group: "Oscillators", Name: "sin", Desc: "a sine wave; its number is the pitch in Hz, or a ~chain", Example: "tone: sin 440 >> mul 0.2"},
	{Group: "Oscillators", Name: "saw", Desc: "a sawtooth wave, bright and buzzy", Example: "buzz: saw 110 >> lpf 800.0 1.0 >> mul 0.15"},
	{Group: "Oscillators", Name: "squ", Desc: "a square wave, hollow", Example: "hollow: squ 220 >> lpf 1200.0 1.0 >> mul 0.1"},
	{Group: "Oscillators", Name: "tri", Desc: "a triangle wave, soft", Example: "soft: tri 330 >> mul 0.2"},
	{Group: "Oscillators", Name: "noise", Desc: "white noise; its number is the seed", Example: "air: noise 42 >> hpf 6000.0 1.0 >> mul 0.05"},
	{Group: "Oscillators", Name: "imp", Desc: "a click, this many times a second", Example: "tick: imp 4 >> mul 0.5"},
	{Group: "Sequences", Name: "seq", Desc: "one bar of steps: MIDI notes and _ rests; _60 shares a step between a rest and 60", Example: "melody: seq 60 _ 67 _ 70 _ 67 _ >> sawsynth 0.01 0.2 >> mul 0.2"},
	{Group: "Sequences", Name: "choose", Desc: "picks one of its notes each time a seq plays ~a; a note twice is twice as likely", Example: "random: seq ~a ~a _ ~a >> squsynth 0.01 0.1 >> mul 0.15\n~a: choose 60 63 67 70"},
	{Group: "Sequences", Name: "speed", Desc: "plays a seq faster: 2.0 is two bars in one", Example: "fast: speed 2.0 >> seq 60 _ 67 _ >> trisynth 0.01 0.1 >> mul 0.2"},
	{Group: "Synths", Name: "sawsynth", Desc: "a saw note for each step of a seq; attack and decay in seconds", Example: "pluck: seq 48 _ 55 _ >> sawsynth 0.01 0.3 >> lpf 900.0 1.0 >> mul 0.2"},
	{Group: "Synths", Name: "squsynth", Desc: "a square note for each step of a seq", Example: "beep: seq 72 _ 79 _ >> squsynth 0.005 0.15 >> mul 0.12"},
	{Group: "Synths", Name: "psynth", Desc: "a saw note at places in the bar, with no seq: each is where (0 up to 1) and the MIDI note, with commas between", Example: "arp: psynth `0.0 60, 0.25 63, 0.5 67, 0.75 72` >> mul 2.0"},
	{Group: "Synths", Name: "trisynth", Desc: "a triangle note for each step of a seq", Example: "flute: seq 67 _ 69 71 >> trisynth 0.05 0.4 >> mul 0.2"},
	{Group: "Drums", Name: "bd", Desc: "a kick drum for each step of a seq; its number is the decay in seconds", Example: "kick: seq 60 60 60 60 >> bd 0.3 >> mul 0.5"},
	{Group: "Drums", Name: "sn", Desc: "a snare for each step of a seq", Example: "snare: seq _ 60 _ 60 >> sn 0.15 >> mul 0.4"},
	{Group: "Drums", Name: "hh", Desc: "a hi-hat for each step of a seq", Example: "hat: seq 60 60 60 60 60 60 60 60 >> hh 0.03 >> mul 0.3"},
	{Group: "Effects", Name: "lpf", Desc: "low-pass filter: cutoff in Hz (or a ~chain), then Q", Example: "sweep: saw 110 >> lpf ~cut 2.0 >> mul 0.15\n~cut: sin 0.25 >> mul 600 >> add 900"},
	{Group: "Effects", Name: "hpf", Desc: "high-pass filter: cutoff in Hz, then Q", Example: "thin: noise 42 >> hpf 5000.0 1.0 >> mul 0.05"},
	{Group: "Effects", Name: "meta", Desc: "a node you write, as a Rhai script between backticks: fill output (128 samples a block); input is what comes in, phase, sr and a-z keep their values", Example: "tone: meta `\n    output.pad(128, 0.0);\n    for i in 0..128 {\n        output[i] = sin(2*PI()*phase);\n        phase += 330.0 / sr;\n    };\n    while phase > 1.0 { phase -= 1.0 };\n    output\n` >> mul 0.15"},
	{Group: "Effects", Name: "reverb", Desc: "Freeverb: dampening, room size, width, wet and dry, each 0 to 1", Example: "hall: seq 60 _ 67 _ >> sawsynth 0.01 0.1 >> mul 0.3 >> reverb 0.5 0.8 1.0 0.3 0.7"},
	{Group: "Effects", Name: "expr", Desc: "arithmetic on each sample, between backticks: in is the input; sin(), max(), min(), abs() and the like work", Example: "soft: saw 110 >> expr `max(-0.2, min(0.2, in * 4))`"},
	{Group: "Effects", Name: "eval", Desc: "as expr, with lines that keep a value (name := arithmetic;) before the last, which is the sound; phase counts samples, sr is the rate", Example: "tone: eval `w := 2 * pi() * 330 / sr; sin(w * phase) * 0.1`"},
	{Group: "Effects", Name: "plate", Desc: "plate reverb; its number is how much", Example: "room: seq 60 _ 67 _ >> squsynth 0.01 0.1 >> mul 0.15 >> plate 0.3"},
	{Group: "Effects", Name: "delayms", Desc: "delays a chain by milliseconds; mix it with the chain for an echo", Example: "echo: mix ~dry ~wet >> mul 0.2\n~dry: seq 60 _ _ _ >> sawsynth 0.01 0.1\n~wet: ~dry >> delayms 375 >> mul 0.4"},
	{Group: "Effects", Name: "envperc", Desc: "a percussive envelope, attack and decay, started by each click", Example: "pulse: sin 220 >> mul ~env\n~env: imp 2 >> envperc 0.01 0.3"},
	{Group: "Mixing", Name: "mul", Desc: "multiplies: a level, or a ~chain to change it", Example: "tremolo: sin 440 >> mul ~lfo\n~lfo: sin 4 >> mul 0.1 >> add 0.15"},
	{Group: "Mixing", Name: "add", Desc: "adds a number: with mul, it moves a ~chain into a range", Example: "vibrato: sin ~f >> mul 0.2\n~f: sin 5 >> mul 6 >> add 440"},
	{Group: "Mixing", Name: "pan", Desc: "stereo place, -1 left to 1 right: a number (pan 0.3) or a ~chain that moves it", Example: "wide: sin 330 >> mul 0.2 >> pan ~p\n~p: sin 0.3"},
	{Group: "Mixing", Name: "sig", Desc: "a steady number, as a chain", Example: "left: sin 330 >> mul 0.2 >> pan ~p\n~p: sig -0.7"},
	{Group: "Mixing", Name: "mix", Desc: "adds ~chains together", Example: "both: mix ~a ~b >> mul 0.1\n~a: sin 220\n~b: sin 330"},
	{Group: "Sequences", Name: "sp", Desc: "plays a sample for each step of a seq: \\name, a file in your samples folder by its name", Example: "beat: seq 60 _ 60 60 >> sp \\my_kick >> mul 0.8"},
	{Group: "Sequences", Name: "psampler", Desc: "your samples at times in the bar: \\name@0.5 is halfway through; the number after is the bars it takes", Example: "pat: psampler \"\\my_kick@0 \\my_snare@0.5 \\my_kick@0.75\"(1) >> mul 0.6"},
	{Group: "Sequences", Name: "pattern", Desc: "a number that changes at times in the bar, for any node that takes a number: \"220@0 330@0.5\"(1)", Example: "steps: sin ~f >> mul 0.2\n~f: sig \"220@0 330@0.25 440@0.5 330@0.75\"(1)"},
	{Group: "Sequences", Name: "arrange", Desc: "plays chains in turn, so many bars each, then from the top", Example: "parts: arrange ~a 1 ~b 1 >> mul 0.2 >> pan ~p\n~p: sig 0\n~a: sin 220\n~b: sin 330"},
	{Group: "Effects", Name: "onepole", Desc: "a gentle low-pass: near 1 is darker", Example: "dark: noise 7 >> onepole 0.98 >> mul 0.4"},
	{Group: "Effects", Name: "apfmsgain", Desc: "an all-pass filter: delay in milliseconds, then gain; smears and colours", Example: "smear: seq 60 _ _ _ >> sawsynth 0.005 0.1 >> apfmsgain 23.0 0.7 >> mul 0.2 >> pan ~p\n~p: sig 0"},
	{Group: "Effects", Name: "delayn", Desc: "delays a chain by a number of samples (48000 is a second)", Example: "slap: mix ~d ~e >> mul 0.4\n~d: seq 60 _ _ _ >> sawsynth 0.005 0.1\n~e: ~d >> delayn 4800 >> mul 0.5"},
	{Group: "Effects", Name: "adsr", Desc: "attack, decay, sustain level and release, held while its input is above 0", Example: "swell: saw 220 >> lpf 1500.0 1.0 >> mul ~env >> mul 0.2\n~env: squ 0.5 >> adsr 0.2 0.2 0.5 0.3"},
	{Group: "Mixing", Name: "balance", Desc: "two ~chains as left and right", Example: "wide: balance ~l ~r >> mul 0.2\n~l: sin 220\n~r: sin 330"},
	{Group: "Built-in effects", Name: "reverb", Desc: "a room around the sound: room size, damp, and mix", Example: "// keys through reverb room 0.8 mix 0.5\nkeys: seq 60 _ 64 _ 67 _ _ _ >> trisynth 0.01 0.4 >> mul 0.3"},
	{Group: "Built-in effects", Name: "echo", Desc: "repeats: phase (beats between them), decay, mix", Example: "// lead through echo phase 0.375 decay 4 mix 0.4\nlead: seq 72 _ _ _ 79 _ _ _ >> squsynth 0.005 0.1 >> mul 0.15"},
	{Group: "Built-in effects", Name: "ping_pong", Desc: "an echo that goes left and right: phase, feedback", Example: "// pluck through ping_pong phase 0.25 feedback 0.6\npluck: seq 67 _ _ _ _ _ _ _ >> sawsynth 0.005 0.15 >> lpf 1500.0 1.0 >> mul 0.2"},
	{Group: "Built-in effects", Name: "distortion", Desc: "grit: distort, 0 to 1", Example: "// bass through distortion distort 0.8\nbass: seq 36 _ 36 _ 39 _ 34 _ >> sawsynth 0.01 0.2 >> mul 0.25"},
	{Group: "Built-in effects", Name: "bitcrusher", Desc: "fewer bits and a lower sample rate: bits, sample_rate", Example: "// beat through bitcrusher bits 6 sample_rate 8000\nbeat: seq 60 _ 60 60 >> bd 0.2 >> mul 0.5"},
	{Group: "Built-in effects", Name: "flanger", Desc: "a sweeping comb: phase, depth, feedback", Example: "// pad through flanger phase 4 depth 5\npad: saw 110 >> lpf 1200.0 1.0 >> mul 0.12"},
	{Group: "Built-in effects", Name: "filter", Desc: "a low cut and a high cut for any sound, after its other effects too: low_cut and high_cut in Hz, res from 0 to 1", Example: "// bass through filter low_cut 40 high_cut 400 res 0.3\nbass: saw 55 >> mul 0.2"},
	{Group: "Built-in effects", Name: "pan", Desc: "where a chain sits, whatever plays it: pan from -1 (left) to 1 (right)", Example: "// keys through pan pan -0.4\nkeys: seq 60 _ 67 _ >> trisynth 0.01 0.3 >> mul 0.3"},
	{Group: "Built-in effects", Name: "wobble", Desc: "a filter that opens and closes in time: phase, cutoff_min and cutoff_max in Hz", Example: "// bass through wobble phase 0.5 cutoff_min 200 cutoff_max 2000\nbass: saw 55 >> mul 0.2"},
	{Group: "Built-in effects", Name: "slicer", Desc: "chops the sound on and off in time: phase, wave", Example: "// pad through slicer phase 0.25\npad: saw 220 >> lpf 1500.0 1.0 >> mul 0.12"},
	{Group: "Built-in effects", Name: "tremolo", Desc: "the level rising and falling: phase, depth", Example: "// organ through tremolo phase 0.5 depth 0.8\norgan: sin 330 >> mul 0.25"},
	{Group: "Built-in effects", Name: "compressor", Desc: "evens the level out: threshold, slope_above, clamp_time, relax_time; sidechain CHAIN listens to another chain", Example: "// pad through compressor sidechain kick threshold 0.02 slope_above 0.1\nkick: seq 60 60 60 60 >> bd 0.2 >> mul 0.6\npad: saw 110 >> lpf 800.0 1.0 >> mul 0.2"},
	{Group: "Built-in effects", Name: "ring_mod", Desc: "a metallic tone: freq in Hz", Example: "// bell through ring_mod freq 600\nbell: seq 72 _ _ _ >> trisynth 0.01 0.5 >> mul 0.2"},
	{Group: "Built-in effects", Name: "krush", Desc: "a squashed, filtered drive: gain, cutoff in Hz", Example: "// beat through krush gain 5 cutoff 2000\nbeat: seq 60 _ 60 _ >> bd 0.2 >> mul 0.4"},
	{Group: "Built-in effects", Name: "octaver", Desc: "adds octaves below the sound", Example: "// lead through octaver\nlead: seq 72 _ 74 _ >> squsynth 0.01 0.15 >> mul 0.15"},
	{Group: "Built-in effects", Name: "gverb", Desc: "a large hall: room size in metres, release (beats), damp", Example: "// pad through gverb room 20 release 3 mix 0.4\npad: seq 60 _ _ _ 67 _ _ _ >> trisynth 0.01 0.3 >> mul 0.25"},
	{Group: "Built-in effects", Name: "bpf", Desc: "keeps a band around centre (Hz); res narrows it", Example: "// noise through bpf centre 1200 res 0.8\nnoise: noise 3 >> mul 0.3"},
	{Group: "Built-in effects", Name: "band_eq", Desc: "turns a band up or down: freq in Hz, db, res", Example: "// pad through band_eq freq 800 db 6\npad: saw 110 >> lpf 2000.0 1.0 >> mul 0.12"},
	{Group: "Built-in effects", Name: "eq", Desc: "five bands: low_shelf, low, mid, high, high_shelf (-1 to 1), each at its _freq in Hz", Example: "// mix through eq low 0.4 mid -0.3 mid_freq 1000\nmix: saw 110 >> mul 0.12"},
	{Group: "Built-in effects", Name: "panslicer", Desc: "chops the sound from side to side in time: phase", Example: "// keys through panslicer phase 0.25\nkeys: saw 220 >> lpf 1500.0 1.0 >> mul 0.12"},
	{Group: "Built-in effects", Name: "tanh", Desc: "soft, warm clipping: krunch", Example: "// bass through tanh krunch 8\nbass: seq 36 _ 36 _ >> sawsynth 0.01 0.3 >> mul 0.3"},
	{Group: "Built-in effects", Name: "vowel", Desc: "a voice's formants on any sound: vowel_sound 1 to 5 (a e i o u), voice 0 to 4 (soprano, alto, counter-tenor, tenor, bass)", Example: "// pad through vowel vowel_sound 3\npad: saw 110 >> mul 0.2"},
	{Group: "Built-in effects", Name: "whammy", Desc: "a rough, quick pitch shifter: transpose in semitones", Example: "// lead through whammy transpose 12\nlead: seq 60 _ 64 _ >> squsynth 0.01 0.2 >> mul 0.15"},
	{Group: "Built-in effects", Name: "autotuner", Desc: "pulls the pitch to note (a MIDI note, as in a seq)", Example: "// voice through autotuner note 60\nvoice: saw 255 >> lpf 1500.0 1.0 >> mul 0.15"},
	{Group: "Built-in effects", Name: "normaliser", Desc: "brings the sound to level (0 to 1)", Example: "// quiet through normaliser level 0.5\nquiet: sin 330 >> mul 0.05"},
	{Group: "Built-in effects", Name: "pitch_shift", Desc: "moves the pitch: pitch in semitones", Example: "// voice through pitch_shift pitch 7\nvoice: seq 60 _ 62 _ >> trisynth 0.01 0.3 >> mul 0.2"},
	{Group: "Buses and ducking", Name: "bus", Desc: "an effect chains share, on a track of its own: // bus NAME EFFECT [options], or // bus NAME through PLUG-IN", Example: "// bus space reverb room 0.9\n// keys sends 0.4 to space\n// beat sends 0.2 to space\nkeys: seq 60 _ 67 _ _ _ 64 _ >> trisynth 0.01 0.3 >> mul 0.25\nbeat: seq 60 _ _ 60 >> bd 0.2 >> mul 0.4"},
	{Group: "Buses and ducking", Name: "sends", Desc: "// CHAIN sends LEVEL to BUS: a share of the chain's sound, as its fader leaves it, goes to the bus", Example: "// bus hall reverb room 1\n// lead sends 0.5 to hall\nlead: seq 72 _ _ 76 _ _ 79 _ >> squsynth 0.005 0.1 >> mul 0.15"},
	{Group: "Buses and ducking", Name: "ducks", Desc: "// CHAIN ducks under OTHER [amount] [release SECONDS]: turned down each time the other plays", Example: "// pad ducks under kick 0.8 release 0.3\nkick: seq 60 60 60 60 >> bd 0.2 >> mul 0.6\npad: saw 110 >> lpf 900.0 1.0 >> mul 0.2"},
}

// Sounds are Glicol's nodes and comment lines, each with an example.
func (asLang) Sounds() []songmodel.Sound { return sounds }

// sampleChain is a chain name for a sample's example: Glicol's names are
// lower case letters, digits and _.
func sampleChain(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9' && b.Len() > 0, r == '_' && b.Len() > 0:
			b.WriteRune(r)
		case b.Len() > 0:
			b.WriteRune('_')
		}
	}
	if b.Len() == 0 {
		return "sample"
	}
	return b.String()
}

// SampleExample is a chain that plays the sample called name.
func (asLang) SampleExample(name string) string {
	return sampleChain(name) + ": seq 60 _ _ _ >> sp \\" + name + " >> mul 0.8"
}

// AliasExample is a chain that plays a sample by a name Glicol's set
// lacks and the program reads as another.
func (asLang) AliasExample(name string) string {
	return sampleChain("glicol_"+name) + ": seq 60 _ _ _ >> sp \\" + name + " >> mul 0.8"
}

// InstrumentExample is a chain that plays the installed instrument called
// name; drums has it play General MIDI's kick, hat and snare.
func (asLang) InstrumentExample(name string, drums bool) string {
	notes := "seq 48 _ 55 _ 60 _ 64 _ >> sawsynth 0.01 0.5"
	if drums {
		notes = "seq 36 42 38 42 >> sawsynth 0.001 0.2"
	}
	return "// " + sampleChain(name) + " plays sfz " + name + "\n" + sampleChain(name) + ": " + notes + " >> mul 0.5"
}

// BuiltinExample is a chain that plays one of the program's built-in
// instruments: "voice", "voice choir", "tone" or "tone bell".
func (asLang) BuiltinExample(name string) string {
	switch name {
	case "voice":
		return "// lead plays voice ah oh ee\nlead: seq 62 _ 65 _ 67 _ _ _ >> sawsynth 0.05 0.5 >> mul 0.5"
	case "voice choir":
		return "// pad plays voice choir oo\npad: speed 0.25 >> seq 50 46 48 45 >> sawsynth 0.3 2.6 >> mul 0.5"
	case "tone":
		return "// bass plays tone sine attack 5\n// bass len 0.9\nbass: seq 36 _ 36 43 >> sawsynth 0.01 0.3 >> mul 0.5"
	case "tone bell":
		return "// lead plays tone bell decay 1200\nlead: seq 72 _ 75 _ 79 _ _ _ >> sawsynth 0.01 0.5 >> mul 0.5"
	}
	return ""
}

// FirstSet is the set a new editor opens with.
func (asLang) FirstSet() string { return firstSet }

const firstSet = `// susynth: Glicol code, running in Glicol's own engine.
// Alt+Enter runs everything: a change is heard from the next bar.
// ^G stops. ^Q quits. Alt+m opens the pages.
// Each chain with a plain name is a track. A chain whose name starts
// with ~ is not heard by itself: other chains use it.
// bpm 120

kick: seq 60 60 60 60 >> bd 0.3 >> mul 0.5

hat: seq _60 _60 _60 _~h~h >> hh 0.03 >> mul 0.3
~h: choose 60

bass: seq 36 _ _36 _ 39 _ _34 _ >> sawsynth 0.01 0.2
  >> lpf ~sweep 1.0 >> mul 0.3
~sweep: sin 0.2 >> mul 300 >> add 600

// lead: edit the notes and press Alt+Enter again while it plays
lead: seq 72 _75 79 _72 >> squsynth 0.005 0.15
  >> mul 0.12 >> plate 0.2
`

// Example is Glicol's own code for the places where the program explains
// itself (lang.Exampler).
func (asLang) Example(kind, name string) string {
	switch kind {
	case lang.ExamplePart:
		return "bass: seq 36 _ 39 43 >> sawsynth 0.01 0.3"
	case lang.ExampleSample:
		return "loop: seq 60 >> sp \\" + name
	case lang.ExampleSampleWord:
		return "sp \\" + name
	case lang.ExampleSlices:
		return "chop: seq 60 61 62 63 >> sp \\" + name
	case lang.ExampleGuideSet:
		return guideSet
	case lang.ExampleGuideTraps:
		return guideTraps
	}
	return ""
}

// guideSet and guideTraps are what the guide to making a song says that
// is Glicol's.
const (
	guideSet = `  kick: seq 60 60 60 60 >> bd 0.2 >> mul 0.6
  bass: seq 33 _ 45 33 >> sawsynth 0.005 0.15 >> mul 0.4

  The synth after seq is what a chain sounds like with no instrument, and its
  attack and decay are how long a note is held on an instrument.
`
	guideTraps = `  - Glicol's seq plays one note at a time: a chord is a chain for each note
    (susynth chords writes them).
  - A seq's steps fill one bar. A phrase of 4 bars is speed 0.25 >> seq with 4 bars
    of steps; keep step counts to 4, 8, 16, 32 a bar so parts stay together.
`
)
