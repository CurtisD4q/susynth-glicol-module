package main

import (
	"bytes"
	"crypto/md5"
	"errors"
	"fmt"
)

// A small FLAC reader, for the files in from/: what it gives is held to the
// MD5 the file has of its own sound, so a mistake here is not silent.

var errFLAC = errors.New("a FLAC file that is broken or uses what this does not read")

type bitReader struct {
	b   []byte
	at  int // in bits
	bad bool
}

func (r *bitReader) get(n int) uint64 {
	if r.at+n > len(r.b)*8 {
		r.bad = true
		return 0
	}
	var v uint64
	for n > 0 {
		have := 8 - r.at&7
		take := min(have, n)
		v = v<<take | uint64(r.b[r.at>>3])>>(have-take)&(1<<take-1)
		r.at += take
		n -= take
	}
	return v
}

func (r *bitReader) signed(n int) int64 {
	if n == 0 {
		return 0
	}
	return int64(r.get(n)<<(64-n)) >> (64 - n)
}

// zeros counts the 0 bits before the next 1, and passes over it.
func (r *bitReader) zeros() int {
	n := 0
	for !r.bad && r.get(1) == 0 {
		n++
	}
	return n
}

// blockRates are the samples a second a block of a FLAC file can name by a
// number of four bits. 0 is for what the file's head says.
var blockRates = [16]int{0, 88200, 176400, 192000, 8000, 16000, 22050, 24000, 32000, 44100, 48000, 96000}

// decodeFLAC is the file's sound, its samples as they are, with their bits
// and rate.
func decodeFLAC(b []byte) (ch [][]int64, depth, rate int, err error) {
	r := &bitReader{b: b, at: 32}
	var sum []byte
	for last := false; !last; {
		last = r.get(1) == 1
		kind, size := r.get(7), int(r.get(24))
		if r.bad || r.at/8+size > len(b) {
			return nil, 0, 0, errFLAC
		}
		next := r.at + size*8
		if kind == 0 {
			r.at += 80
			rate = int(r.get(20))
			ch = make([][]int64, r.get(3)+1)
			depth = int(r.get(5)) + 1
			r.at += 36
			sum = b[r.at/8 : r.at/8+16]
		}
		r.at = next
	}
	if ch == nil {
		return nil, 0, 0, errFLAC
	}
	for r.at/8 < len(b) {
		if r.get(14) != 0b11111111111110 {
			return nil, 0, 0, errFLAC
		}
		r.at += 2
		sizeCode, rateCode, how := r.get(4), r.get(4), int(r.get(4))
		r.at += 4
		for n := r.get(8); n >= 0xC0; n = n << 1 & 0xFF { // the frame's number
			r.at += 8
		}
		size := 0
		switch {
		case sizeCode == 1:
			size = 192
		case sizeCode >= 2 && sizeCode <= 5:
			size = 576 << (sizeCode - 2)
		case sizeCode == 6:
			size = int(r.get(8)) + 1
		case sizeCode == 7:
			size = int(r.get(16)) + 1
		case sizeCode >= 8:
			size = 256 << (sizeCode - 8)
		}
		said := rate // a block says its rate too, or that it is the head's (0)
		switch rateCode {
		case 0:
		case 12:
			said = 1000 * int(r.get(8))
		case 13:
			said = int(r.get(16))
		case 14:
			said = 10 * int(r.get(16))
		default:
			said = blockRates[rateCode]
		}
		if said != rate {
			return nil, 0, 0, fmt.Errorf("its head says %d samples a second, and a block says %d", rate, said)
		}
		r.at += 8 // the header's sum
		part := make([][]int64, len(ch))
		for c := range part {
			d := depth
			if how == 8 && c == 1 || how == 9 && c == 0 || how == 10 && c == 1 {
				d++ // the difference of the two channels takes one more bit
			}
			if part[c] = r.channel(size, d); part[c] == nil {
				return nil, 0, 0, errFLAC
			}
		}
		if how >= 8 {
			if len(part) != 2 || how > 10 {
				return nil, 0, 0, errFLAC
			}
			for i, x := range part[0] {
				y := part[1][i]
				switch how {
				case 8:
					y = x - y
				case 9:
					x += y
				case 10:
					x = x<<1 | y&1
					x, y = (x+y)>>1, (x-y)>>1
				}
				part[0][i], part[1][i] = x, y
			}
		}
		r.at = (r.at+7)/8*8 + 16 // and the frame's
		if r.bad {
			return nil, 0, 0, errFLAC
		}
		for c := range ch {
			ch[c] = append(ch[c], part[c]...)
		}
	}
	raw := make([]byte, 0, len(ch[0])*len(ch)*3)
	for i := range ch[0] {
		for _, x := range ch {
			for s := 0; s < depth; s += 8 {
				raw = append(raw, byte(x[i]>>s))
			}
		}
	}
	if got := md5.Sum(raw); !bytes.Equal(got[:], sum) {
		return nil, 0, 0, fmt.Errorf("its sound is %x, and the file says %x", got, sum)
	}
	return ch, depth, rate, nil
}

// channel reads one block of one channel, or gives nil.
func (r *bitReader) channel(size, depth int) []int64 {
	r.get(1)
	kind := int(r.get(6))
	waste := 0
	if r.get(1) == 1 {
		waste = r.zeros() + 1
		depth -= waste
	}
	x := make([]int64, size)
	order, shift := 0, 0
	var by []int64 // what each of the last samples counts for
	switch {
	case kind == 0:
		v := r.signed(depth)
		for i := range x {
			x[i] = v << waste
		}
		return x
	case kind == 1:
		for i := range x {
			x[i] = r.signed(depth) << waste
		}
		return x
	case kind >= 8 && kind <= 12:
		order = kind - 8
		by = [][]int64{{}, {1}, {2, -1}, {3, -3, 1}, {4, -6, 4, -1}}[order]
	case kind >= 32:
		order = kind - 31
	default:
		return nil
	}
	if order > size {
		return nil
	}
	for i := range order {
		x[i] = r.signed(depth)
	}
	if kind >= 32 {
		n := int(r.get(4)) + 1
		shift = int(r.signed(5))
		for range order {
			by = append(by, r.signed(n))
		}
	}
	bits := 4 + int(r.get(2))
	parts := 1 << r.get(4)
	if bits > 5 || shift < 0 || size%parts != 0 || size/parts < order {
		return nil
	}
	at := order
	for p := range parts {
		k := int(r.get(bits))
		plain := k == 1<<bits-1
		if plain {
			k = int(r.get(5))
		}
		for ; at < (p+1)*(size/parts); at++ {
			if r.bad {
				return nil
			}
			if plain {
				x[at] = r.signed(k)
				continue
			}
			u := uint64(r.zeros())<<k | r.get(k)
			x[at] = int64(u>>1) ^ -int64(u&1)
		}
	}
	for i := order; i < size; i++ {
		var sum int64
		for j, c := range by {
			sum += c * x[i-1-j]
		}
		x[i] += sum >> shift
	}
	for i := range x {
		x[i] <<= waste
	}
	return x
}
