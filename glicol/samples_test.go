package glicol

import (
	"encoding/json"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/CurtisD4q/susynth/kit/lang"
)

// The module brings no samples: glicol.org's come from Dirt-Samples, which
// states no licence for them, and no other sound stands in for one. What is
// in addons/ is by others, and is not given out with the module.
func TestTheModuleBringsNoSamples(t *testing.T) {
	b, err := os.ReadFile("../module.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Files map[string]struct{ Name string }
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if len(m.Files) == 0 {
		t.Fatal("module.json names no files")
	}
	for role, f := range m.Files {
		if role == "samples" || !strings.HasSuffix(f.Name, ".wasm") {
			t.Errorf("module.json gives %s as its %s", f.Name, role)
		}
	}
	pack, err := os.ReadFile("../pack.sh")
	if err != nil {
		t.Fatal(err)
	}
	for l := range strings.Lines(string(pack)) {
		if !strings.HasPrefix(l, "#") && strings.Contains(l, "addons") {
			t.Errorf("pack.sh packs an add-on: %s", l)
		}
	}
}

// So no set that comes with it may name one: it would be silent there.
func TestNoSetHereNamesASample(t *testing.T) {
	sets := 0
	for _, dir := range []fs.FS{presetFiles, starterFiles} {
		err := fs.WalkDir(dir, ".", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(dir, path)
			if err != nil {
				return err
			}
			sets++
			if s := Parse(string(b)); len(s.SampleNames) != 0 {
				t.Errorf("%s names %v", path, s.SampleNames)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if sets < 23 {
		t.Errorf("%d sets were read", sets)
	}
	if s := Parse("a: seq 60 >> sp \\808bd\n"); len(s.SampleNames) != 1 {
		t.Errorf("a set that names one: %v", s.SampleNames)
	}
	var l asLang
	if g := l.Example(lang.ExampleGuideSet, ""); strings.Contains(g, "sp \\") {
		t.Errorf("the guide's set names a sample:\n%s", g)
	}
}
