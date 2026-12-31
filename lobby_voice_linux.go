package main

import (
	"encoding/binary"
	"io"
	"os/exec"
	p2p "sintet/internal/social"
	"syscall"
)

type voiceAudio struct {
	cmd        *exec.Cmd
	stop, done chan struct{}
	in         chan [p2p.VoiceSamples]int16
	out        chan [2 * p2p.VoiceSamples]int16
}

func pulseTool(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	return cmd
}
func openVoiceAudio(input bool) (*voiceAudio, error) {
	a := &voiceAudio{stop: make(chan struct{}), done: make(chan struct{}), in: make(chan [p2p.VoiceSamples]int16, 3), out: make(chan [2 * p2p.VoiceSamples]int16, 4)}
	name, channels := "pacat", "2"
	if input {
		name, channels = "parec", "1"
	}
	a.cmd = pulseTool(name, "--raw", "--format=s16le", "--rate=16000", "--channels="+channels, "--latency-msec=40", "--client-name=Sintet Voice")
	var r io.ReadCloser
	var w io.WriteCloser
	var err error
	if input {
		r, err = a.cmd.StdoutPipe()
	} else {
		w, err = a.cmd.StdinPipe()
	}
	if err != nil {
		return nil, err
	}
	if err = a.cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		defer close(a.done)
		defer a.cmd.Wait()
		if input {
			defer r.Close()
			var frame [p2p.VoiceSamples]int16
			for binary.Read(r, binary.LittleEndian, &frame) == nil {
				select {
				case <-a.stop:
					return
				case a.in <- frame:
				default:
				}
			}
			return
		}
		defer w.Close()
		for {
			select {
			case <-a.stop:
				return
			case frame := <-a.out:
				if binary.Write(w, binary.LittleEndian, &frame) != nil {
					return
				}
			}
		}
	}()
	return a, nil
}
// alive is false once the PulseAudio helper has exited, for example when no
// sound server is running. Starting the process alone does not prove it works.
func (a *voiceAudio) alive() bool {
	select {
	case <-a.done:
		return false
	default:
		return true
	}
}
func (a *voiceAudio) close() { close(a.stop); a.cmd.Process.Kill(); <-a.done }
func (a *voiceAudio) record(f *[p2p.VoiceSamples]int16) bool {
	select {
	case *f = <-a.in:
		return true
	default:
		return false
	}
}
func (a *voiceAudio) play(f *[2 * p2p.VoiceSamples]int16) {
	select {
	case a.out <- *f:
	default:
	}
}
