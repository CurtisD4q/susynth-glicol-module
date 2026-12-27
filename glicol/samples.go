package glicol

// noLongerHere are the samples glicol.org has that the module does not:
// each had no stated licence, and no sound of its kind was found that has
// one. SAMPLES.md says where the others are from.
var noLongerHere = map[string]string{
	"latibro": "what it was is not known, so nothing could be put in its place",
}

// sampleMistakes are the samples the set names that the module has no more.
// It cannot see the person's own samples, so it says how to have one.
func (s *Set) sampleMistakes() []Mistake {
	var out []Mistake
	for _, u := range s.Samples {
		if why, ok := noLongerHere[u.Name]; ok {
			out = append(out, Mistake{u.Line, "\\" + u.Name + " is one of glicol.org's samples that the Glicol module no longer has: it had no stated licence, and " + why + ". A folder called " + u.Name + " among your own samples is played for it"})
		}
	}
	return out
}
