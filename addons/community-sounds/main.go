// Makes sounds/, the samples of this pack, from the files in from/, by the
// table samples.tsv, and writes README.md, which lists them for people:
//
//	go run .
//
// Each row of the table names one sample: the file it is made from, whose
// that is, and its licence. A row without a licence, its words or a link is
// refused (table.go), and samples_test.go holds what is here to the table.
//
// It is the same files every time: every sum here is kept from being joined
// with the one after it, which some processors do and others do not (that is
// what float64(…) round a product says to Go).
package main

import (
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

// top is how loud the loudest moment of every sample is: 1 dB below the most
// a file can hold.
const top = 0.89125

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
	files, page, err := build(dir, rows)
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "sounds")
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.Mkdir(out, 0o755); err != nil {
		return err
	}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(out, name), b, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(page), 0o644)
}

// build is the files the rows make, by name, and the page about them.
func build(dir string, rows []row) (map[string][]byte, string, error) {
	files, did := map[string][]byte{}, make([]made, len(rows))
	for i, r := range rows {
		b, m, err := make1(dir, r)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", r.Name, err)
		}
		files[r.Name+".flac"], did[i] = b, m
	}
	return files, page(rows, did), nil
}

// made is what a sample came to: how long it is, and what its level was
// multiplied by.
type made struct{ seconds, gain float64 }

// make1 is one sample, as a FLAC file of 16 bits at the rate the maker's file
// has. The sound is the maker's from the row's start to its end, at another
// level: nothing else is done to it.
func make1(dir string, r row) ([]byte, made, error) {
	b, err := os.ReadFile(filepath.Join(dir, "from", filepath.FromSlash(r.From)))
	if err != nil {
		return nil, made{}, err
	}
	if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != r.SHA256 {
		return nil, made{}, fmt.Errorf("%s is not the file the table means: its SHA-256 is %x", r.From, sum)
	}
	s, err := decode(b)
	if err != nil {
		return nil, made{}, fmt.Errorf("%s: %w", r.From, err)
	}
	from := int(math.Round(float64(r.Start * float64(s.rate))))
	if from >= len(s.ch[0]) {
		return nil, made{}, errors.New("it starts after its end")
	}
	most := 0.0
	for c := range s.ch {
		y := s.ch[c][from:]
		if from > 0 { // 1 ms in, so that the cut makes no click
			for i := range min(s.rate/1000, len(y)) {
				y[i] = float64(y[i]*float64(i)) / float64(s.rate/1000)
			}
		}
		for _, v := range y {
			most = max(most, math.Abs(v))
		}
		s.ch[c] = y
	}
	if most == 0 {
		return nil, made{}, errors.New("there is no sound in it")
	}
	gain := top / most
	pcm := make([][]int16, len(s.ch))
	for c, y := range s.ch {
		pcm[c] = make([]int16, len(y))
		for i, v := range y {
			pcm[c][i] = int16(math.RoundToEven(float64(float64(v*gain) * 32768)))
		}
	}
	return encodeFLAC(pcm, s.rate), made{float64(len(pcm[0])) / float64(s.rate), gain}, nil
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
