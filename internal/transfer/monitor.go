package transfer

import (
	"io"
	"net/http"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

type File struct {
	Name        string
	Host        string
	Group       string
	Done, Total int64
	Status      string
}
type Stream struct {
	io.Reader
	file  File
	bytes atomic.Int64
}
type Report struct {
	Active, Recent   []File
	Speed, GameSpeed int64
}
type sample struct {
	at        time.Time
	all, game int64
}

var monitor struct {
	sync.Mutex
	active  []*Stream
	recent  []File
	samples []sample
}
var received, gameBytes atomic.Int64

func Track(resp *http.Response, name, group string, total int64) *Stream {
	host := ""
	if resp.Request != nil && resp.Request.URL != nil {
		host = resp.Request.URL.Hostname()
	}
	if total <= 0 {
		total = resp.ContentLength
	}
	t := &Stream{Reader: resp.Body, file: File{Name: filepath.Base(name), Host: host, Group: group, Total: total}}
	monitor.Lock()
	defer monitor.Unlock()
	if len(monitor.samples) == 0 {
		monitor.samples = []sample{{time.Now(), received.Load(), gameBytes.Load()}}
	}
	monitor.active = append(monitor.active, t)
	return t
}
func (t *Stream) Read(p []byte) (int, error) {
	n, err := t.Reader.Read(p)
	t.bytes.Add(int64(n))
	received.Add(int64(n))
	if t.file.Group != "Мастерская" {
		gameBytes.Add(int64(n))
	}
	return n, err
}
func (t *Stream) Finish(ok bool) {
	monitor.Lock()
	defer monitor.Unlock()
	for i, x := range monitor.active {
		if x != t {
			continue
		}
		monitor.active = append(monitor.active[:i], monitor.active[i+1:]...)
		f := t.file
		f.Done = t.bytes.Load()
		f.Status = "Прервано"
		if ok {
			f.Status = "Готово"
		}
		monitor.recent = append([]File{f}, monitor.recent[:min(29, len(monitor.recent))]...)
		break
	}
}
func Snapshot() *Report {
	monitor.Lock()
	defer monitor.Unlock()
	if len(monitor.active) == 0 && len(monitor.recent) == 0 {
		return nil
	}
	r := &Report{Recent: monitor.recent}
	for _, t := range monitor.active {
		f := t.file
		f.Done = t.bytes.Load()
		r.Active = append(r.Active, f)
	}
	if len(r.Active) == 0 {
		monitor.samples = nil
		return r
	}
	now := sample{time.Now(), received.Load(), gameBytes.Load()}
	a := monitor.samples
	for len(a) > 1 && now.at.Sub(a[1].at) > 3*time.Second {
		a = a[1:]
	}
	if len(a) > 0 {
		if dt := now.at.Sub(a[0].at).Seconds(); dt >= .25 {
			r.Speed = int64(float64(now.all-a[0].all) / dt)
			r.GameSpeed = int64(float64(now.game-a[0].game) / dt)
		}
	}
	if len(a) == 0 || now.at.Sub(a[len(a)-1].at) >= 200*time.Millisecond {
		a = append(a, now)
	}
	monitor.samples = a
	return r
}
