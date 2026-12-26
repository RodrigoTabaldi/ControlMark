// make_icon converts the app's mascot PNG to a multi-resolution Windows ICO.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: make_icon input.png output.ico")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(f)
	f.Close()
	if err != nil {
		panic(err)
	}
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	images := make([][]byte, 0, len(sizes))
	bounds := src.Bounds()
	for _, n := range sizes {
		dst := image.NewNRGBA(image.Rect(0, 0, n, n))
		for y := 0; y < n; y++ {
			for x := 0; x < n; x++ {
				sx := bounds.Min.X + (2*x+1)*bounds.Dx()/(2*n)
				sy := bounds.Min.Y + (2*y+1)*bounds.Dy()/(2*n)
				dst.Set(x, y, src.At(sx, sy))
			}
		}
		var b bytes.Buffer
		if err := png.Encode(&b, dst); err != nil {
			panic(err)
		}
		images = append(images, b.Bytes())
	}
	if err := os.MkdirAll(filepath.Dir(os.Args[2]), 0755); err != nil {
		panic(err)
	}
	out, err := os.Create(os.Args[2])
	if err != nil {
		panic(err)
	}
	defer out.Close()
	write := func(v any) {
		if err := binary.Write(out, binary.LittleEndian, v); err != nil {
			panic(err)
		}
	}
	write(uint16(0))
	write(uint16(1))
	write(uint16(len(sizes)))
	offset := uint32(6 + 16*len(sizes))
	for i, n := range sizes {
		width := byte(n)
		write(width)
		write(width)
		write(byte(0))
		write(byte(0))
		write(uint16(1))
		write(uint16(32))
		write(uint32(len(images[i])))
		write(offset)
		offset += uint32(len(images[i]))
	}
	for _, b := range images {
		if _, err := out.Write(b); err != nil {
			panic(err)
		}
	}
	if err := out.Sync(); err != nil {
		panic(err)
	}
}
