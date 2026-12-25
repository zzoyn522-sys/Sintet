// Package sldcfg implements the Sintet theme exchange format. A package can
// contain only fixed fields; it has no filenames, external references or code.
package sldcfg

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	imagedraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	Magic               = "SLD1"
	draftMagic          = "SLD0"
	draftMagicV2        = "SLD2"
	draftMagicV3        = "SLD3"
	draftMagicV4        = "SLD4"
	draftMagicV5        = "SLD5"
	draftMagicV6        = "SLD6"
	draftMagicV7        = "SLD7"
	draftMagicV8        = "SLD8"
	draftMagicV9        = "SLD9"
	draftMagicV10       = "SLDA"
	draftMagicV11       = "SLDB"
	draftMagicV12       = "SLDC"
	draftMagicV13       = "SLDD"
	draftMagicV14       = "SLDE"
	draftMagicV15       = "SLDF"
	draftMagicV16       = "SLDG"
	draftMagicV17       = "SLDH"
	draftMagicV18       = "SLDI"
	draftMagicV19       = "SLDJ"
	draftMagicV20       = "SLDK"
	draftMagicV21       = "SLDL"
	Version             = 21
	Extension           = ".sldcfg"
	headerSize          = 74
	signatureOffset     = 6
	lengthOffset        = 70
	MaxBackground       = 12 << 20
	MaxBackgroundSource = 150 << 20
	MaxFont             = 4 << 20
	MaxMascot           = 8 << 20
	MaxIcon             = 512 << 10
	maxPlain            = MaxBackground + MaxFont + MaxIcon + MaxMascot + 1024
	MaxFile             = headerSize + maxPlain + (64 << 10)
)

// This key is independent of the launcher update key.
const publicKeyHex = "ee1c8f4702d3b997fbf889ea4d5b544ae657a5638f43b1a1e51fa8ffe633b979"

var (
	ErrSignature = errors.New("Подпись повреждена или не доверена")
	errFormat    = errors.New("Некорректный контейнер оформления .sldcfg")
	errSettings  = errors.New("Некорректные параметры оформления")
)

type Package struct {
	Name           string
	CreatorVersion string
	FormatVersion  int
	Settings       Appearance
	Mascot         []byte // PNG or animated GIF
	Background     []byte // PNG
	Font           []byte // TrueType
	Icon           []byte // PNG
}

// A draft is private review input. It is uncompressed and cannot be opened
// by any signed theme importer.
func MarshalDraft(p Package) ([]byte, error) {
	version := packageVersion(p)
	plain, err := encode(p, version)
	if err != nil {
		return nil, err
	}
	magic := draftMagicV2
	switch version {
	case 3:
		magic = draftMagicV3
	case 4:
		magic = draftMagicV4
	case 5:
		magic = draftMagicV5
	case 6:
		magic = draftMagicV6
	case 7:
		magic = draftMagicV7
	case 8:
		magic = draftMagicV8
	case 9:
		magic = draftMagicV9
	case 10:
		magic = draftMagicV10
	case 11:
		magic = draftMagicV11
	case 12:
		magic = draftMagicV12
	case 13:
		magic = draftMagicV13
	case 14:
		magic = draftMagicV14
	case 15:
		magic = draftMagicV15
	case 16:
		magic = draftMagicV16
	case 17:
		magic = draftMagicV17
	case 18:
		magic = draftMagicV18
	case 19:
		magic = draftMagicV19
	case 20:
		magic = draftMagicV20
	case 21:
		magic = draftMagicV21
	}
	return append([]byte(magic), plain...), nil
}

func OpenDraft(data []byte) (Package, error) {
	if len(data) <= 4 || len(data) > maxPlain+4 {
		return Package{}, errors.New("Некорректный черновик оформления")
	}
	switch string(data[:4]) {
	case draftMagic:
		return decode(data[4:], 1)
	case draftMagicV2:
		return decode(data[4:], 2)
	case draftMagicV3:
		return decode(data[4:], 3)
	case draftMagicV4:
		return decode(data[4:], 4)
	case draftMagicV5:
		return decode(data[4:], 5)
	case draftMagicV6:
		return decode(data[4:], 6)
	case draftMagicV7:
		return decode(data[4:], 7)
	case draftMagicV8:
		return decode(data[4:], 8)
	case draftMagicV9:
		return decode(data[4:], 9)
	case draftMagicV10:
		return decode(data[4:], 10)
	case draftMagicV11:
		return decode(data[4:], 11)
	case draftMagicV12:
		return decode(data[4:], 12)
	case draftMagicV13:
		return decode(data[4:], 13)
	case draftMagicV14:
		return decode(data[4:], 14)
	case draftMagicV15:
		return decode(data[4:], 15)
	case draftMagicV16:
		return decode(data[4:], 16)
	case draftMagicV17:
		return decode(data[4:], 17)
	case draftMagicV18:
		return decode(data[4:], 18)
	case draftMagicV19:
		return decode(data[4:], 19)
	case draftMagicV21:
		return decode(data[4:], 21)
	case draftMagicV20:
		return decode(data[4:], 20)
	default:
		return Package{}, errors.New("Некорректный черновик оформления")
	}
}

func TrustedKey() ed25519.PublicKey {
	raw, _ := hex.DecodeString(publicKeyHex)
	return ed25519.PublicKey(raw)
}

func ValidName(name string) bool {
	return utf8.ValidString(name) && strings.TrimSpace(name) == name && name != "" &&
		utf8.RuneCountInString(name) <= 24 && strings.IndexFunc(name, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}) == -1
}

func Open(file []byte, public ed25519.PublicKey) (Package, error) {
	if len(file) <= headerSize || len(file) > MaxFile || string(file[:4]) != Magic ||
		int(binary.BigEndian.Uint32(file[lengthOffset:headerSize])) != len(file)-headerSize {
		return Package{}, errFormat
	}
	version := int(binary.BigEndian.Uint16(file[4:6]))
	if version < 1 || version > Version {
		return Package{}, errFormat
	}
	if len(public) != ed25519.PublicKeySize ||
		!ed25519.Verify(public, signedBytes(file), file[signatureOffset:lengthOffset]) {
		return Package{}, ErrSignature
	}

	src := bytes.NewReader(file[headerSize:])
	z, err := gzip.NewReader(src)
	if err != nil {
		return Package{}, errFormat
	}
	z.Multistream(false)
	plain, err := io.ReadAll(io.LimitReader(z, maxPlain+1))
	_ = z.Close()
	if err != nil || len(plain) > maxPlain || src.Len() != 0 {
		return Package{}, errFormat
	}
	return decode(plain, version)
}

func signedBytes(file []byte) []byte {
	message := make([]byte, 0, len(file)-ed25519.SignatureSize)
	message = append(message, file[:signatureOffset]...)
	return append(message, file[lengthOffset:]...)
}

func Seal(p Package, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize {
		return nil, ErrSignature
	}
	version := packageVersion(p)
	plain, err := encode(p, version)
	if err != nil {
		return nil, err
	}
	var file bytes.Buffer
	file.Write(make([]byte, headerSize))
	z := gzip.NewWriter(&file)
	if _, err = z.Write(plain); err != nil {
		return nil, err
	}
	if err = z.Close(); err != nil {
		return nil, err
	}
	data := file.Bytes()
	if len(data) > MaxFile {
		return nil, errFormat
	}
	copy(data, Magic)
	binary.BigEndian.PutUint16(data[4:6], uint16(version))
	binary.BigEndian.PutUint32(data[lengthOffset:headerSize], uint32(len(data)-headerSize))
	copy(data[signatureOffset:lengthOffset], ed25519.Sign(key, signedBytes(data)))
	return data, nil
}

// The order and types of these fields are frozen for version 1.
func tokens(p *Appearance) []*string {
	return []*string{&p.Theme, &p.Font, &p.Accent, &p.Shadow, &p.GradientStyle, &p.GradientShape,
		&p.GradientStart, &p.GradientMiddle, &p.GradientEnd, &p.BarColor, &p.MutedColor,
		&p.Fit, &p.CanvasColor, &p.PanelColor, &p.TextColor, &p.Position}
}

func numbers(p *Appearance) []*int {
	return []*int{&p.BorderWidth, &p.BorderOpacity, &p.ShadowStrength, &p.Vignette, &p.Grain,
		&p.GradientAngle, &p.GradientOpacity, &p.Opacity, &p.Blur, &p.Radius, &p.Dim}
}

func switches(p *Appearance) []*bool {
	return []*bool{&p.Gradient, &p.Animate, &p.Compact, &p.Borders}
}

func extendedNumbers(p *Appearance) []*int {
	return []*int{&p.TextScale, &p.TextWeight, &p.ButtonRadius, &p.BackgroundBlur, &p.BackgroundSaturation,
		&p.BackgroundZoom, &p.GradientX, &p.GradientY, &p.GradientSize, &p.MotionSpeed}
}

func sectionColors(p *Appearance) []*string {
	return []*string{&p.NavColor, &p.NavText, &p.NavActive, &p.ProfileColor, &p.ProfileText, &p.ProfileControl}
}

func navigationNumbers(p *Appearance) []*int {
	return []*int{&p.NavOpacity, &p.NavBlur, &p.NavHeight, &p.NavTabWidth, &p.NavTabHeight, &p.NavTabRadius, &p.NavTabGap, &p.NavTextSize}
}

func backgroundFilterNumbers(p *Appearance) []*int {
	return []*int{&p.BackgroundBrightness, &p.BackgroundContrast, &p.BackgroundHue, &p.BackgroundGrayscale, &p.BackgroundSepia, &p.BackgroundOpacity}
}

func waveNumbers(p *Appearance) []*int {
	return []*int{&p.WaveIntensity, &p.WaveAmplitude, &p.WaveTrail}
}

var creatorVersionPattern = regexp.MustCompile(`^\d{1,5}(?:\.\d{1,5}){2,3}$`)

func ValidCreatorVersion(value string) bool { return creatorVersionPattern.MatchString(value) }

func packageVersion(p Package) int {
	settings, defaults := p.Settings, Default()
	speeds := settings.MascotAnimationSpeeds
	if settings.HomeMascot == "custom" || presetIndex(mascotAnimations[:], settings.MascotAnimation) >= 4 || speeds.Hop != 100 || speeds.Float != 100 || speeds.Look != 100 || speeds.Stretch != 100 {
		return 21
	}
	if settings.MascotAnimationSpeeds != defaults.MascotAnimationSpeeds {
		return 20
	}
	if settings.HomeMascot != defaults.HomeMascot || settings.MascotAnimation != defaults.MascotAnimation {
		return 19
	}
	if settings.ParticlesSnow || settings.SnowSway != defaults.SnowSway {
		return 18
	}
	o := settings.Overlay
	if o.ControlOpacity != 0 || o.HideWelcome || o.MiniPlayer != 0 {
		return 17
	}
	if settings.ProfileWaveAlpha != 0 || settings.ProfileWaveTrail != 0 {
		return 16
	}
	if settings.ProfileWaveLine {
		return 15
	}
	if settings.ProfileWaveOff || settings.ProfileWaveColor != "" || settings.ProfileWaveOpacity != 0 || settings.ProfileWaveHeight != 0 {
		return 14
	}
	if settings.WaveStyle != defaults.WaveStyle {
		return 13
	}
	if settings.GlintsEnabled != defaults.GlintsEnabled || settings.GlintCount != defaults.GlintCount ||
		settings.GlintSize != defaults.GlintSize || settings.GlintStrength != defaults.GlintStrength ||
		settings.GlintSpeed != defaults.GlintSpeed || settings.GlintColor != defaults.GlintColor ||
		settings.ParticlesEnabled != defaults.ParticlesEnabled || settings.ParticleCount != defaults.ParticleCount ||
		settings.ParticleMinSize != defaults.ParticleMinSize || settings.ParticleMaxSize != defaults.ParticleMaxSize ||
		settings.ParticleOpacity != defaults.ParticleOpacity || settings.ParticleFade != defaults.ParticleFade ||
		settings.ParticleSpeedX != defaults.ParticleSpeedX || settings.ParticleSpeedY != defaults.ParticleSpeedY ||
		settings.ParticleDepth != defaults.ParticleDepth || settings.ParticleColor != defaults.ParticleColor {
		return 12
	}
	if o.Position == "bottom" || o.Scale != 0 || o.Width != 0 || o.Rounding != 0 || o.UseLauncherAccent {
		return 11
	}
	if settings.Overlay != defaults.Overlay {
		return 10
	}
	if settings.WaveOffset != defaults.WaveOffset {
		return 9
	}
	if settings.BackgroundEffect != defaults.BackgroundEffect || settings.WaveColor != defaults.WaveColor ||
		settings.WaveIntensity != defaults.WaveIntensity || settings.WaveAmplitude != defaults.WaveAmplitude || settings.WaveTrail != defaults.WaveTrail {
		return 8
	}
	originalFilters := backgroundFilterNumbers(&defaults)
	for i, value := range backgroundFilterNumbers(&settings) {
		if *value != *originalFilters[i] {
			return 7
		}
	}
	if settings.BackgroundSaturation > 180 {
		return 7
	}
	if p.CreatorVersion != "" {
		return 6
	}
	if settings.BackgroundEdgeBlur != 0 {
		return 5
	}
	original := navigationNumbers(&defaults)
	for i, value := range navigationNumbers(&settings) {
		if *value != *original[i] {
			return 4
		}
	}
	for _, color := range sectionColors(&settings) {
		if *color != "" {
			return 3
		}
	}
	return 2
}

func encode(p Package, version int) ([]byte, error) {
	if err := validate(p); err != nil {
		return nil, err
	}
	var out []byte
	write := func(value string) { out = append(append(out, byte(len(value))), value...) }
	write(p.Name)
	for _, token := range tokens(&p.Settings) {
		write(*token)
	}
	for _, value := range numbers(&p.Settings) {
		out = binary.BigEndian.AppendUint16(out, uint16(*value))
	}
	var flags byte
	for i, on := range switches(&p.Settings) {
		if *on {
			flags |= 1 << i
		}
	}
	out = append(out, flags)
	for _, asset := range [][]byte{p.Background, p.Font, p.Icon} {
		out = binary.BigEndian.AppendUint32(out, uint32(len(asset)))
		out = append(out, asset...)
	}
	for _, value := range extendedNumbers(&p.Settings) {
		out = binary.BigEndian.AppendUint16(out, uint16(*value))
	}
	if version >= 3 {
		for _, color := range sectionColors(&p.Settings) {
			write(*color)
		}
	}
	if version >= 4 {
		for _, value := range navigationNumbers(&p.Settings) {
			out = binary.BigEndian.AppendUint16(out, uint16(*value))
		}
	}
	if version >= 5 {
		out = binary.BigEndian.AppendUint16(out, uint16(p.Settings.BackgroundEdgeBlur))
	}
	if version >= 6 {
		write(p.CreatorVersion)
	}
	if version >= 7 {
		for _, value := range backgroundFilterNumbers(&p.Settings) {
			out = binary.BigEndian.AppendUint16(out, uint16(*value))
		}
	}
	if version >= 8 {
		write(p.Settings.BackgroundEffect)
		write(p.Settings.WaveColor)
		for _, value := range waveNumbers(&p.Settings) {
			out = binary.BigEndian.AppendUint16(out, uint16(*value))
		}
	}
	if version >= 9 {
		out = binary.BigEndian.AppendUint16(out, uint16(p.Settings.WaveOffset))
	}
	if version >= 10 {
		o := p.Settings.Overlay
		for _, field := range []string{o.Position, o.Material, o.Surface, o.Text, o.Accent} {
			write(field)
		}
		out = append(out, byte(o.Opacity), byte(o.Blur), byte(o.Dim))
	}
	if version >= 11 {
		o := p.Settings.Overlay
		var inherit byte
		if o.UseLauncherAccent {
			inherit = 1
		}
		out = append(out, byte(o.Scale), byte(o.Rounding), inherit)
		out = binary.BigEndian.AppendUint16(out, uint16(o.Width))
	}
	if version >= 12 {
		write(p.Settings.GlintColor)
		write(p.Settings.ParticleColor)
		for _, value := range []int{p.Settings.GlintCount, p.Settings.GlintSize, p.Settings.GlintStrength, p.Settings.GlintSpeed,
			p.Settings.ParticleCount, p.Settings.ParticleMinSize, p.Settings.ParticleMaxSize, p.Settings.ParticleOpacity,
			p.Settings.ParticleFade, p.Settings.ParticleDepth} {
			out = binary.BigEndian.AppendUint16(out, uint16(value))
		}
		out = binary.BigEndian.AppendUint16(out, uint16(int16(p.Settings.ParticleSpeedX)))
		out = binary.BigEndian.AppendUint16(out, uint16(int16(p.Settings.ParticleSpeedY)))
		var effects byte
		if p.Settings.GlintsEnabled {
			effects |= 1
		}
		if p.Settings.ParticlesEnabled {
			effects |= 2
		}
		out = append(out, effects)
	}
	if version >= 13 {
		if p.Settings.WaveStyle == "pixel" {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	if version >= 14 {
		write(p.Settings.ProfileWaveColor)
		var disabled byte
		if p.Settings.ProfileWaveOff {
			disabled = 1
		}
		out = append(out, disabled, byte(p.Settings.ProfileWaveOpacity), byte(p.Settings.ProfileWaveHeight))
		if version >= 15 {
			line := byte(0)
			if p.Settings.ProfileWaveLine {
				line = 1
			}
			out = append(out, line)
		}
		if version >= 16 {
			out = append(out, byte(p.Settings.ProfileWaveAlpha), byte(p.Settings.ProfileWaveTrail))
		}
	}
	if version >= 17 {
		o := p.Settings.Overlay
		hidden := byte(0)
		if o.HideWelcome {
			hidden = 1
		}
		out = append(out, byte(o.ControlOpacity), hidden, byte(o.MiniPlayer))
	}
	if version >= 18 {
		snow := byte(0)
		if p.Settings.ParticlesSnow {
			snow = 1
		}
		out = append(out, snow, byte(p.Settings.SnowSway))
	}
	if version >= 19 {
		out = append(out, byte(presetIndex(homeMascots[:], p.Settings.HomeMascot)), byte(presetIndex(mascotAnimations[:], p.Settings.MascotAnimation)))
	}
	if version >= 20 {
		speeds := mascotSpeedValues(&p.Settings.MascotAnimationSpeeds)
		if version == 20 {
			speeds = speeds[:4]
		}
		for _, speed := range speeds {
			out = append(out, byte(*speed))
		}
	}
	if version >= 21 {
		out = binary.BigEndian.AppendUint32(out, uint32(len(p.Mascot)))
		out = append(out, p.Mascot...)
	}
	return out, nil
}

type decoder struct {
	data []byte
	bad  bool
}

func (d *decoder) take(n int) []byte {
	if n < 0 || n > len(d.data) {
		d.bad = true
		return nil
	}
	out := d.data[:n]
	d.data = d.data[n:]
	return out
}
func (d *decoder) text() string {
	n := d.take(1)
	if n == nil {
		return ""
	}
	return string(d.take(int(n[0])))
}
func (d *decoder) asset(maximum int) []byte {
	n := d.take(4)
	if n == nil {
		return nil
	}
	size := int(binary.BigEndian.Uint32(n))
	if size < 0 || size > maximum {
		d.bad = true
		return nil
	}
	return d.take(size)
}

func decode(data []byte, version int) (Package, error) {
	d := decoder{data: data}
	p := Package{Name: d.text(), Settings: Default(), FormatVersion: version}
	for _, token := range tokens(&p.Settings) {
		*token = d.text()
	}
	for _, value := range numbers(&p.Settings) {
		if raw := d.take(2); raw != nil {
			*value = int(binary.BigEndian.Uint16(raw))
		}
	}
	if flags := d.take(1); flags != nil && flags[0]&0xf0 == 0 {
		for i, on := range switches(&p.Settings) {
			*on = flags[0]&(1<<i) != 0
		}
	} else {
		d.bad = true
	}
	p.Background, p.Font, p.Icon = d.asset(MaxBackground), d.asset(MaxFont), d.asset(MaxIcon)
	if version >= 2 {
		for _, value := range extendedNumbers(&p.Settings) {
			if raw := d.take(2); raw != nil {
				*value = int(binary.BigEndian.Uint16(raw))
			}
		}
	}
	if version >= 3 {
		for _, color := range sectionColors(&p.Settings) {
			*color = d.text()
		}
	}
	if version >= 4 {
		for _, value := range navigationNumbers(&p.Settings) {
			if raw := d.take(2); raw != nil {
				*value = int(binary.BigEndian.Uint16(raw))
			}
		}
	}
	if version >= 5 {
		if raw := d.take(2); raw != nil {
			p.Settings.BackgroundEdgeBlur = int(binary.BigEndian.Uint16(raw))
		}
	}
	if version >= 6 {
		p.CreatorVersion = d.text()
		if version == 6 && p.CreatorVersion == "" {
			d.bad = true
		}
	}
	if version >= 7 {
		for _, value := range backgroundFilterNumbers(&p.Settings) {
			if raw := d.take(2); raw != nil {
				*value = int(binary.BigEndian.Uint16(raw))
			}
		}
	}
	if version >= 8 {
		p.Settings.BackgroundEffect = d.text()
		p.Settings.WaveColor = d.text()
		for _, value := range waveNumbers(&p.Settings) {
			if raw := d.take(2); raw != nil {
				*value = int(binary.BigEndian.Uint16(raw))
			}
		}
	}
	if version >= 9 {
		if raw := d.take(2); raw != nil {
			p.Settings.WaveOffset = int(binary.BigEndian.Uint16(raw))
		}
	}
	if version >= 10 {
		o := &p.Settings.Overlay
		o.Position, o.Material, o.Surface, o.Text, o.Accent = d.text(), d.text(), d.text(), d.text(), d.text()
		if raw := d.take(3); raw != nil {
			o.Opacity, o.Blur, o.Dim = int(raw[0]), int(raw[1]), int(raw[2])
		}
	}
	if version >= 11 {
		if raw := d.take(5); raw != nil {
			o := &p.Settings.Overlay
			o.Scale, o.Rounding = int(raw[0]), int(raw[1])
			o.UseLauncherAccent = raw[2] == 1
			o.Width = int(binary.BigEndian.Uint16(raw[3:]))
			if raw[2] > 1 {
				return Package{}, errFormat
			}
		}
	}
	if version >= 12 {
		p.Settings.GlintColor, p.Settings.ParticleColor = d.text(), d.text()
		values := []*int{&p.Settings.GlintCount, &p.Settings.GlintSize, &p.Settings.GlintStrength, &p.Settings.GlintSpeed,
			&p.Settings.ParticleCount, &p.Settings.ParticleMinSize, &p.Settings.ParticleMaxSize, &p.Settings.ParticleOpacity,
			&p.Settings.ParticleFade, &p.Settings.ParticleDepth}
		for _, value := range values {
			if raw := d.take(2); raw != nil {
				*value = int(binary.BigEndian.Uint16(raw))
			}
		}
		for _, value := range []*int{&p.Settings.ParticleSpeedX, &p.Settings.ParticleSpeedY} {
			if raw := d.take(2); raw != nil {
				*value = int(int16(binary.BigEndian.Uint16(raw)))
			}
		}
		if raw := d.take(1); raw != nil && raw[0]&^byte(3) == 0 {
			p.Settings.GlintsEnabled = raw[0]&1 != 0
			p.Settings.ParticlesEnabled = raw[0]&2 != 0
		} else {
			d.bad = true
		}
	}
	if version >= 13 {
		if raw := d.take(1); raw != nil {
			switch raw[0] {
			case 0:
				p.Settings.WaveStyle = "smooth"
			case 1:
				p.Settings.WaveStyle = "pixel"
			default:
				d.bad = true
			}
		}
	}
	if version >= 14 {
		p.Settings.ProfileWaveColor = d.text()
		if raw := d.take(3); raw != nil && raw[0] <= 1 {
			p.Settings.ProfileWaveOff = raw[0] == 1
			p.Settings.ProfileWaveOpacity = int(raw[1])
			p.Settings.ProfileWaveHeight = int(raw[2])
		} else {
			d.bad = true
		}
	}
	if version >= 15 {
		if raw := d.take(1); raw != nil && (raw[0] == 1 || version >= 16 && raw[0] == 0) {
			p.Settings.ProfileWaveLine = raw[0] == 1
		} else {
			d.bad = true
		}
	}
	if version >= 16 {
		if raw := d.take(2); raw != nil {
			p.Settings.ProfileWaveAlpha = int(raw[0])
			p.Settings.ProfileWaveTrail = int(raw[1])
		}
	}
	if version >= 17 {
		if raw := d.take(3); raw != nil && raw[1] <= 1 {
			p.Settings.Overlay.ControlOpacity = int(raw[0])
			p.Settings.Overlay.HideWelcome = raw[1] == 1
			p.Settings.Overlay.MiniPlayer = int(raw[2])
		} else {
			d.bad = true
		}
	}
	if version >= 18 {
		if raw := d.take(2); raw != nil && raw[0] <= 1 {
			p.Settings.ParticlesSnow = raw[0] == 1
			p.Settings.SnowSway = int(raw[1])
		} else {
			d.bad = true
		}
	}
	if version >= 19 {
		if raw := d.take(2); raw != nil && int(raw[0]) < len(homeMascots) && int(raw[1]) < len(mascotAnimations) && (version >= 21 || raw[0] < 7 && raw[1] < 4) {
			p.Settings.HomeMascot, p.Settings.MascotAnimation = homeMascots[raw[0]], mascotAnimations[raw[1]]
		} else {
			d.bad = true
		}
	}
	if version >= 20 {
		speeds := mascotSpeedValues(&p.Settings.MascotAnimationSpeeds)
		if version == 20 {
			speeds = speeds[:4]
		}
		if raw := d.take(len(speeds)); raw != nil {
			for i, speed := range speeds {
				*speed = int(raw[i])
			}
		}
	}
	if version >= 21 {
		p.Mascot = d.asset(MaxMascot)
	}
	p.Settings = p.Settings.WithSupportedFont()
	if d.bad || len(d.data) != 0 || version < 7 && p.Settings.BackgroundSaturation > 180 {
		return Package{}, errFormat
	}
	if err := validate(p); err != nil {
		return Package{}, err
	}
	return p, nil
}

func validate(p Package) error {
	if p.CreatorVersion != "" && !ValidCreatorVersion(p.CreatorVersion) {
		return errFormat
	}
	settings := p.Settings
	if settings.MascotFile != "" || (settings.HomeMascot == "custom") != (len(p.Mascot) > 0) {
		return errSettings
	}
	if len(p.Mascot) > 0 {
		ext, err := MascotExtension(p.Mascot)
		if err != nil {
			return err
		}
		settings.MascotFile = "00000000000000000000000000000000" + ext
	}
	if !ValidName(p.Name) || settings.Background != "" || settings.FontFile != "" || (settings.Font == "custom") != (len(p.Font) != 0) {
		return errSettings
	}
	if len(p.Font) > 0 {
		settings.FontFile = "00000000000000000000000000000000.ttf"
	}
	if !settings.Valid() {
		return errSettings
	}
	for _, asset := range []struct {
		data          []byte
		side, maximum int
	}{
		{p.Background, 2560, MaxBackground},
		{p.Icon, 256, MaxIcon},
	} {
		if len(asset.data) == 0 {
			continue
		}
		if !validPNG(asset.data, asset.side, asset.maximum) {
			return errors.New("Изображение в оформлении повреждено или имеет недопустимый формат")
		}
	}
	if len(p.Font) > 0 && !validTrueType(p.Font) {
		return errors.New("В оформлении повреждён или не поддерживается шрифт TrueType")
	}
	return nil
}

// PreparePNG encodes one frame as PNG, discarding original chunks and extra
// bytes. Only static PNG may be signed or imported.
func PreparePNG(data []byte, icon bool) ([]byte, error) {
	if icon {
		return normalizePNG(data, 256, MaxIcon, false)
	}
	return PrepareBackgroundPNG(data, MaxBackground)
}

func PrepareBackgroundPNG(data []byte, maximum int) ([]byte, error) {
	return normalizePNG(data, 2560, min(maximum, MaxBackground), true)
}

func fitsImage(cfg image.Config, side int) bool {
	return cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= side && cfg.Height <= side && cfg.Width*cfg.Height <= 5_760_000
}

func validPNG(data []byte, side, maximum int) bool {
	if len(data) < 8 || len(data) > maximum || string(data[:8]) != "\x89PNG\r\n\x1a\n" {
		return false
	}
	rest := data[8:]
	for chunks := 0; chunks < 4096 && len(rest) >= 12; chunks++ {
		n := uint64(binary.BigEndian.Uint32(rest[:4]))
		if n > uint64(len(rest)-12) {
			return false
		}
		kind := string(rest[4:8])
		if (chunks == 0) != (kind == "IHDR") {
			return false
		}
		rest = rest[n+12:]
		switch kind {
		case "IHDR", "PLTE", "tRNS", "IDAT":
		case "IEND":
			if n != 0 || len(rest) != 0 {
				return false
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(data))
			if err != nil || !fitsImage(cfg, side) {
				return false
			}
			_, err = png.Decode(bytes.NewReader(data))
			return err == nil
		default:
			return false // No metadata, external references or animation chunks.
		}
	}
	return false
}

func normalizePNG(data []byte, side, maximum int, resize bool) ([]byte, error) {
	bad := errors.New("Не удалось подготовить изображение. Проверь формат PNG, JPEG, WebP или GIF и размер файла.")
	sourceLimit := maximum
	if resize {
		sourceLimit = MaxBackgroundSource
	}
	if len(data) == 0 || len(data) > sourceLimit {
		return nil, bad
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 16_384 ||
		cfg.Height > 16_384 || int64(cfg.Width)*int64(cfg.Height) > 64_000_000 {
		return nil, bad
	}
	if !resize && !fitsImage(cfg, side) {
		return nil, bad
	}
	switch format {
	case "png", "jpeg", "webp", "gif":
	default:
		return nil, bad
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, bad
	}
	canvas := image.Rect(0, 0, cfg.Width, cfg.Height)
	if !img.Bounds().In(canvas) {
		return nil, bad
	}
	if img.Bounds() != canvas {
		frame := image.NewNRGBA(canvas)
		draw.Draw(frame, img.Bounds(), img, img.Bounds().Min, draw.Src)
		img = frame
	}
	width, height := cfg.Width, cfg.Height
	if !fitsImage(cfg, side) {
		scale := math.Min(float64(side)/float64(max(width, height)), math.Sqrt(5_760_000/float64(width*height)))
		width, height = max(1, int(float64(width)*scale)), max(1, int(float64(height)*scale))
	}
	for {
		frame := img
		if width != cfg.Width || height != cfg.Height {
			scaled := image.NewNRGBA(image.Rect(0, 0, width, height))
			imagedraw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, img.Bounds(), draw.Src, nil)
			frame = scaled
		}
		var output bytes.Buffer
		if err = png.Encode(&output, frame); err != nil {
			return nil, bad
		}
		if output.Len() <= maximum {
			return output.Bytes(), nil
		}
		if !resize || max(width, height) <= 256 {
			return nil, errors.New("После обработки изображение всё ещё слишком велико для экспорта оформления.")
		}
		scale := min(.85, .96*math.Sqrt(float64(maximum)/float64(output.Len())))
		width, height = max(1, int(float64(width)*scale)), max(1, int(float64(height)*scale))
	}
}

// Only standalone TrueType outlines, with a bounded, non-overlapping table
// directory. Reject embedded SVG/bitmaps and all unrecognized tables.
func validTrueType(data []byte) bool {
	if len(data) < 12 || len(data) > MaxFont || binary.BigEndian.Uint32(data[:4]) != 0x00010000 {
		return false
	}
	count := int(binary.BigEndian.Uint16(data[4:6]))
	end := 12 + 16*count
	if count < 9 || count > 32 || end > len(data) {
		return false
	}
	type span struct{ lo, hi uint64 }
	found := map[string]span{}
	for i := 12; i < end; i += 16 {
		tag := string(data[i : i+4])
		switch tag {
		case "cmap", "head", "hhea", "hmtx", "maxp", "name", "OS/2", "post", "glyf", "loca", "FFTM",
			"cvt ", "fpgm", "prep", "gasp", "kern", "GDEF", "GPOS", "GSUB", "BASE", "DSIG":
		default:
			return false
		}
		lo := uint64(binary.BigEndian.Uint32(data[i+8 : i+12]))
		hi := lo + uint64(binary.BigEndian.Uint32(data[i+12:i+16]))
		if _, exists := found[tag]; exists || lo < uint64(end) || lo%4 != 0 || hi > uint64(len(data)) {
			return false
		}
		if tag == "FFTM" && (hi-lo != 28 || binary.BigEndian.Uint32(data[lo:lo+4]) != 1) {
			return false
		}
		for _, prior := range found {
			if lo < prior.hi && prior.lo < hi {
				return false
			}
		}
		found[tag] = span{lo, hi}
	}
	for tag, minimum := range map[string]uint64{"cmap": 4, "head": 54, "hhea": 36, "hmtx": 4, "maxp": 32, "name": 6, "post": 32, "glyf": 1, "loca": 4} {
		entry := found[tag]
		if entry.hi-entry.lo < minimum {
			return false
		}
	}
	head, maxp, loca, glyf := found["head"], found["maxp"], found["loca"], found["glyf"]
	if binary.BigEndian.Uint32(data[head.lo+12:head.lo+16]) != 0x5f0f3cf5 ||
		binary.BigEndian.Uint32(data[maxp.lo:maxp.lo+4]) != 0x00010000 {
		return false
	}
	count = int(binary.BigEndian.Uint16(data[maxp.lo+4:maxp.lo+6])) + 1
	var width uint64
	switch binary.BigEndian.Uint16(data[head.lo+50 : head.lo+52]) {
	case 0:
		width = 2
	case 1:
		width = 4
	default:
		return false
	}
	if uint64(count)*width != loca.hi-loca.lo {
		return false
	}
	var previous uint64
	for i := loca.lo; i < loca.hi; i += width {
		var offset uint64
		if width == 2 {
			offset = 2 * uint64(binary.BigEndian.Uint16(data[i:i+2]))
		} else {
			offset = uint64(binary.BigEndian.Uint32(data[i : i+4]))
		}
		if offset < previous || offset > glyf.hi-glyf.lo {
			return false
		}
		previous = offset
	}
	return true
}
