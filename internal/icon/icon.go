// Package icon draws Ghostline's ring icon (tray states and app icon).
package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Ring returns a size×size PNG: a transparent background, a ring of colour
// c (thickness size/10) and a centre dot, anti-aliased by 4×4 supersampling
// so the edges stay smooth at tray sizes.
func Ring(c color.RGBA, size int) []byte {
	return ring(c, size, true)
}

// RingTemplate returns a size×size monochrome black PNG for macOS template
// menu bar icons: an outer ring with a solid centre dot when filled, or an
// open ring when not.
func RingTemplate(filled bool, size int) []byte {
	return ring(color.RGBA{A: 0xff}, size, filled)
}

func ring(c color.RGBA, size int, centerDot bool) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	cx, cy := float64(size)/2, float64(size)/2
	outer := float64(size)/2 - 0.5
	thick := math.Max(1, float64(size)/10)
	dot := float64(size) / 7
	const ss = 4
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			hit := 0
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					d := math.Hypot(float64(x)+(float64(sx)+0.5)/ss-cx, float64(y)+(float64(sy)+0.5)/ss-cy)
					if (d <= outer && d >= outer-thick) || (centerDot && d <= dot) {
						hit++
					}
				}
			}
			if hit > 0 {
				img.SetNRGBA(x, y, color.NRGBA{c.R, c.G, c.B, uint8(int(c.A) * hit / (ss * ss))})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// AppIcon returns a size×size PNG app icon: Ghostline's neon-green ring and
// centre dot set on a dark obsidian squircle so it stays crisp and readable on
// light taskbars, docks, and browser tabs.
func AppIcon(size int) []byte {
	return appIcon(size, true)
}

// AppIconSquare returns a full-bleed square version of AppIcon with opaque
// dark corners, meant for macOS .icns where macOS applies its own squircle
// mask (avoiding a light grey plate behind transparent corners).
func AppIconSquare(size int) []byte {
	return appIcon(size, false)
}

func appIcon(size int, squircleMask bool) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	fsize := float64(size)
	cx, cy := fsize/2, fsize/2
	half := fsize/2 - 0.5

	// Emblem geometry: generous breathing room inside the tile so macOS
	// Liquid Glass bezel / rounded corners never crowd the ring.
	outer := fsize * 0.345
	thick := math.Max(1.5, fsize*0.068)
	dot := fsize * 0.095
	glowSigma := fsize * 0.24

	// Superellipse exponent n=5 matches Apple's continuous-curvature squircle.
	const n = 5.0
	const ss = 4

	clamp8 := func(v float64) uint8 {
		if v <= 0 {
			return 0
		}
		if v >= 255 {
			return 255
		}
		return uint8(math.Round(v))
	}

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var rSum, gSum, bSum, aSum float64
			for sy := 0; sy < ss; sy++ {
				py := float64(y) + (float64(sy)+0.5)/ss
				ny := (py - cy) / half
				for sx := 0; sx < ss; sx++ {
					px := float64(x) + (float64(sx)+0.5)/ss
					nx := (px - cx) / half

					if squircleMask {
						se := math.Pow(math.Abs(nx), n) + math.Pow(math.Abs(ny), n)
						if se > 1.0 {
							continue
						}
					}

					// Dark obsidian diagonal gradient (#0d1920 top-left → #05080c bottom-right).
					t := math.Max(0, math.Min(1, (nx+ny+2)/4))
					bgR := 13*(1-t) + 5*t
					bgG := 25*(1-t) + 8*t
					bgB := 32*(1-t) + 12*t

					d := math.Hypot(px-cx, py-cy)

					// Subtle ambient emerald glow radiating from the ring & centre.
					ringDist := math.Abs(d - (outer - thick/2))
					glow := 0.20*math.Exp(-(ringDist*ringDist)/(2*glowSigma*glowSigma*0.18)) +
						0.12*math.Exp(-(d*d)/(2*glowSigma*glowSigma))
					bgR += 0 * glow
					bgG += 255 * glow
					bgB += 163 * glow

					// Subtle crisp inner rim on the rounded squircle version.
					if squircleMask {
						se := math.Pow(math.Abs(nx), n) + math.Pow(math.Abs(ny), n)
						if se >= 0.89 {
							bgR = bgR*0.74 + 0*0.26
							bgG = bgG*0.74 + 255*0.26
							bgB = bgB*0.74 + 163*0.26
						}
					}

					// Neon-mint ring (#00ffa3) and centre dot with bright core highlight.
					if (d <= outer && d >= outer-thick) || d <= dot {
						// Slight vertical sheen on the ring so it feels crisp and luminous.
						sheen := math.Max(0, (1-(ny+1)/2))*0.18
						bgR = 0 + 180*sheen
						bgG = 255
						bgB = 163 + (255-163)*sheen
					}

					rSum += bgR
					gSum += bgG
					bSum += bgB
					aSum += 255
				}
			}
			if aSum > 0 {
				samples := float64(ss * ss)
				// Un-premultiply RGB by hit fraction so anti-aliased outer edges stay clean.
				hits := aSum / 255.0
				img.SetNRGBA(x, y, color.NRGBA{
					R: clamp8(rSum / hits),
					G: clamp8(gSum / hits),
					B: clamp8(bSum / hits),
					A: clamp8(aSum / samples),
				})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
