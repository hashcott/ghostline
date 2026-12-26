package icon_test

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"

	"github.com/hashcott/ghostline/internal/icon"
	"github.com/stretchr/testify/require"
)

func TestRing(t *testing.T) {
	c := color.RGBA{0x00, 0xff, 0xa3, 0xff}
	img, err := png.Decode(bytes.NewReader(icon.Ring(c, 32)))
	require.NoError(t, err)
	require.Equal(t, 32, img.Bounds().Dx())
	require.Equal(t, 32, img.Bounds().Dy())
	r, g, b, a := img.At(16, 1).RGBA()
	require.Equal(t, [4]uint32{0x0000, 0xffff, 0xa3a3, 0xffff}, [4]uint32{r, g, b, a})
	_, _, _, a = img.At(0, 0).RGBA()
	require.Zero(t, a)
	r, g, b, a = img.At(16, 16).RGBA()
	require.Equal(t, [4]uint32{0x0000, 0xffff, 0xa3a3, 0xffff}, [4]uint32{r, g, b, a}, "center dot")
}

// The ring edge is anti-aliased: pixels on the boundary are partly
// transparent instead of all-or-nothing (jagged when Windows shows it).
func TestRing_AntiAliased(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(icon.Ring(color.RGBA{0x00, 0xff, 0xa3, 0xff}, 20)))
	require.NoError(t, err)
	partial := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 20; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 && a < 0xffff {
				partial++
			}
		}
	}
	require.Greater(t, partial, 20)
}

func TestRingTemplate(t *testing.T) {
	for _, filled := range []bool{true, false} {
		img, err := png.Decode(bytes.NewReader(icon.RingTemplate(filled, 44)))
		require.NoError(t, err)
		require.Equal(t, 44, img.Bounds().Dx())
		require.Equal(t, 44, img.Bounds().Dy())
		for y := 0; y < 44; y++ {
			for x := 0; x < 44; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				if a > 0 {
					require.Equal(t, [3]uint32{0, 0, 0}, [3]uint32{r, g, b}, "non-transparent pixel (%d,%d) must be pure black", x, y)
				}
			}
		}
		_, _, _, corner := img.At(0, 0).RGBA()
		require.Zero(t, corner)
		_, _, _, ringPx := img.At(22, 2).RGBA()
		require.Equal(t, uint32(0xffff), ringPx, "ring must be opaque")
		_, _, _, centre := img.At(22, 22).RGBA()
		if filled {
			require.Equal(t, uint32(0xffff), centre, "filled centre must be opaque")
		} else {
			require.Zero(t, centre, "open centre must be transparent")
		}
	}
}

func TestAppIcon(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(icon.AppIcon(128)))
	require.NoError(t, err)
	require.Equal(t, 128, img.Bounds().Dx())
	require.Equal(t, 128, img.Bounds().Dy())

	// Rounded squircle leaves outer corners transparent.
	_, _, _, cornerA := img.At(0, 0).RGBA()
	require.Zero(t, cornerA)

	// Dark obsidian interior between centre dot and outer ring gives high contrast.
	r, g, b, a := img.At(64, 42).RGBA()
	require.Equal(t, uint32(0xffff), a)
	require.Less(t, r, uint32(0x3000))
	require.Less(t, g, uint32(0x6000))
	require.Less(t, b, uint32(0x5000))

	// Centre dot is bright neon green.
	_, gDot, _, aDot := img.At(64, 64).RGBA()
	require.Equal(t, uint32(0xffff), aDot)
	require.Greater(t, gDot, uint32(0xf000))
}

func TestAppIconSquare(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(icon.AppIconSquare(128)))
	require.NoError(t, err)
	require.Equal(t, 128, img.Bounds().Dx())
	require.Equal(t, 128, img.Bounds().Dy())

	// Full-bleed square has opaque dark corners so macOS clips cleanly without a grey plate.
	r, g, b, a := img.At(0, 0).RGBA()
	require.Equal(t, uint32(0xffff), a)
	require.Less(t, r, uint32(0x2000))
	require.Less(t, g, uint32(0x3000))
	require.Less(t, b, uint32(0x3000))
}
