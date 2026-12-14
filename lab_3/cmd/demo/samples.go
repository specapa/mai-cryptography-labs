package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func writeSamples(directory string) ([]string, error) {
	picture, err := imageSample()
	if err != nil {
		return nil, err
	}
	samples := []struct {
		name string
		data []byte
	}{
		{"text.txt", []byte("Rijndael file encryption laboratory.\n")},
		{"tone.wav", audioSample()},
		{"gradient.png", picture},
		{"moving-square.y4m", videoSample()},
	}
	paths := make([]string, 0, len(samples))
	for _, sample := range samples {
		path := filepath.Join(directory, sample.name)
		if err := os.WriteFile(path, sample.data, 0600); err != nil {
			return nil, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func audioSample() []byte {
	const rate, samples = 8000, 1600
	var wave []byte
	wave = append(wave, "RIFF"...)
	wave = binary.LittleEndian.AppendUint32(wave, 36+samples*2)
	wave = append(wave, "WAVEfmt "...)
	wave = binary.LittleEndian.AppendUint32(wave, 16)
	wave = binary.LittleEndian.AppendUint16(wave, 1)
	wave = binary.LittleEndian.AppendUint16(wave, 1)
	wave = binary.LittleEndian.AppendUint32(wave, rate)
	wave = binary.LittleEndian.AppendUint32(wave, rate*2)
	wave = binary.LittleEndian.AppendUint16(wave, 2)
	wave = binary.LittleEndian.AppendUint16(wave, 16)
	wave = append(wave, "data"...)
	wave = binary.LittleEndian.AppendUint32(wave, samples*2)
	for i := 0; i < samples; i++ {
		value := int16(8000 * math.Sin(2*math.Pi*440*float64(i)/rate))
		wave = binary.LittleEndian.AppendUint16(wave, uint16(value))
	}
	return wave
}

func imageSample() ([]byte, error) {
	const size = 32
	picture := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			picture.SetRGBA(x, y, color.RGBA{R: byte(x * 8), G: byte(y * 8), B: 150, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

func videoSample() []byte {
	const width, height, frames = 32, 24, 12
	var movie bytes.Buffer
	fmt.Fprintf(&movie, "YUV4MPEG2 W%d H%d F12:1 Ip A1:1 C420jpeg\n", width, height)
	chroma := bytes.Repeat([]byte{128}, width*height/4)
	for index := 0; index < frames; index++ {
		movie.WriteString("FRAME\n")
		luma := bytes.Repeat([]byte{32}, width*height)
		for y := 8; y < 16; y++ {
			for x := index * 2; x < index*2+8; x++ {
				luma[y*width+x] = 220
			}
		}
		movie.Write(luma)
		movie.Write(chroma)
		movie.Write(chroma)
	}
	return movie.Bytes()
}
