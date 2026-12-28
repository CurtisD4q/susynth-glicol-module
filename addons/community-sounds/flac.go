package main

import (
	"crypto/md5"
	"encoding/binary"
	"slices"
	"unicode/utf8"
)

// A small FLAC encoder, for 16-bit sound: blocks of 4096
// samples, each channel by itself, by the fixed predictor and the Rice
// parameters that take the fewest bits. What it writes is lossless, and is
// settled by the samples alone. The format is RFC 9639.

const block = 4096

type bitWriter struct {
	b    []byte
	acc  uint64
	have uint
}

func (w *bitWriter) put(v uint64, n uint) {
	for n > 32 {
		n -= 32
		w.put(v>>n&(1<<32-1), 32)
	}
	w.acc = w.acc<<n | v&(1<<n-1)
	w.have += n
	for w.have >= 8 {
		w.have -= 8
		w.b = append(w.b, byte(w.acc>>w.have))
	}
}

func (w *bitWriter) pad() {
	if w.have > 0 {
		w.put(0, 8-w.have)
	}
}

func encodeFLAC(ch [][]int16, rate int) []byte {
	n := len(ch[0])
	sum := md5.New()
	raw := make([]byte, 0, n*len(ch)*2)
	for i := range n {
		for _, x := range ch {
			raw = binary.LittleEndian.AppendUint16(raw, uint16(x[i]))
		}
	}
	sum.Write(raw)

	w := &bitWriter{b: []byte("fLaC")}
	w.put(1, 1) // the last block of notes: only the one that has to be there
	w.put(0, 7)
	w.put(34, 24)
	w.put(block, 16)
	w.put(block, 16)
	w.put(0, 24) // frame sizes: not said
	w.put(0, 24)
	w.put(uint64(rate), 20)
	w.put(uint64(len(ch)-1), 3)
	w.put(16-1, 5)
	w.put(uint64(n), 36)
	w.b = append(w.b, sum.Sum(nil)...)

	for f, at := 0, 0; at < n; f, at = f+1, at+block {
		size := min(block, n-at)
		start := len(w.b)
		w.put(0b11111111111110, 14)
		w.put(0, 2)
		w.put(7, 4) // the block size follows, 16 bits
		w.put(uint64(max(slices.Index(blockRates[:12], rate), 0)), 4)
		w.put(uint64(len(ch)-1), 4)
		w.put(4, 3) // 16 bits
		w.put(0, 1)
		w.b = utf8.AppendRune(w.b, rune(f)) // the frame's number, written as UTF-8 writes a letter
		w.put(uint64(size-1), 16)
		w.put(uint64(crc(w.b[start:], 8, 0x07)), 8)
		for _, x := range ch {
			w.channel(x[at : at+size])
		}
		w.pad()
		w.put(uint64(crc(w.b[start:], 16, 0x8005)), 16)
	}
	return w.b
}

// channel writes one block of one channel.
func (w *bitWriter) channel(x []int16) {
	still := true
	for _, v := range x {
		still = still && v == x[0]
	}
	if still {
		w.put(0, 8)
		w.put(uint64(uint16(x[0])), 16)
		return
	}
	// the differences of the samples, of their differences, …
	res := make([]int64, len(x))
	for i, v := range x {
		res[i] = int64(v)
	}
	order, best, bestCost := 0, []int64(nil), 1<<62
	for o := 0; o <= 4 && o < len(x); o++ {
		if o > 0 {
			for i := len(res) - 1; i >= o; i-- {
				res[i] -= res[i-1]
			}
		}
		if _, cost := partitions(res[o:], o, len(x)); cost+16*o < bestCost {
			order, best, bestCost = o, append([]int64(nil), res[o:]...), cost+16*o
		}
	}
	if bestCost >= 16*len(x) { // no shorter than the samples as they are
		w.put(1<<1, 8)
		for _, v := range x {
			w.put(uint64(uint16(v)), 16)
		}
		return
	}
	w.put(uint64(8|order)<<1, 8)
	for _, v := range x[:order] {
		w.put(uint64(uint16(v)), 16)
	}
	p, _ := partitions(best, order, len(x))
	w.put(0, 2)
	w.put(uint64(p), 4)
	for i, at := 0, 0; i < 1<<p; i++ {
		size := len(x) >> p
		if i == 0 {
			size -= order
		}
		part := best[at : at+size]
		at += size
		k, _ := rice(part)
		w.put(uint64(k), 4)
		for _, v := range part {
			u := fold(v)
			for q := u >> k; ; q -= 32 {
				if q < 32 {
					w.put(1, uint(q)+1)
					break
				}
				w.put(0, 32)
			}
			w.put(u, uint(k))
		}
	}
}

// partitions is in how many parts (1<<p) to write the residue, and its bits.
func partitions(res []int64, order, size int) (p, cost int) {
	cost = 1 << 62
	for q := 0; q <= 6 && size%(1<<q) == 0 && size>>q > order; q++ {
		sum := 0
		for i, at := 0, 0; i < 1<<q; i++ {
			n := size >> q
			if i == 0 {
				n -= order
			}
			_, c := rice(res[at : at+n])
			sum += 4 + c
			at += n
		}
		if sum < cost {
			p, cost = q, sum
		}
	}
	return p, cost
}

// rice is the parameter that writes v in the fewest bits, and how many.
func rice(v []int64) (k, cost int) {
	cost = 1 << 62
	for j := range 15 {
		sum := len(v) * (j + 1)
		for _, r := range v {
			sum += int(fold(r) >> j)
		}
		if sum < cost {
			k, cost = j, sum
		}
	}
	return k, cost
}

func fold(v int64) uint64 { return uint64(v<<1 ^ v>>63) }

func crc(b []byte, width uint, poly uint32) uint32 {
	var c uint32
	for _, v := range b {
		c ^= uint32(v) << (width - 8)
		for range 8 {
			c <<= 1
			if c>>width&1 == 1 {
				c ^= poly
			}
		}
		c &= 1<<width - 1
	}
	return c
}
