//go:build ignore

package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	_ = os.MkdirAll("assets", 0o755)

	sizes := []int{16, 24, 32, 48, 64, 256}
	pngPayloads := make([][]byte, 0, len(sizes))

	for _, sz := range sizes {
		// Supersample 4x for smooth anti-aliasing (2x for 256 -> 512 is plenty and fast, 4x for smaller).
		ss := 4
		if sz >= 128 {
			ss = 4
		}
		img := renderIcon(sz, ss)
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			panic(err)
		}
		pngPayloads = append(pngPayloads, buf.Bytes())
		if sz == 256 {
			if err := os.WriteFile(filepath.Join("assets", "preview.png"), buf.Bytes(), 0o644); err != nil {
				panic(err)
			}
		}
	}

	icoData := buildICO(sizes, pngPayloads)
	if err := os.WriteFile(filepath.Join("assets", "app.ico"), icoData, 0o644); err != nil {
		panic(err)
	}
}

func renderIcon(size, ss int) *image.NRGBA {
	w := size * ss
	hi := make([][4]float64, w*w)

	for py := 0; py < w; py++ {
		for px := 0; px < w; px++ {
			// Normalized coordinates in [0, 1]
			x := (float64(px) + 0.5) / float64(w)
			y := (float64(py) + 0.5) / float64(w)
			hi[py*w+px] = samplePixel(x, y)
		}
	}

	out := image.NewNRGBA(image.Rect(0, 0, size, size))
	inv := 1.0 / float64(ss*ss)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					p := hi[(y*ss+sy)*w+(x*ss+sx)]
					// Premultiplied accumulation for clean alpha edges
					r += p[0] * p[3]
					g += p[1] * p[3]
					b += p[2] * p[3]
					a += p[3]
				}
			}
			a *= inv
			if a > 1e-5 {
				r = (r * inv) / a
				g = (g * inv) / a
				b = (b * inv) / a
			}
			out.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(r * 255),
				G: clampByte(g * 255),
				B: clampByte(b * 255),
				A: clampByte(a * 255),
			})
		}
	}
	return out
}

func samplePixel(x, y float64) [4]float64 {
	var col [4]float64 // straight RGBA in [0,1]

	// 1. Subtle soft drop shadow beneath main squircle
	shadowDist := sdRoundedBox(x-0.5, y-0.525, 0.43, 0.43, 0.11)
	if shadowDist < 0.045 {
		t := 1.0 - math.Max(0, shadowDist)/0.045
		alpha := 0.24 * t * t
		col = blend(col, [4]float64{0.05, 0.09, 0.20, alpha})
	}

	// 2. Main rounded square app container
	boxDist := sdRoundedBox(x-0.5, y-0.49, 0.43, 0.43, 0.11)
	if boxDist <= 0 {
		// Rich Cobalt -> Deep Indigo gradient + top-left glow
		t := clamp01(0.45*x + 0.55*y)
		r := lerp(0.18, 0.11, t) // #2e -> #1c
		g := lerp(0.45, 0.25, t) // #73 -> #40
		b := lerp(0.96, 0.72, t) // #f5 -> #b8

		// Radial highlight near top-left
		dx, dy := x-0.26, y-0.22
		glow := math.Exp(-(dx*dx + dy*dy) * 7.0)
		r = clamp01(r + 0.10*glow)
		g = clamp01(g + 0.12*glow)
		b = clamp01(b + 0.04*glow)

		// Crisp subtle top inner highlight rim
		if boxDist > -0.016 && y < 0.45 {
			rim := (1.0 - math.Abs(boxDist)/0.016) * (0.45 - y) * 0.65
			r = clamp01(r + rim*0.35)
			g = clamp01(g + rim*0.40)
			b = clamp01(b + rim*0.45)
		}

		col = blend(col, [4]float64{r, g, b, 1.0})
	}

	// 3. White document sheet with folded top-right corner
	// Document bounds: x in [0.23, 0.72], y in [0.18, 0.80], fold size 0.14
	docShadow := sdFoldedDoc(x-0.012, y-0.018, 0.23, 0.18, 0.72, 0.80, 0.145, 0.045)
	if docShadow <= 0.015 {
		col = blend(col, [4]float64{0.04, 0.08, 0.22, 0.22})
	}

	docDist := sdFoldedDoc(x, y, 0.23, 0.18, 0.72, 0.80, 0.145, 0.045)
	if docDist <= 0 {
		// Document surface: crisp bright white with faint bottom tint
		dt := clamp01((y - 0.18) / 0.62)
		dr := lerp(1.00, 0.95, dt)
		dg := lerp(1.00, 0.97, dt)
		db := lerp(1.00, 1.00, dt)
		col = blend(col, [4]float64{dr, dg, db, 1.0})

		// Folded corner triangle at top-right: (0.72-0.145, 0.18) -> (0.72, 0.18+0.145)
		fx0, fy0 := 0.72-0.145, 0.18
		if x >= fx0 && y <= fy0+0.145 {
			// Inside folded flap box
			col = blend(col, [4]float64{0.78, 0.87, 0.99, 1.0})
		}

		// Top markdown heading bar inside doc (left-aligned)
		if sdRoundedBox(x-0.40, y-0.31, 0.10, 0.026, 0.015) <= 0 {
			col = blend(col, [4]float64{0.15, 0.39, 0.92, 0.92})
		}
		// Second subtle line
		if sdRoundedBox(x-0.44, y-0.395, 0.14, 0.020, 0.012) <= 0 {
			col = blend(col, [4]float64{0.58, 0.74, 0.98, 0.95})
		}

		// Crisp "</>" HTML code glyph cleanly centered without touching badge
		// Left '<'
		if sdSegment(x, y, 0.345, 0.505, 0.290, 0.565) <= 0.021 ||
			sdSegment(x, y, 0.290, 0.565, 0.345, 0.625) <= 0.021 {
			col = blend(col, [4]float64{0.11, 0.31, 0.85, 1.0})
		}
		// Center '/'
		if sdSegment(x, y, 0.455, 0.482, 0.400, 0.648) <= 0.020 {
			col = blend(col, [4]float64{0.06, 0.52, 0.78, 1.0})
		}
		// Right '>'
		if sdSegment(x, y, 0.505, 0.505, 0.560, 0.565) <= 0.021 ||
			sdSegment(x, y, 0.560, 0.565, 0.505, 0.625) <= 0.021 {
			col = blend(col, [4]float64{0.11, 0.31, 0.85, 1.0})
		}
	}

	// 4. Floating teal-emerald conversion badge on bottom-right corner with bold right arrow
	bx, by := 0.72, 0.71
	badgeDist := math.Hypot(x-bx, y-by) - 0.145
	if badgeDist <= 0.022 && badgeDist > 0 {
		// White outer ring separating badge from card
		col = blend(col, [4]float64{1, 1, 1, 0.95})
	} else if badgeDist <= 0 {
		bt := clamp01((x - (bx - 0.14)) / 0.28)
		col = blend(col, [4]float64{
			lerp(0.06, 0.03, bt),
			lerp(0.72, 0.58, bt),
			lerp(0.51, 0.43, bt),
			1.0,
		})
		// White right-pointing arrow inside badge
		if sdSegment(x, y, bx-0.065, by, bx+0.065, by) <= 0.020 ||
			sdSegment(x, y, bx+0.015, by-0.052, bx+0.068, by) <= 0.020 ||
			sdSegment(x, y, bx+0.015, by+0.052, bx+0.068, by) <= 0.020 {
			col = blend(col, [4]float64{1, 1, 1, 1})
		}
	}

	return col
}

func sdRoundedBox(px, py, bx, by, r float64) float64 {
	qx := math.Abs(px) - (bx - r)
	qy := math.Abs(py) - (by - r)
	mx := math.Max(qx, 0)
	my := math.Max(qy, 0)
	return math.Hypot(mx, my) + math.Min(math.Max(qx, qy), 0) - r
}

func sdFoldedDoc(x, y, x0, y0, x1, y1, fold, r float64) float64 {
	cx := (x0 + x1) * 0.5
	cy := (y0 + y1) * 0.5
	bx := (x1 - x0) * 0.5
	by := (y1 - y0) * 0.5
	box := sdRoundedBox(x-cx, y-cy, bx, by, r)
	cutPlane := (x - y - x1 + fold + y0) / math.Sqrt2
	return math.Max(box, cutPlane)
}

func sdSegment(px, py, ax, ay, bx, by float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	den := bax*bax + bay*bay
	h := 0.0
	if den > 0 {
		h = clamp01((pax*bax + pay*bay) / den)
	}
	return math.Hypot(pax-bax*h, pay-bay*h)
}

func blend(dst, src [4]float64) [4]float64 {
	sa := src[3]
	da := dst[3]
	outA := sa + da*(1-sa)
	if outA <= 1e-6 {
		return [4]float64{}
	}
	return [4]float64{
		(src[0]*sa + dst[0]*da*(1-sa)) / outA,
		(src[1]*sa + dst[1]*da*(1-sa)) / outA,
		(src[2]*sa + dst[2]*da*(1-sa)) / outA,
		outA,
	}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func buildICO(sizes []int, pngs [][]byte) []byte {
	var buf bytes.Buffer
	// ICONDIR header (6 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))          // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))          // type 1 = ICO
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(sizes))) // count

	offset := uint32(6 + 16*len(sizes))
	for i, sz := range sizes {
		w := byte(sz)
		h := byte(sz)
		if sz >= 256 {
			w = 0
			h = 0
		}
		buf.WriteByte(w)                                                        // bWidth
		buf.WriteByte(h)                                                        // bHeight
		buf.WriteByte(0)                                                        // bColorCount
		buf.WriteByte(0)                                                        // bReserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))                  // wPlanes
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))                 // wBitCount
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngs[i])))       // dwBytesInRes
		_ = binary.Write(&buf, binary.LittleEndian, offset)                     // dwImageOffset
		offset += uint32(len(pngs[i]))
	}
	for _, p := range pngs {
		buf.Write(p)
	}
	return buf.Bytes()
}
