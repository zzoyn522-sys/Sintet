package main

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync"
	"syscall"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Album art addresses come from whatever media player is running, so they are
// untrusted: https only, public addresses only, bounded size and time.

const (
	mediaCoverLimit   = 8 << 20
	mediaCoverEntries = 16
	mediaCoverRetry   = time.Minute
)

type mediaCoverEntry struct {
	data    []byte
	loading bool
	retry   time.Time
}

type mediaCoverCache struct {
	sync.Mutex
	client  *http.Client
	entries map[string]*mediaCoverEntry
}

var remoteMediaCovers = &mediaCoverCache{client: newMediaCoverClient()}

var carrierNAT = netip.MustParsePrefix("100.64.0.0/10")

func publicMediaAddress(_, address string, _ syscall.RawConn) error {
	target, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := target.Addr().Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || carrierNAT.Contains(ip) {
		return errors.New("cover address is not public")
	}
	return nil
}

func secureMediaURL(u *url.URL) bool {
	return u.Scheme == "https" && u.Host != "" && u.User == nil
}

func newMediaCoverClient() *http.Client {
	dialer := &net.Dialer{Timeout: 3 * time.Second, Control: publicMediaAddress}
	return &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, MaxIdleConns: 4, IdleConnTimeout: 30 * time.Second},
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 4 || !secureMediaURL(r.URL) {
				return errors.New("cover redirect rejected")
			}
			return nil
		},
	}
}

// get never blocks. It returns a PNG once the background download has finished.
func (c *mediaCoverCache) get(address string) []byte {
	u, err := url.Parse(address)
	if err != nil || len(address) > 2048 || !secureMediaURL(u) {
		return nil
	}
	c.Lock()
	defer c.Unlock()
	entry := c.entries[address]
	if entry == nil {
		if c.entries == nil || len(c.entries) >= mediaCoverEntries {
			c.entries = make(map[string]*mediaCoverEntry)
		}
		entry = &mediaCoverEntry{}
		c.entries[address] = entry
	}
	if entry.data == nil && !entry.loading && !time.Now().Before(entry.retry) {
		entry.loading = true
		go func() {
			data, err := c.fetch(address)
			c.Lock()
			defer c.Unlock()
			entry.loading = false
			if err != nil {
				entry.retry = time.Now().Add(mediaCoverRetry)
				return
			}
			entry.data = data
		}()
	}
	return entry.data
}

func (c *mediaCoverCache) fetch(address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, errors.New("cover request failed")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, mediaCoverLimit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > mediaCoverLimit {
		return nil, errors.New("cover is too large")
	}
	if cover := shrinkCover(data, 192); cover != nil {
		return cover, nil
	}
	return nil, errors.New("cover is not a supported image")
}

// shrinkCover re-encodes a PNG, JPEG or WebP image as a square PNG.
func shrinkCover(data []byte, size int) []byte {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width > 4096 || config.Height > 4096 {
		return nil
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.ApproxBiLinear.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	var out bytes.Buffer
	if png.Encode(&out, dst) != nil {
		return nil
	}
	return out.Bytes()
}
