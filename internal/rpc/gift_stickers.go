package rpc

import (
	"encoding/binary"
	"sync"
)

type giftIconSpec struct {
	shape string
	r0    byte
	g0    byte
	b0    byte
	r1    byte
	g1    byte
	b1    byte
}

var giftIconSpecs = map[int64]giftIconSpec{
	5001: {shape: "cake", r0: 0, g0: 0, b0: 0, r1: 245, g1: 158, b1: 11},    // Delicious Cake (amber/gold)
	5002: {shape: "star", r0: 0, g0: 0, b0: 0, r1: 34, g1: 197, b1: 94},     // Green Star (emerald)
	5003: {shape: "diamond", r0: 0, g0: 0, b0: 0, r1: 59, g1: 130, b1: 246}, // Blue Diamond (sapphire)
	5004: {shape: "heart", r0: 0, g0: 0, b0: 0, r1: 239, g1: 68, b1: 68},    // Red Heart (crimson)
	5005: {shape: "bear", r0: 0, g0: 0, b0: 0, r1: 217, g1: 119, b1: 6},     // Teddy Bear (warm brown)
	5006: {shape: "rose", r0: 0, g0: 0, b0: 0, r1: 225, g1: 29, b1: 72},     // Ruby Rose (rose)
	5007: {shape: "trophy", r0: 0, g0: 0, b0: 0, r1: 234, g1: 179, b1: 8},   // Golden Trophy (gold)
	5008: {shape: "crown", r0: 0, g0: 0, b0: 0, r1: 168, g1: 85, b1: 247},  // Cosmic Crown (purple)
}

var giftStickerCache sync.Map

// starGiftStickerBytes returns valid 64x64 lossless RGBA WebP bytes for a Star Gift document ID.
func starGiftStickerBytes(docID int64) []byte {
	if docID < 9000000 {
		return nil
	}
	if cached, ok := giftStickerCache.Load(docID); ok {
		return cached.([]byte)
	}
	giftID := docID - 9000000
	spec, ok := giftIconSpecs[giftID]
	if !ok {
		pal := [][3]byte{
			{59, 130, 246},
			{236, 72, 153},
			{16, 185, 129},
			{245, 158, 11},
			{139, 92, 246},
		}
		shapes := []string{"star", "diamond", "heart", "cake", "crown"}
		idx := int(giftID)
		if idx < 0 {
			idx = -idx
		}
		c := pal[idx%len(pal)]
		spec = giftIconSpec{shape: shapes[idx%len(shapes)], r1: c[0], g1: c[1], b1: c[2]}
	}
	data := buildVP8LStickerWebP(64, 64, spec)
	giftStickerCache.Store(docID, data)
	return data
}

type vp8lBitWriter struct {
	buf []byte
	cur uint32
	bit uint
}

func (bw *vp8lBitWriter) writeBits(val uint32, n uint) {
	bw.cur |= (val & ((1 << n) - 1)) << bw.bit
	bw.bit += n
	for bw.bit >= 8 {
		bw.buf = append(bw.buf, byte(bw.cur&0xff))
		bw.cur >>= 8
		bw.bit -= 8
	}
}

func (bw *vp8lBitWriter) finish() []byte {
	if bw.bit > 0 {
		bw.buf = append(bw.buf, byte(bw.cur&0xff))
		bw.cur = 0
		bw.bit = 0
	}
	return bw.buf
}

func writeSimple2SymbolCode(bw *vp8lBitWriter, sym0, sym1 byte) bool {
	if sym0 == sym1 {
		bw.writeBits(1, 1)         // simple_code
		bw.writeBits(0, 1)         // 1 symbol
		bw.writeBits(1, 1)         // is_first_8bits = 1
		bw.writeBits(uint32(sym0), 8)
		return false
	}
	bw.writeBits(1, 1) // simple_code
	bw.writeBits(1, 1) // 2 symbols
	bw.writeBits(1, 1) // is_first_8bits = 1
	bw.writeBits(uint32(sym0), 8)
	bw.writeBits(uint32(sym1), 8)
	return true
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func pixelInShape(shape string, x, y, w, h int) (opaque bool, highlight bool) {
	cx := x - w/2
	cy := y - h/2
	ax := iabs(cx)
	ay := iabs(cy)
	switch shape {
	case "diamond":
		d := ax*3 + ay*2
		if y >= 10 && y <= 53 && d <= 68 {
			return true, (y < 28 && cx < 0) || d > 60
		}
	case "heart":
		// Symmetric heart silhouette
		nx := float64(cx) / 22.0
		ny := float64(-cy+3) / 22.0
		t := nx*nx + ny*ny - 1.0
		if t*t*t-nx*nx*ny*ny*ny <= 0 {
			return true, cx < -4 && cy < 0
		}
	case "star":
		// 4-point star + outer circle glow
		r2 := cx*cx + cy*cy
		if (ax <= 7 && ay <= 24) || (ay <= 7 && ax <= 24) || (ax+ay <= 19) || r2 <= 14*14 {
			return true, cx+cy < -4
		}
	case "cake":
		// Base tier + top tier + candle
		if (y >= 34 && y <= 52 && ax <= 20) || (y >= 24 && y <= 34 && ax <= 15) || (y >= 13 && y <= 24 && ax <= 2) {
			return true, y == 24 || y == 34 || (y <= 17 && ax <= 2)
		}
	case "bear":
		// Ears + head
		lEar := (cx+13)*(cx+13) + (cy+13)*(cy+13)
		rEar := (cx-13)*(cx-13) + (cy+13)*(cy+13)
		head := cx*cx + (cy-2)*(cy-2)
		if lEar <= 8*8 || rEar <= 8*8 || head <= 19*19 {
			eye := ((cx+6)*(cx+6)+(cy+2)*(cy+2) <= 4) || ((cx-6)*(cx-6)+(cy+2)*(cy+2) <= 4)
			return true, eye || (cy-6 >= 0 && cy-6 <= 5 && ax <= 4)
		}
	case "rose":
		r2 := cx*cx + (cy+6)*(cy+6)
		if r2 <= 15*15 && !(ay < 6 && ax < 4) {
			return true, cx < 0 && cy < -2
		}
		if y >= 32 && y <= 54 && ax <= 2 {
			return true, false
		}
		if y >= 38 && y <= 46 && cx >= 2 && cx <= 13 {
			return true, true
		}
	case "trophy":
		if (y >= 12 && y <= 32 && ax <= 16-(y-12)/3) || (y >= 32 && y <= 44 && ax <= 3) || (y >= 44 && y <= 50 && ax <= 12) {
			return true, cx < -3 && y < 28
		}
	case "crown":
		if y >= 28 && y <= 48 && ax <= 22 {
			return true, y >= 43
		}
		if y >= 16 && y < 28 {
			if (cx >= -22 && cx <= -22+(28-y)/2) || (ax <= (28-y)/2) || (cx <= 22 && cx >= 22-(28-y)/2) {
				return true, y <= 19
			}
		}
	default:
		if cx*cx+cy*cy <= 22*22 {
			return true, cx < -4 && cy < -4
		}
	}
	return false, false
}

// buildVP8LStickerWebP encodes a 64x64 RGBA VP8L lossless WebP using 2-symbol simple codes per channel.
func buildVP8LStickerWebP(w, h int, spec giftIconSpec) []byte {
	var bw vp8lBitWriter
	// VP8L signature byte 0x2f + 32-bit image dimensions/flags header
	bw.buf = append(bw.buf, 0x2f)
	hdr := uint32((w-1)&0x3fff) | (uint32((h-1)&0x3fff) << 14) | (1 << 28) // alpha_is_used=1, version=0
	var hdrBytes [4]byte
	binary.LittleEndian.PutUint32(hdrBytes[:], hdr)
	bw.buf = append(bw.buf, hdrBytes[:]...)

	bw.writeBits(0, 1) // no transforms
	bw.writeBits(0, 1) // no color cache
	bw.writeBits(0, 1) // no meta prefix codes

	// White-ish gleam secondary values vs primary fill: choose distinct non-zero values if needed.
	g0, g1 := spec.g0, spec.g1
	r0, r1 := spec.r0, spec.r1
	b0, b1 := spec.b0, spec.b1
	if g1 == 0 {
		g1 = 220
	}
	if r1 == 0 {
		r1 = 220
	}
	if b1 == 0 {
		b1 = 220
	}

	g2Sym := writeSimple2SymbolCode(&bw, g0, g1)
	r2Sym := writeSimple2SymbolCode(&bw, r0, r1)
	b2Sym := writeSimple2SymbolCode(&bw, b0, b1)
	a2Sym := writeSimple2SymbolCode(&bw, 0, 255)
	_ = writeSimple2SymbolCode(&bw, 0, 0) // distance prefix code (unused for literals)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			opaque, hi := pixelInShape(spec.shape, x, y, w, h)
			if !opaque {
				if g2Sym {
					bw.writeBits(0, 1)
				}
				if r2Sym {
					bw.writeBits(0, 1)
				}
				if b2Sym {
					bw.writeBits(0, 1)
				}
				if a2Sym {
					bw.writeBits(0, 1)
				}
				continue
			}
			// Normal opaque pixel = all 1s; highlight pixel uses accent mix (r=1, g=0/1, b=1)
			gBit := uint32(1)
			rBit := uint32(1)
			bBit := uint32(1)
			if hi {
				// Distinct accent tint by clearing weakest channel in spec
				if spec.r1 >= spec.b1 {
					bBit = 0
				} else {
					rBit = 0
				}
			}
			if g2Sym {
				bw.writeBits(gBit, 1)
			}
			if r2Sym {
				bw.writeBits(rBit, 1)
			}
			if b2Sym {
				bw.writeBits(bBit, 1)
			}
			if a2Sym {
				bw.writeBits(1, 1)
			}
		}
	}

	vp8l := bw.finish()
	unpaddedLen := len(vp8l)
	paddedLen := unpaddedLen
	if paddedLen%2 == 1 {
		vp8l = append(vp8l, 0)
		paddedLen++
	}

	out := make([]byte, 12+8+paddedLen)
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(4+8+paddedLen))
	copy(out[8:12], "WEBP")
	copy(out[12:16], "VP8L")
	binary.LittleEndian.PutUint32(out[16:20], uint32(unpaddedLen))
	copy(out[20:], vp8l)
	return out
}
