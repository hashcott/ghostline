// Command genicons draws the Ghostline app icons into build/appicon.png,
// build/darwin/appicon.png, and build/windows/icon.ico.
//
//	go run ./tools/genicons
package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"os"

	"github.com/hashcott/ghostline/internal/icon"
)

func main() {
	if err := os.WriteFile("build/appicon.png", icon.AppIcon(512), 0o644); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("build/darwin/appicon.png", icon.AppIconSquare(1024), 0o644); err != nil {
		log.Fatal(err)
	}
	icoSizes := []int{16, 24, 32, 48, 64, 128, 256}
	if err := os.WriteFile("build/windows/icon.ico", encodeICO(icoSizes), 0o644); err != nil {
		log.Fatal(err)
	}
}

// encodeICO packs PNG-encoded frames into a standard multi-resolution Windows .ico.
func encodeICO(sizes []int) []byte {
	frames := make([][]byte, len(sizes))
	for i, s := range sizes {
		frames[i] = icon.AppIcon(s)
	}
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0))            // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))            // type: icon
	_ = binary.Write(&buf, binary.LittleEndian, uint16(len(frames)))  // image count

	offset := uint32(6 + 16*len(frames))
	for i, s := range sizes {
		dim := uint8(s)
		if s >= 256 {
			dim = 0 // 0 encodes 256px in ICO header
		}
		buf.WriteByte(dim)                                                 // width
		buf.WriteByte(dim)                                                 // height
		buf.WriteByte(0)                                                   // color palette
		buf.WriteByte(0)                                                   // reserved
		_ = binary.Write(&buf, binary.LittleEndian, uint16(1))             // color planes
		_ = binary.Write(&buf, binary.LittleEndian, uint16(32))            // bits per pixel
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(frames[i])))
		_ = binary.Write(&buf, binary.LittleEndian, offset)
		offset += uint32(len(frames[i]))
	}
	for _, f := range frames {
		buf.Write(f)
	}
	return buf.Bytes()
}
