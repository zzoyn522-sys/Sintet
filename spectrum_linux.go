package main

import (
	"context"
	"encoding/binary"
	"math"
	"os/exec"
	"strings"
	"sync"
	"time"
)

var spectrum struct {
	sync.Mutex
	running     bool
	last, retry time.Time
	values      [8]uint32
}

func bands(frame *[640]int16) (out [8]uint32) {
	for i, hz := range [...]float64{50, 100, 200, 400, 800, 1600, 3200, 6400} {
		coeff := 2 * math.Cos(2*math.Pi*hz/16000)
		var a, b float64
		for _, sample := range frame {
			a, b = float64(sample)+coeff*a-b, a
		}
		magnitude := math.Sqrt(math.Max(0, a*a+b*b-coeff*a*b)) / (320 * 32768)
		out[i] = uint32(math.Min(1000, 2200*math.Sqrt(magnitude)))
	}
	return
}
func (a *App) ProfileAudioSpectrum(active bool) []uint32 {
	if !active || !a.PixMusicPlaying(true) {
		return nil
	}
	spectrum.Lock()
	defer spectrum.Unlock()
	spectrum.last = time.Now()
	if !spectrum.running && time.Now().After(spectrum.retry) {
		spectrum.running = true
		go captureMonitor()
	}
	v := spectrum.values
	return v[:]
}
func captureMonitor() {
	defer func() {
		spectrum.Lock()
		spectrum.running = false
		spectrum.values = [8]uint32{}
		spectrum.retry = time.Now().Add(time.Second)
		spectrum.Unlock()
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "pactl", "get-default-sink").Output()
	sink := strings.TrimSpace(string(raw))
	if err != nil || sink == "" {
		return
	}
	// Always specify the output monitor. Never fall back to the default microphone.
	cmd := pulseTool("parec", "--device="+sink+".monitor", "--raw", "--format=s16le", "--rate=16000", "--channels=1", "--latency-msec=40", "--client-name=Sintet Spectrum")
	r, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	stop := make(chan struct{})
	defer cmd.Wait()
	defer close(stop)
	go func() {
		defer cmd.Process.Kill()
		tick := time.NewTicker(300 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				spectrum.Lock()
				idle := time.Since(spectrum.last) > time.Second
				spectrum.Unlock()
				if idle {
					return
				}
			}
		}
	}()
	var frame [640]int16
	for binary.Read(r, binary.LittleEndian, &frame) == nil {
		v := bands(&frame)
		spectrum.Lock()
		spectrum.values = v
		spectrum.Unlock()
	}
}
