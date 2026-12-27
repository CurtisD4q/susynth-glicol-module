// Builds ../samples.zip, the samples the module brings, from the files in
// from/, by the table samples.tsv, and writes the same table for people to
// read, ../SAMPLES.md:
//
//	go run .          (build.sh runs it)
//
// Each row of the table names one sample: the file it is made from, whose
// that is, its licence, and what is done to it. Nothing gets into the
// archive that has no row, and a row without a licence, its words or a link
// is refused (table.go). samples_test.go checks the archive that is here.
//
// It is the same file every time: the files in order of name, stored as
// they are, with one fixed date (1 January 1980), and every sum here kept
// from being joined with the one after it, which some processors do and
// others do not (that is what float64(…) round a product says to Go).
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// rate is the sample rate of every sample in the archive.
const rate = 44100

func main() {
	if err := run("."); err != nil {
		fmt.Fprintln(os.Stderr, "samples:", err)
		os.Exit(1)
	}
}

func run(dir string) error {
	rows, err := readTable(filepath.Join(dir, "samples.tsv"))
	if err != nil {
		return err
	}
	archive, err := build(dir, rows)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "..", "samples.zip"), archive, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "..", "SAMPLES.md"), []byte(page(rows)), 0o644); err != nil {
		return err
	}
	fmt.Printf("samples.zip: %d samples, %d bytes, sha256 %x\n", len(rows), len(archive), sha256.Sum256(archive))
	return nil
}

// build is the archive the rows make.
func build(dir string, rows []row) ([]byte, error) {
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, r := range rows {
		b, err := make1(dir, r)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", r.Name, err)
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: r.Name + ".flac", Method: zip.Store, ModifiedDate: 1<<5 | 1})
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(b); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// make1 is one sample, as a FLAC file.
func make1(dir string, r row) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(dir, "from", filepath.FromSlash(r.From)))
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != r.SHA256 {
		return nil, fmt.Errorf("%s is not the file the table means: its SHA-256 is %x", r.From, sum)
	}
	s, err := decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", r.From, err)
	}
	if r.Mono && len(s.ch) > 1 {
		s.ch = [][]float64{mix(s.ch)}
	}
	n := int(math.Round(float64(r.Seconds * rate)))
	fade := int(math.Round(float64(r.Fade * rate)))
	pcm := make([][]int16, len(s.ch))
	for c, x := range s.ch {
		y := resample(x, float64(r.Start*float64(s.rate)), float64(r.Speed*float64(s.rate))/rate, n)
		if r.Start > 0 { // 1 ms in, so that a cut makes no click
			for i := range min(rate/1000, n) {
				y[i] = float64(y[i]*float64(i)) / (rate / 1000)
			}
		}
		for i := max(0, n-fade); i < n; i++ {
			g := float64(n-1-i) / float64(fade)
			y[i] = float64(y[i] * float64(g*g))
		}
		pcm[c] = make([]int16, n)
		for i, v := range y {
			v = math.RoundToEven(float64(float64(v*r.Gain) * 32768))
			if v > 32767 || v < -32768 {
				return nil, errors.New("too loud: it would be cut off at the top; give it less level")
			}
			pcm[c][i] = int16(v)
		}
	}
	return encodeFLAC(pcm, rate), nil
}

// sound is a decoded file: -1 to 1, a slice for each channel.
type sound struct {
	rate int
	ch   [][]float64
}

func decode(b []byte) (sound, error) {
	if bytes.HasPrefix(b, []byte("fLaC")) {
		ch, depth, rate, err := decodeFLAC(b)
		if err != nil {
			return sound{}, err
		}
		s := sound{rate: rate}
		for _, x := range ch {
			y := make([]float64, len(x))
			for i, v := range x {
				y[i] = float64(v) / float64(int64(1)<<(depth-1))
			}
			s.ch = append(s.ch, y)
		}
		return s, nil
	}
	return decodeWAV(b)
}

// decodeWAV reads the WAV files that are here: 16 or 24 bit, or 32-bit
// floating point.
func decodeWAV(b []byte) (sound, error) {
	if len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		return sound{}, errors.New("neither a FLAC nor a WAV file")
	}
	var s sound
	var format, channels, bits int
	for at := 12; at+8 <= len(b); {
		id, size := string(b[at:at+4]), int(binary.LittleEndian.Uint32(b[at+4:]))
		at += 8
		end := min(at+size, len(b))
		d := b[at:end]
		switch id {
		case "fmt ":
			if len(d) < 16 {
				return s, errors.New("a WAV file with a short fmt chunk")
			}
			format, channels = int(binary.LittleEndian.Uint16(d)), int(binary.LittleEndian.Uint16(d[2:]))
			s.rate, bits = int(binary.LittleEndian.Uint32(d[4:])), int(binary.LittleEndian.Uint16(d[14:]))
			if format == 0xFFFE && len(d) >= 26 { // WAVE_FORMAT_EXTENSIBLE
				format = int(binary.LittleEndian.Uint16(d[24:]))
			}
		case "data":
			var one func([]byte) float64
			switch {
			case format == 1 && bits == 16:
				one = func(p []byte) float64 { return float64(int16(binary.LittleEndian.Uint16(p))) / (1 << 15) }
			case format == 1 && bits == 24:
				one = func(p []byte) float64 {
					return float64(int32(uint32(p[0])<<8|uint32(p[1])<<16|uint32(p[2])<<24)>>8) / (1 << 23)
				}
			case format == 3 && bits == 32:
				one = func(p []byte) float64 { return float64(math.Float32frombits(binary.LittleEndian.Uint32(p))) }
			default:
				return s, fmt.Errorf("a WAV file of format %d, %d bits, is not one this reads", format, bits)
			}
			step := bits / 8
			frames := len(d) / max(1, step*channels)
			s.ch = make([][]float64, channels)
			for c := range s.ch {
				s.ch[c] = make([]float64, frames)
				for i := range frames {
					s.ch[c][i] = one(d[(i*channels+c)*step:])
				}
			}
			return s, nil
		}
		at = end + size&1
	}
	return s, errors.New("a WAV file with no sound in it")
}

// mix is the mean of the channels.
func mix(ch [][]float64) []float64 {
	out := make([]float64, len(ch[0]))
	for i := range out {
		sum := 0.0
		for _, x := range ch {
			sum += x[i]
		}
		out[i] = sum / float64(len(ch))
	}
	return out
}

// resample is n samples of x, from sample at on, step samples of x for each
// of its own: a sinc, 32 zero crossings each way under a Blackman window,
// and lower where step is above 1, so that nothing folds back.
func resample(x []float64, at, step float64, n int) []float64 {
	out := make([]float64, n)
	if step == 1 { // nothing to work out: its own samples
		copy(out, x[min(len(x), int(math.Round(at))):])
		return out
	}
	const zeros = 32
	cut := math.Min(1, 1/step)
	reach := float64(zeros) / cut
	for i := range out {
		p := at + float64(float64(i)*step)
		sum := 0.0
		for j := max(0, int(math.Ceil(p-reach))); j < len(x) && float64(j) <= p+reach; j++ {
			d := float64(j) - p
			w := 0.42 + float64(0.5*math.Cos(math.Pi*d/reach)) + float64(0.08*math.Cos(2*math.Pi*d/reach))
			k := cut
			if d != 0 {
				a := float64(math.Pi * d)
				k = math.Sin(float64(a*cut)) / a
			}
			sum += float64(float64(x[j]*k) * w)
		}
		out[i] = sum
	}
	return out
}
