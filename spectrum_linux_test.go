package main

import (
	"math"
	"testing"
)

func TestMonitorBands(t *testing.T) {
	var samples [640]int16
	if bands(&samples) != [8]uint32{} {
		t.Fatal("nonzero silence")
	}
	for index := 0; index < 8; index++ {
		freq := 50 << index
		for j := range samples {
			samples[j] = int16(2000 * math.Sin(2*math.Pi*float64(j*freq)/16000))
		}
		levels := bands(&samples)
		for k, level := range levels {
			if k == index && level < 300 || k != index && level > 20 {
				t.Fatalf("%d Hz: %v", freq, levels)
			}
		}
	}
}
