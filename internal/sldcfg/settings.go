package sldcfg

import (
	"fmt"
	"regexp"
)

var backgroundFile = regexp.MustCompile(`^[0-9a-f]{32}\.(png|jpg|jpeg|webp|gif|mp4|webm)$`)
var appearanceFontFile = regexp.MustCompile(`^[0-9a-f]{32}\.(ttf|otf|woff|woff2)$`)
var themeColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type OverlayAppearance struct {
	Position          string `json:"position"`
	Material          string `json:"material"`
	Surface           string `json:"surface"`
	Text              string `json:"text"`
	Accent            string `json:"accent"`
	Opacity           int    `json:"opacity"`
	Blur              int    `json:"blur"`
	Dim               int    `json:"dim"`
	Scale             int    `json:"scale"`
	Width             int    `json:"width"`
	Rounding          int    `json:"rounding"`
	ControlOpacity    int    `json:"controlOpacity"`
	HideWelcome       bool   `json:"hideWelcome"`
	MiniPlayer        int    `json:"miniPlayer"`
	UseLauncherAccent bool   `json:"useLauncherAccent"`
}

func DefaultOverlay() OverlayAppearance {
	return OverlayAppearance{Position: "top", Material: "acrylic", Surface: "#101012", Text: "#ededed", Accent: "#d2d2d2", Opacity: 65, Blur: 24, Dim: 28}
}

func (p OverlayAppearance) Valid() bool {
	return (p.Position == "top" || p.Position == "right" || p.Position == "bottom") &&
		(p.Material == "acrylic" || p.Material == "tint" || p.Material == "solid") &&
		themeColor.MatchString(p.Surface) && themeColor.MatchString(p.Text) && themeColor.MatchString(p.Accent) &&
		p.Opacity >= 0 && p.Opacity <= 100 && p.Blur >= 0 && p.Blur <= 24 && p.Dim >= 0 && p.Dim <= 100 &&
		(p.Scale == 0 || p.Scale >= 75 && p.Scale <= 125) &&
		(p.Width == 0 || p.Width >= 350 && p.Width <= 520) &&
		(p.Rounding == 0 || p.Rounding >= 4 && p.Rounding <= 28) &&
		(p.ControlOpacity == 0 || p.ControlOpacity >= 25 && p.ControlOpacity <= 100) &&
		p.MiniPlayer >= 0 && p.MiniPlayer <= 3
}

func (p OverlayAppearance) WithCurrentDefaults() OverlayAppearance {
	defaults := DefaultOverlay()
	if p.Surface == "#121214" && p.Accent == "#8ec5a2" {
		p.Surface, p.Accent = defaults.Surface, defaults.Accent
		if p.Material == "acrylic" && p.Opacity == 75 && p.Blur == 8 && p.Dim == 40 {
			p.Opacity, p.Blur, p.Dim = defaults.Opacity, defaults.Blur, defaults.Dim
		}
	}
	previous := p.Surface == "#181818" && p.Opacity == 72 && p.Blur == 21 && (p.Dim == 21 || p.Dim == 18)
	legacy := (p.Surface == "#181818" || p.Surface == defaults.Surface) && p.Dim == 18 &&
		(p.Opacity == 88 && p.Blur == 14 || p.Opacity == defaults.Opacity && p.Blur == defaults.Blur)
	if p.Material == "acrylic" && p.Text == defaults.Text && p.Accent == defaults.Accent && (previous || legacy) {
		p.Surface = defaults.Surface
		p.Opacity, p.Blur, p.Dim = defaults.Opacity, defaults.Blur, defaults.Dim
	}
	return p
}

func (p OverlayAppearance) RendererSettings(launcherAccent string) string {
	p = p.WithCurrentDefaults()
	accent := p.Accent
	if p.UseLauncherAccent && themeColor.MatchString(launcherAccent) {
		accent = launcherAccent
	}
	welcomeHidden := 0
	if p.HideWelcome {
		welcomeHidden = 1
	}
	return fmt.Sprintf("%s,%s,%s,%s,%s,%d,%d,%d,%d,%d,%d,%d,%d,%d",
		p.Position, p.Material, p.Surface, p.Text, accent, p.Opacity, p.Blur, p.Dim, p.Scale, p.Width, p.Rounding,
		p.ControlOpacity, welcomeHidden, p.MiniPlayer)
}

// The ordinal values are frozen in SLD19. Append new presets rather than reordering.
var homeMascots = [...]string{"ascii", "hidden", "steve", "alex", "creeper", "enderman", "pig", "custom"}
var mascotFile = regexp.MustCompile(`^[0-9a-f]{32}\.(png|gif)$`)
var mascotAnimations = [...]string{"idle", "braindance", "spin", "walk", "hop", "float", "look", "stretch"}

func presetIndex(presets []string, value string) int {
	for i, preset := range presets {
		if preset == value {
			return i
		}
	}
	return -1
}

// MascotAnimationSpeeds stores independent percentage preferences, ordered as
// Idle, Braindance, Spin, Walk in v20, followed by Hop, Float, Look, Stretch in v21.
type MascotAnimationSpeeds struct {
	Idle       int `json:"idle"`
	Braindance int `json:"braindance"`
	Spin       int `json:"spin"`
	Walk       int `json:"walk"`
	Hop        int `json:"hop"`
	Float      int `json:"float"`
	Look       int `json:"look"`
	Stretch    int `json:"stretch"`
}

func DefaultMascotAnimationSpeeds() MascotAnimationSpeeds {
	return MascotAnimationSpeeds{Idle: 100, Braindance: 100, Spin: 100, Walk: 100, Hop: 100, Float: 100, Look: 100, Stretch: 100}
}

func mascotSpeedValues(p *MascotAnimationSpeeds) []*int {
	return []*int{&p.Idle, &p.Braindance, &p.Spin, &p.Walk, &p.Hop, &p.Float, &p.Look, &p.Stretch}
}

func validMascotSpeed(speed int) bool { return speed >= 50 && speed <= 200 && speed%10 == 0 }

func (p MascotAnimationSpeeds) valid() bool {
	for _, speed := range mascotSpeedValues(&p) {
		if !validMascotSpeed(*speed) {
			return false
		}
	}
	return true
}

type Appearance struct {
	MascotAnimationSpeeds MascotAnimationSpeeds `json:"mascotAnimationSpeeds"`

	MascotFile           string            `json:"mascotFile"`
	HomeMascot           string            `json:"homeMascot"`
	MascotAnimation      string            `json:"mascotAnimation"`
	Overlay              OverlayAppearance `json:"overlay"`
	FontFile             string            `json:"fontFile"`
	BorderWidth          int               `json:"borderWidth"`
	BorderOpacity        int               `json:"borderOpacity"`
	Shadow               string            `json:"shadow"`
	ShadowStrength       int               `json:"shadowStrength"`
	Vignette             int               `json:"vignette"`
	Grain                int               `json:"grain"`
	GradientStyle        string            `json:"gradientStyle"`
	GradientShape        string            `json:"gradientShape"`
	GradientAngle        int               `json:"gradientAngle"`
	GradientOpacity      int               `json:"gradientOpacity"`
	GradientStart        string            `json:"gradientStart"`
	GradientMiddle       string            `json:"gradientMiddle"`
	GradientEnd          string            `json:"gradientEnd"`
	BarColor             string            `json:"barColor"`
	MutedColor           string            `json:"mutedColor"`
	NavColor             string            `json:"navColor"`
	NavText              string            `json:"navText"`
	NavActive            string            `json:"navActive"`
	NavOpacity           int               `json:"navOpacity"`
	NavBlur              int               `json:"navBlur"`
	NavHeight            int               `json:"navHeight"`
	NavTabWidth          int               `json:"navTabWidth"`
	NavTabHeight         int               `json:"navTabHeight"`
	NavTabRadius         int               `json:"navTabRadius"`
	NavTabGap            int               `json:"navTabGap"`
	NavTextSize          int               `json:"navTextSize"`
	ProfileColor         string            `json:"profileColor"`
	ProfileText          string            `json:"profileText"`
	ProfileControl       string            `json:"profileControl"`
	ProfileChartGame     string            `json:"profileChartGame,omitempty"`
	ProfileChartLauncher string            `json:"profileChartLauncher,omitempty"`
	ProfileGradientOff   bool              `json:"profileGradientOff"`
	ProfileWaveLine      bool              `json:"profileWaveLine"`
	ProfileWaveOff       bool              `json:"profileWaveOff"`
	ProfileWaveColor     string            `json:"profileWaveColor"`
	ProfileWaveOpacity   int               `json:"profileWaveOpacity"`
	ProfileWaveAlpha     int               `json:"profileWaveAlpha"` // 0 uses default, otherwise percent + 1.
	ProfileWaveTrail     int               `json:"profileWaveTrail"` // 0 follows the background, otherwise percent + 1.
	ProfileWaveHeight    int               `json:"profileWaveHeight"`
	Theme                string            `json:"theme"`
	Font                 string            `json:"font"`
	Accent               string            `json:"accent"`
	Opacity              int               `json:"opacity"`
	Blur                 int               `json:"blur"`
	Radius               int               `json:"radius"`
	Dim                  int               `json:"dim"`
	Fit                  string            `json:"fit"`
	Gradient             bool              `json:"gradient"`
	Animate              bool              `json:"animate"`
	Background           string            `json:"background"`
	CanvasColor          string            `json:"canvasColor"`
	PanelColor           string            `json:"panelColor"`
	TextColor            string            `json:"textColor"`
	Position             string            `json:"position"`
	Compact              bool              `json:"compact"`
	Borders              bool              `json:"borders"`
	TextScale            int               `json:"textScale"`
	TextWeight           int               `json:"textWeight"`
	ButtonRadius         int               `json:"buttonRadius"`
	BackgroundBlur       int               `json:"backgroundBlur"`
	BackgroundEdgeBlur   int               `json:"videoEdgeBlur"` // Preserve settings from the video-only editor.
	BackgroundSaturation int               `json:"backgroundSaturation"`
	BackgroundZoom       int               `json:"backgroundZoom"`
	BackgroundBrightness int               `json:"backgroundBrightness"`
	BackgroundContrast   int               `json:"backgroundContrast"`
	BackgroundHue        int               `json:"backgroundHue"`
	BackgroundGrayscale  int               `json:"backgroundGrayscale"`
	BackgroundSepia      int               `json:"backgroundSepia"`
	BackgroundOpacity    int               `json:"backgroundOpacity"`
	GradientX            int               `json:"gradientX"`
	GradientY            int               `json:"gradientY"`
	GradientSize         int               `json:"gradientSize"`
	MotionSpeed          int               `json:"motionSpeed"`
	BackgroundEffect     string            `json:"backgroundEffect"`
	WaveColor            string            `json:"waveColor"`
	WaveStyle            string            `json:"waveStyle"`
	WaveIntensity        int               `json:"waveIntensity"`
	WaveAmplitude        int               `json:"waveAmplitude"`
	WaveTrail            int               `json:"waveTrail"`
	WaveOffset           int               `json:"waveOffset"`
	GlintsEnabled        bool              `json:"glintsEnabled"`
	GlintCount           int               `json:"glintCount"`
	GlintSize            int               `json:"glintSize"`
	GlintStrength        int               `json:"glintStrength"`
	GlintSpeed           int               `json:"glintSpeed"`
	GlintColor           string            `json:"glintColor"`
	ParticlesSnow        bool              `json:"particlesSnow"`
	SnowSway             int               `json:"snowSway"`
	ParticlesEnabled     bool              `json:"particlesEnabled"`
	ParticleCount        int               `json:"particleCount"`
	ParticleMinSize      int               `json:"particleMinSize"`
	ParticleMaxSize      int               `json:"particleMaxSize"`
	ParticleOpacity      int               `json:"particleOpacity"`
	ParticleFade         int               `json:"particleFade"`
	ParticleSpeedX       int               `json:"particleSpeedX"`
	ParticleSpeedY       int               `json:"particleSpeedY"`
	ParticleDepth        int               `json:"particleDepth"`
	ParticleColor        string            `json:"particleColor"`
}

func Default() Appearance {
	return Appearance{MascotAnimationSpeeds: DefaultMascotAnimationSpeeds(), HomeMascot: homeMascots[0], MascotAnimation: mascotAnimations[0], Overlay: DefaultOverlay(), Theme: "original", Font: "default", Accent: "#ededed", BorderWidth: 1, BorderOpacity: 8, Shadow: "off", ShadowStrength: 40, GradientStyle: "classic", GradientShape: "linear",
		GradientAngle: 145, GradientOpacity: 45, GradientStart: "#6142a5", GradientMiddle: "#3957a2", GradientEnd: "#151329",
		BarColor: "#101010", MutedColor: "#a0a0a0",
		NavOpacity: 100, NavHeight: 55, NavTabWidth: 130, NavTabHeight: 39, NavTabRadius: 11, NavTabGap: 52, NavTextSize: 15,
		Opacity: 100, Radius: 14, Dim: 45, Fit: "cover", Gradient: true, Animate: true, CanvasColor: "#090909", PanelColor: "#191919", TextColor: "#ededed", Position: "center",
		TextScale: 100, TextWeight: 600, ButtonRadius: 10, BackgroundSaturation: 100, BackgroundZoom: 100, BackgroundBrightness: 100, BackgroundContrast: 100, BackgroundOpacity: 100, GradientX: 12, GradientY: 48, GradientSize: 100, MotionSpeed: 50,
		BackgroundEffect: "gradient", WaveColor: "#ffffff", WaveStyle: "smooth", WaveIntensity: 100, WaveAmplitude: 100, WaveTrail: 50,
		GlintsEnabled: false, GlintCount: 5, GlintSize: 110, GlintStrength: 24, GlintSpeed: 22, GlintColor: "#a9c7ff",
		ParticlesEnabled: true, SnowSway: 40, ParticleCount: 54, ParticleMinSize: 1, ParticleMaxSize: 4, ParticleOpacity: 36, ParticleFade: 100,
		ParticleSpeedX: -18, ParticleSpeedY: 0, ParticleDepth: 70, ParticleColor: "#e1ebff"}
}

// WithSupportedFont maps the retired TEST font to the default font.
func (p Appearance) WithSupportedFont() Appearance {
	if p.Font == "pixelify" {
		p.Font = Default().Font
	}
	return p
}

// WithSupportedHomeMascot repairs only local mascot preferences.
// Imported packages must pass exact preset validation without repair.
func (p Appearance) WithSupportedHomeMascot() Appearance {
	if p.HomeMascot != "custom" || !mascotFile.MatchString(p.MascotFile) {
		p.MascotFile = ""
	}
	if presetIndex(homeMascots[:], p.HomeMascot) < 0 || (p.HomeMascot == "custom" && p.MascotFile == "") {
		p.HomeMascot = homeMascots[0]
	}
	if presetIndex(mascotAnimations[:], p.MascotAnimation) < 0 {
		p.MascotAnimation = mascotAnimations[0]
	}
	for _, speed := range mascotSpeedValues(&p.MascotAnimationSpeeds) {
		if !validMascotSpeed(*speed) {
			*speed = DefaultMascotAnimationSpeeds().Idle
		}
	}
	return p
}

func (p Appearance) Valid() bool {
	if p.HomeMascot == "custom" && !mascotFile.MatchString(p.MascotFile) || p.HomeMascot != "custom" && p.MascotFile != "" {
		return false
	}
	if presetIndex(homeMascots[:], p.HomeMascot) < 0 || presetIndex(mascotAnimations[:], p.MascotAnimation) < 0 || !p.MascotAnimationSpeeds.valid() {
		return false
	}
	if p.ProfileWaveAlpha < 0 || p.ProfileWaveAlpha > 101 || p.ProfileWaveTrail < 0 || p.ProfileWaveTrail > 101 {
		return false
	}
	if p.ProfileWaveOpacity < 0 || p.ProfileWaveOpacity > 150 || p.ProfileWaveHeight < 0 || p.ProfileWaveHeight > 140 {
		return false
	}
	if p.ProfileWaveColor != "" && !themeColor.MatchString(p.ProfileWaveColor) {
		return false
	}
	for _, color := range []string{p.NavColor, p.NavText, p.NavActive, p.ProfileColor, p.ProfileText, p.ProfileControl, p.ProfileChartGame, p.ProfileChartLauncher} {
		if color != "" && !themeColor.MatchString(color) {
			return false
		}
	}
	return p.Overlay.Valid() && (p.Theme == "original" || p.Theme == "slate" || p.Theme == "midnight" || p.Theme == "warm") &&
		(p.Font == "default" || p.Font == "segoe" || p.Font == "arial" || p.Font == "georgia" || p.Font == "mono" || p.Font == "verdana" || p.Font == "calibri" || (p.Font == "custom" && p.FontFile != "")) &&
		themeColor.MatchString(p.Accent) && themeColor.MatchString(p.CanvasColor) &&
		themeColor.MatchString(p.PanelColor) && themeColor.MatchString(p.TextColor) &&
		(p.Position == "center" || p.Position == "top" || p.Position == "bottom" || p.Position == "left" || p.Position == "right") &&
		p.Opacity >= 35 && p.Opacity <= 100 && p.Blur >= 0 && p.Blur <= 30 && p.Radius >= 0 && p.Radius <= 32 &&
		p.Dim >= 0 && p.Dim <= 90 && (p.Fit == "cover" || p.Fit == "contain" || p.Fit == "fill") &&
		(p.Background == "" || backgroundFile.MatchString(p.Background)) &&
		(p.FontFile == "" || appearanceFontFile.MatchString(p.FontFile)) &&
		themeColor.MatchString(p.BarColor) && themeColor.MatchString(p.MutedColor) &&
		themeColor.MatchString(p.GradientStart) && themeColor.MatchString(p.GradientMiddle) && themeColor.MatchString(p.GradientEnd) &&
		(p.GradientStyle == "classic" || p.GradientStyle == "aurora" || p.GradientStyle == "ember" || p.GradientStyle == "ocean" || p.GradientStyle == "custom") &&
		(p.GradientShape == "linear" || p.GradientShape == "radial" || p.GradientShape == "conic") &&
		p.GradientAngle >= 0 && p.GradientAngle <= 360 && p.GradientOpacity >= 0 && p.GradientOpacity <= 100 &&
		p.Vignette >= 0 && p.Vignette <= 85 && p.Grain >= 0 && p.Grain <= 8 &&
		p.BorderWidth >= 1 && p.BorderWidth <= 2 && p.BorderOpacity >= 0 && p.BorderOpacity <= 50 &&
		(p.Shadow == "off" || p.Shadow == "soft" || p.Shadow == "glow") && p.ShadowStrength >= 0 && p.ShadowStrength <= 100 &&
		p.TextScale >= 85 && p.TextScale <= 125 && p.TextWeight >= 400 && p.TextWeight <= 800 &&
		p.ButtonRadius >= 0 && p.ButtonRadius <= 24 && p.BackgroundBlur >= 0 && p.BackgroundBlur <= 24 &&
		p.BackgroundEdgeBlur >= 0 && p.BackgroundEdgeBlur <= 24 &&
		p.BackgroundSaturation >= 0 && p.BackgroundSaturation <= 250 && p.BackgroundZoom >= 100 && p.BackgroundZoom <= 150 &&
		p.BackgroundBrightness >= 30 && p.BackgroundBrightness <= 200 && p.BackgroundContrast >= 30 && p.BackgroundContrast <= 200 &&
		p.BackgroundHue >= 0 && p.BackgroundHue <= 360 && p.BackgroundGrayscale >= 0 && p.BackgroundGrayscale <= 100 &&
		p.BackgroundSepia >= 0 && p.BackgroundSepia <= 100 && p.BackgroundOpacity >= 0 && p.BackgroundOpacity <= 100 &&
		p.GradientX >= 0 && p.GradientX <= 100 && p.GradientY >= 0 && p.GradientY <= 100 &&
		p.GradientSize >= 50 && p.GradientSize <= 180 && p.MotionSpeed >= 10 && p.MotionSpeed <= 100 &&
		(p.BackgroundEffect == "wave" || p.BackgroundEffect == "gradient") && themeColor.MatchString(p.WaveColor) &&
		(p.WaveStyle == "smooth" || p.WaveStyle == "pixel") &&
		p.WaveIntensity >= 0 && p.WaveIntensity <= 130 && p.WaveAmplitude >= 0 && p.WaveAmplitude <= 160 && p.WaveTrail >= 0 && p.WaveTrail <= 100 &&
		p.WaveOffset >= 0 && p.WaveOffset <= 240 &&
		themeColor.MatchString(p.GlintColor) && p.GlintCount >= 0 && p.GlintCount <= 8 && p.GlintSize >= 20 && p.GlintSize <= 220 &&
		p.GlintStrength >= 0 && p.GlintStrength <= 100 && p.GlintSpeed >= 0 && p.GlintSpeed <= 100 &&
		themeColor.MatchString(p.ParticleColor) && p.ParticleCount >= 0 && p.ParticleCount <= 180 &&
		p.ParticleMinSize >= 1 && p.ParticleMinSize <= 16 && p.ParticleMaxSize >= p.ParticleMinSize && p.ParticleMaxSize <= 32 &&
		p.ParticleOpacity >= 0 && p.ParticleOpacity <= 100 && p.ParticleFade >= 0 && p.ParticleFade <= 100 &&
		p.ParticleSpeedX >= -100 && p.ParticleSpeedX <= 100 && p.ParticleSpeedY >= -100 && p.ParticleSpeedY <= 100 &&
		p.ParticleDepth >= 0 && p.ParticleDepth <= 100 && p.SnowSway >= 0 && p.SnowSway <= 100 &&
		p.NavOpacity >= 35 && p.NavOpacity <= 100 && p.NavBlur >= 0 && p.NavBlur <= 30 &&
		p.NavHeight >= 52 && p.NavHeight <= 76 && p.NavTabWidth >= 105 && p.NavTabWidth <= 175 &&
		p.NavTabHeight >= 28 && p.NavTabHeight <= 46 && p.NavTabRadius >= 0 && p.NavTabRadius <= 24 &&
		p.NavTabGap >= 8 && p.NavTabGap <= 86 && p.NavTextSize >= 12 && p.NavTextSize <= 20
}
