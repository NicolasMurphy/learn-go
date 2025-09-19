package main

import (
	"log"
	"math"
	"os"

	"github.com/go-audio/audio"
	"github.com/go-audio/wav"
)

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Usage: ./audio-mangler <input.wav> <output.wav>")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	decoder := wav.NewDecoder(file)
	if !decoder.IsValidFile() {
		log.Fatal("Invalid WAV file")
	}

	buf, err := decoder.FullPCMBuffer()
	if err != nil {
		log.Fatal(err)
	}

	mangleAudio(buf)

	outFile, err := os.Create(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()

	encoder := wav.NewEncoder(outFile, buf.Format.SampleRate, 16, buf.Format.NumChannels, 1)
	defer encoder.Close()

	err = encoder.Write(buf)
	if err != nil {
		log.Fatal(err)
	}
}

func mangleAudio(buf *audio.IntBuffer) {
	crushFactor := 8.0
	for i, sample := range buf.Data {
		normalized := float64(sample) / 32768.0
		crushed := math.Floor(normalized*crushFactor) / crushFactor
		if crushed > 0.7 {
			crushed = 0.7
		} else if crushed < -0.7 {
			crushed = -0.7
		}
		buf.Data[i] = int(crushed * 32767.0)
	}
}
