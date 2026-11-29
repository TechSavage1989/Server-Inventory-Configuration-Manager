package main

// Bitmap decoding for the RDP console client: interleaved RLE
// (MS-RDPBCGR 2.2.9.1.1.3.1.2.4, decoding rules from MS-RDPEGDI 3.1.9) at
// 8, 15, 16 and 24 bits a pixel, uncompressed bitmaps, and pointer shapes
// (MS-RDPBCGR 2.2.9.1.1.4). Bitmaps arrive bottom-up; these functions return
// top-down 0x00RRGGBB pixels.

import (
	"errors"
	"fmt"
)

// rdpPixelBytes is the size of one pixel at bpp bits a pixel.
func rdpPixelBytes(bpp int) (int, error) {
	switch bpp {
	case 8:
		return 1, nil
	case 15, 16:
		return 2, nil
	case 24:
		return 3, nil
	case 32:
		return 4, nil
	}
	return 0, fmt.Errorf("the server sent %d-bit colour, which this console does not read", bpp)
}

// rdpPixelRGB turns one stored pixel into 0x00RRGGBB.
func rdpPixelRGB(bpp int, b []byte, palette *[256]uint32) uint32 {
	switch bpp {
	case 8:
		return palette[b[0]]
	case 15:
		v := uint32(b[0]) | uint32(b[1])<<8
		r, g, bl := (v>>10)&0x1F, (v>>5)&0x1F, v&0x1F
		return (r<<3|r>>2)<<16 | (g<<3|g>>2)<<8 | (bl<<3 | bl>>2)
	case 16:
		v := uint32(b[0]) | uint32(b[1])<<8
		r, g, bl := (v>>11)&0x1F, (v>>5)&0x3F, v&0x1F
		return (r<<3|r>>2)<<16 | (g<<2|g>>4)<<8 | (bl<<3 | bl>>2)
	case 24:
		return uint32(b[2])<<16 | uint32(b[1])<<8 | uint32(b[0])
	case 32:
		return uint32(b[2])<<16 | uint32(b[1])<<8 | uint32(b[0])
	}
	return 0
}

// rdpToPixels converts a bottom-up buffer of width x height pixels with the
// given row stride into top-down 0x00RRGGBB pixels.
func rdpToPixels(data []byte, width, height, stride, bpp int, palette *[256]uint32) []uint32 {
	size, _ := rdpPixelBytes(bpp)
	out := make([]uint32, width*height)
	for row := 0; row < height; row++ {
		src := data[(height-1-row)*stride:]
		dst := out[row*width : (row+1)*width]
		for col := range dst {
			dst[col] = rdpPixelRGB(bpp, src[col*size:], palette)
		}
	}
	return out
}

// Interleaved RLE order codes.
const (
	rleRegularBGRun       = 0x0
	rleRegularFGRun       = 0x1
	rleRegularFGBGImage   = 0x2
	rleRegularColorRun    = 0x3
	rleRegularColorImage  = 0x4
	rleLiteSetFGFGRun     = 0xC
	rleLiteSetFGFGBGImage = 0xD
	rleLiteDitheredRun    = 0xE
	rleMegaBGRun          = 0xF0
	rleMegaFGRun          = 0xF1
	rleMegaFGBGImage      = 0xF2
	rleMegaColorRun       = 0xF3
	rleMegaColorImage     = 0xF4
	rleMegaSetFGRun       = 0xF6
	rleMegaSetFGBGImage   = 0xF7
	rleMegaDitheredRun    = 0xF8
	rleSpecialFGBG1       = 0xF9
	rleSpecialFGBG2       = 0xFA
	rleWhite              = 0xFD
	rleBlack              = 0xFE
)

var errRDPRLE = errors.New("the server sent a compressed bitmap this console could not read")

// rdpDecodeRLE decompresses an interleaved RLE bitmap into a bottom-up
// buffer of width x height pixels (rows not padded).
func rdpDecodeRLE(src []byte, width, height, bpp int) ([]byte, error) {
	size, err := rdpPixelBytes(bpp)
	if err != nil || bpp == 32 {
		return nil, fmt.Errorf("the server sent a %d-bit compressed bitmap, which this console does not read", bpp)
	}
	row := width * size
	dst := make([]byte, row*height)
	white := make([]byte, size)
	for i := range white {
		white[i] = 0xFF
	}
	if bpp == 15 {
		white[0], white[1] = 0xFF, 0x7F
	}
	fg := append([]byte(nil), white...)
	black := make([]byte, size)
	d := 0 // write offset into dst
	s := 0 // read offset into src
	insertFG := false
	pix := func() ([]byte, bool) {
		if s+size > len(src) {
			return nil, false
		}
		p := src[s : s+size]
		s += size
		return p, true
	}
	put := func(p []byte) bool {
		if d+size > len(dst) {
			return false
		}
		copy(dst[d:], p)
		d += size
		return true
	}
	// putXor writes the pixel above XOR p (on the first row, p itself).
	putXor := func(p []byte) bool {
		if d+size > len(dst) {
			return false
		}
		if d < row {
			copy(dst[d:], p)
		} else {
			for i := 0; i < size; i++ {
				dst[d+i] = dst[d-row+i] ^ p[i]
			}
		}
		d += size
		return true
	}
	// putBG writes the pixel above (on the first row, black).
	putBG := func() bool {
		if d+size > len(dst) {
			return false
		}
		if d < row {
			copy(dst[d:], black)
		} else {
			copy(dst[d:], dst[d-row:d-row+size])
		}
		d += size
		return true
	}
	fgbg := func(mask byte, count int) bool {
		for i := 0; i < count; i++ {
			ok := true
			if mask&(1<<uint(i)) != 0 {
				ok = putXor(fg)
			} else {
				ok = putBG()
			}
			if !ok {
				return false
			}
		}
		return true
	}
	for s < len(src) {
		header := src[s]
		var code int
		switch {
		case header >= 0xF0:
			code = int(header)
		case header>>4 == rleLiteSetFGFGRun || header>>4 == rleLiteSetFGFGBGImage || header>>4 == rleLiteDitheredRun:
			code = int(header >> 4)
		default:
			code = int(header >> 5)
		}
		// run length
		var run int
		s++
		switch code {
		case rleRegularBGRun, rleRegularFGRun, rleRegularColorRun, rleRegularColorImage:
			run = int(header & 0x1F)
			if run == 0 {
				if s >= len(src) {
					return nil, errRDPRLE
				}
				run = int(src[s]) + 32
				s++
			}
		case rleRegularFGBGImage:
			run = int(header & 0x1F)
			if run == 0 {
				if s >= len(src) {
					return nil, errRDPRLE
				}
				run = int(src[s]) + 1
				s++
			} else {
				run *= 8
			}
		case rleLiteSetFGFGRun, rleLiteDitheredRun:
			run = int(header & 0x0F)
			if run == 0 {
				if s >= len(src) {
					return nil, errRDPRLE
				}
				run = int(src[s]) + 16
				s++
			}
		case rleLiteSetFGFGBGImage:
			run = int(header & 0x0F)
			if run == 0 {
				if s >= len(src) {
					return nil, errRDPRLE
				}
				run = int(src[s]) + 1
				s++
			} else {
				run *= 8
			}
		case rleMegaBGRun, rleMegaFGRun, rleMegaFGBGImage, rleMegaColorRun, rleMegaColorImage, rleMegaSetFGRun, rleMegaSetFGBGImage, rleMegaDitheredRun:
			if s+2 > len(src) {
				return nil, errRDPRLE
			}
			run = int(src[s]) | int(src[s+1])<<8
			s += 2
		case rleSpecialFGBG1, rleSpecialFGBG2, rleWhite, rleBlack:
		default:
			return nil, errRDPRLE
		}
		if code == rleRegularBGRun || code == rleMegaBGRun {
			if insertFG && run > 0 {
				if !putXor(fg) {
					return nil, errRDPRLE
				}
				run--
			}
			for ; run > 0; run-- {
				if !putBG() {
					return nil, errRDPRLE
				}
			}
			insertFG = true
			continue
		}
		insertFG = false
		switch code {
		case rleRegularFGRun, rleMegaFGRun, rleLiteSetFGFGRun, rleMegaSetFGRun:
			if code == rleLiteSetFGFGRun || code == rleMegaSetFGRun {
				p, ok := pix()
				if !ok {
					return nil, errRDPRLE
				}
				copy(fg, p)
			}
			for ; run > 0; run-- {
				if !putXor(fg) {
					return nil, errRDPRLE
				}
			}
		case rleLiteDitheredRun, rleMegaDitheredRun:
			a, ok1 := pix()
			b, ok2 := pix()
			if !ok1 || !ok2 {
				return nil, errRDPRLE
			}
			for ; run > 0; run-- {
				if !put(a) || !put(b) {
					return nil, errRDPRLE
				}
			}
		case rleRegularColorRun, rleMegaColorRun:
			p, ok := pix()
			if !ok {
				return nil, errRDPRLE
			}
			for ; run > 0; run-- {
				if !put(p) {
					return nil, errRDPRLE
				}
			}
		case rleRegularFGBGImage, rleMegaFGBGImage, rleLiteSetFGFGBGImage, rleMegaSetFGBGImage:
			if code == rleLiteSetFGFGBGImage || code == rleMegaSetFGBGImage {
				p, ok := pix()
				if !ok {
					return nil, errRDPRLE
				}
				copy(fg, p)
			}
			for run > 0 {
				if s >= len(src) {
					return nil, errRDPRLE
				}
				mask := src[s]
				s++
				n := run
				if n > 8 {
					n = 8
				}
				if !fgbg(mask, n) {
					return nil, errRDPRLE
				}
				run -= n
			}
		case rleRegularColorImage, rleMegaColorImage:
			if s+run*size > len(src) || d+run*size > len(dst) {
				return nil, errRDPRLE
			}
			copy(dst[d:], src[s:s+run*size])
			s += run * size
			d += run * size
		case rleSpecialFGBG1:
			if !fgbg(0x03, 8) {
				return nil, errRDPRLE
			}
		case rleSpecialFGBG2:
			if !fgbg(0x05, 8) {
				return nil, errRDPRLE
			}
		case rleWhite:
			if !put(white) {
				return nil, errRDPRLE
			}
		case rleBlack:
			if !put(black) {
				return nil, errRDPRLE
			}
		}
	}
	if d != len(dst) {
		return nil, errRDPRLE
	}
	return dst, nil
}

// rdpBitmap is one TS_BITMAP_DATA rectangle.
type rdpBitmap struct {
	Left, Top, Right, Bottom int // inclusive
	Width, Height            int
	BPP                      int
	Flags                    uint16
	Data                     []byte
}

// rdpParseBitmapUpdate reads TS_UPDATE_BITMAP_DATA after its updateType.
func rdpParseBitmapUpdate(r *rdpReader) ([]rdpBitmap, error) {
	count := int(r.u16())
	var out []rdpBitmap
	for i := 0; i < count && r.err == nil; i++ {
		var b rdpBitmap
		b.Left = int(r.u16())
		b.Top = int(r.u16())
		b.Right = int(r.u16())
		b.Bottom = int(r.u16())
		b.Width = int(r.u16())
		b.Height = int(r.u16())
		b.BPP = int(r.u16())
		b.Flags = r.u16()
		length := int(r.u16())
		if b.Flags&0x0001 != 0 && b.Flags&0x0400 == 0 {
			r.skip(8) // TS_CD_HEADER
			length -= 8
		}
		b.Data = r.bytes(length)
		out = append(out, b)
	}
	return out, r.err
}

// rdpBitmapPixels decodes one rectangle into top-down pixels of Width x
// Height.
func rdpBitmapPixels(b rdpBitmap, palette *[256]uint32) ([]uint32, error) {
	size, err := rdpPixelBytes(b.BPP)
	if err != nil {
		return nil, err
	}
	if b.Width <= 0 || b.Height <= 0 || b.Width > 8192 || b.Height > 8192 {
		return nil, errors.New("the server sent a bitmap with an impossible size")
	}
	if b.Flags&0x0001 != 0 {
		raw, err := rdpDecodeRLE(b.Data, b.Width, b.Height, b.BPP)
		if err != nil {
			return nil, err
		}
		return rdpToPixels(raw, b.Width, b.Height, b.Width*size, b.BPP, palette), nil
	}
	stride := b.Width * size
	if padded := (stride + 3) &^ 3; len(b.Data) >= padded*b.Height {
		stride = padded
	}
	if len(b.Data) < stride*b.Height {
		return nil, errors.New("the server sent a bitmap shorter than its size")
	}
	return rdpToPixels(b.Data, b.Width, b.Height, stride, b.BPP, palette), nil
}

// rdpPointer decodes TS_COLORPOINTERATTRIBUTE (xorBpp 24) or the
// TS_POINTERATTRIBUTE body at xorBpp into RGBA, top-down.
type rdpPointer struct {
	Index      int
	HotX, HotY int
	Width      int
	Height     int
	RGBA       []byte
}

func rdpParsePointer(r *rdpReader, xorBpp int) (rdpPointer, error) {
	var p rdpPointer
	p.Index = int(r.u16())
	p.HotX = int(r.u16())
	p.HotY = int(r.u16())
	p.Width = int(r.u16())
	p.Height = int(r.u16())
	andLen := int(r.u16())
	xorLen := int(r.u16())
	xor := r.bytes(xorLen)
	and := r.bytes(andLen)
	if r.err != nil {
		return p, r.err
	}
	if p.Width <= 0 || p.Height <= 0 || p.Width > 384 || p.Height > 384 {
		return p, errors.New("the server sent a pointer with an impossible size")
	}
	var size int
	switch xorBpp {
	case 1:
	case 16, 24, 32:
		size = xorBpp / 8
	default:
		return p, fmt.Errorf("the server sent a %d-bit pointer, which this console does not draw", xorBpp)
	}
	xorStride := 0
	if xorBpp == 1 {
		xorStride = ((p.Width + 15) / 16) * 2
	} else {
		xorStride = p.Width * size
		xorStride += xorStride & 1
	}
	andStride := ((p.Width + 15) / 16) * 2
	if len(xor) < xorStride*p.Height {
		return p, errors.New("the server sent a pointer shorter than its size")
	}
	hasAnd := len(and) >= andStride*p.Height
	p.RGBA = make([]byte, p.Width*p.Height*4)
	for y := 0; y < p.Height; y++ {
		srcRow := p.Height - 1 - y
		for x := 0; x < p.Width; x++ {
			andBit := false
			if hasAnd {
				andBit = and[srcRow*andStride+x/8]&(0x80>>uint(x%8)) != 0
			}
			var rgb uint32
			alpha := byte(255)
			switch xorBpp {
			case 1:
				if xor[srcRow*xorStride+x/8]&(0x80>>uint(x%8)) != 0 {
					rgb = 0xFFFFFF
				}
			case 16:
				rgb = rdpPixelRGB(16, xor[srcRow*xorStride+x*2:], nil)
			case 24:
				rgb = rdpPixelRGB(24, xor[srcRow*xorStride+x*3:], nil)
			case 32:
				i := srcRow*xorStride + x*4
				rgb = rdpPixelRGB(32, xor[i:], nil)
				alpha = xor[i+3]
			}
			if xorBpp != 32 || !hasAlpha(xor, xorStride, p.Height) {
				// AND set: transparent (or inverted, shown as black outline when
				// the colour is not black)
				if andBit {
					if rgb == 0 {
						alpha = 0
					} else {
						rgb, alpha = 0, 255
					}
				} else {
					alpha = 255
				}
			}
			o := (y*p.Width + x) * 4
			p.RGBA[o] = byte(rgb >> 16)
			p.RGBA[o+1] = byte(rgb >> 8)
			p.RGBA[o+2] = byte(rgb)
			p.RGBA[o+3] = alpha
		}
	}
	return p, nil
}

// hasAlpha says whether a 32-bit pointer uses its alpha channel at all.
func hasAlpha(xor []byte, stride, height int) bool {
	for y := 0; y < height; y++ {
		row := xor[y*stride:]
		for i := 3; i < stride && i < len(row); i += 4 {
			if row[i] != 0 {
				return true
			}
		}
	}
	return false
}

// rdpDefaultPointer is a plain arrow for the server's "default pointer".
func rdpDefaultPointer() rdpPointer {
	shape := []string{
		"X...........",
		"XX..........",
		"XWX.........",
		"XWWX........",
		"XWWWX.......",
		"XWWWWX......",
		"XWWWWWX.....",
		"XWWWWWWX....",
		"XWWWWWWWX...",
		"XWWWWWWWWX..",
		"XWWWWWXXXXX.",
		"XWWXWWX.....",
		"XWX.XWWX....",
		"XX..XWWX....",
		"X....XWWX...",
		".....XWWX...",
		"......XX....",
	}
	p := rdpPointer{Width: len(shape[0]), Height: len(shape)}
	p.RGBA = make([]byte, p.Width*p.Height*4)
	for y, line := range shape {
		for x, c := range line {
			o := (y*p.Width + x) * 4
			switch c {
			case 'X':
				p.RGBA[o+3] = 255
			case 'W':
				p.RGBA[o], p.RGBA[o+1], p.RGBA[o+2], p.RGBA[o+3] = 255, 255, 255, 255
			}
		}
	}
	return p
}
