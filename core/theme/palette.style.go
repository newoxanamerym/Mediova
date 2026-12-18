package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Palette defines the color and surface tokens for Mediova's dark and light modes.
type Palette struct {
	Bg           string
	BgImage      string
	Text         string
	Muted        string
	Surface      string
	Surface2     string
	Border       string
	InputBg      string
	InputBorder  string
	InputShadow  string
	IconBtnBg    string
	IconBtnHover string
	IconBtnColor string
	CardBorder   string
	CardShadow   string
	MarqueeBg    string
	MarqueeColor string
	SelectedBg   string
	Accent       string
	AccentGrad   string
	AccentHover  string
	BadgeBg      string
	BadgeBorder  string
	BadgeText    string
	ErrorBg      string
	ErrorBorder  string
	ErrorText    string
	OverlayBg    string
}

var (
	DarkPalette = Palette{
		Bg:           "#020818",
		BgImage:      "url('/public/images/bg-dark.jpg')",
		Text:         "#f0f7ff",
		Muted:        "#94a3b8",
		Surface:      "rgba(7, 17, 42, 0.72)",
		Surface2:     "rgba(12, 26, 62, 0.72)",
		Border:       "rgba(56, 189, 248, 0.18)",
		InputBg:      "rgba(8, 20, 48, 0.82)",
		InputBorder:  "rgba(56, 189, 248, 0.28)",
		InputShadow:  "0 16px 40px rgba(0, 102, 255, 0.18)",
		IconBtnBg:    "rgba(56, 189, 248, 0.14)",
		IconBtnHover: "rgba(56, 189, 248, 0.26)",
		IconBtnColor: "#bae6fd",
		CardBorder:   "rgba(56, 189, 248, 0.2)",
		CardShadow:   "0 24px 60px rgba(0, 10, 35, 0.55)",
		MarqueeBg:    "rgba(6, 15, 38, 0.58)",
		MarqueeColor: "#cbd5e1",
		SelectedBg:   "rgba(0, 163, 255, 0.16)",
		Accent:       "#0ea5e9",
		AccentGrad:   "linear-gradient(135deg, #00d4ff 0%, #0066ff 100%)",
		AccentHover:  "linear-gradient(135deg, #38bdf8 0%, #0284c7 100%)",
		BadgeBg:      "rgba(14, 165, 233, 0.14)",
		BadgeBorder:  "rgba(56, 189, 248, 0.3)",
		BadgeText:    "#7dd3fc",
		ErrorBg:      "rgba(239, 68, 68, 0.12)",
		ErrorBorder:  "rgba(248, 113, 113, 0.35)",
		ErrorText:    "#fca5a5",
		OverlayBg:    "rgba(2, 6, 20, 0.76)",
	}

	LightPalette = Palette{
		Bg:           "#f4f9ff",
		BgImage:      "url('/public/images/bg-light.jpg')",
		Text:         "#0a1533",
		Muted:        "#475569",
		Surface:      "rgba(255, 255, 255, 0.84)",
		Surface2:     "rgba(241, 247, 255, 0.9)",
		Border:       "rgba(0, 102, 255, 0.14)",
		InputBg:      "rgba(255, 255, 255, 0.94)",
		InputBorder:  "rgba(0, 102, 255, 0.22)",
		InputShadow:  "0 14px 36px rgba(0, 102, 255, 0.1)",
		IconBtnBg:    "rgba(0, 102, 255, 0.08)",
		IconBtnHover: "rgba(0, 102, 255, 0.16)",
		IconBtnColor: "#1e40af",
		CardBorder:   "rgba(0, 102, 255, 0.14)",
		CardShadow:   "0 20px 50px rgba(15, 23, 42, 0.08)",
		MarqueeBg:    "rgba(255, 255, 255, 0.7)",
		MarqueeColor: "#334155",
		SelectedBg:   "rgba(0, 102, 255, 0.08)",
		Accent:       "#0066ff",
		AccentGrad:   "linear-gradient(135deg, #00b4ff 0%, #0057ff 100%)",
		AccentHover:  "linear-gradient(135deg, #0284c7 0%, #0044cc 100%)",
		BadgeBg:      "rgba(0, 102, 255, 0.08)",
		BadgeBorder:  "rgba(0, 102, 255, 0.2)",
		BadgeText:    "#0057ff",
		ErrorBg:      "rgba(239, 68, 68, 0.08)",
		ErrorBorder:  "rgba(239, 68, 68, 0.3)",
		ErrorText:    "#b91c1c",
		OverlayBg:    "rgba(10, 21, 51, 0.52)",
	}

	spinKF = goxstyles.DefineKeyframes("mediovaSpin", map[string]goxstyles.Style{
		"to": {Transform: "rotate(360deg)"},
	})

	spinRevKF = goxstyles.DefineKeyframes("mediovaSpinRev", map[string]goxstyles.Style{
		"to": {Transform: "rotate(-360deg)"},
	})

	overlayInKF = goxstyles.DefineKeyframes("mediovaOverlayIn", map[string]goxstyles.Style{
		"0%":   {Opacity: "0"},
		"100%": {Opacity: "1"},
	})

	modalInKF = goxstyles.DefineKeyframes("mediovaModalIn", map[string]goxstyles.Style{
		"0%":   {Opacity: "0", Transform: "translateY(16px) scale(0.97)"},
		"100%": {Opacity: "1", Transform: "translateY(0) scale(1)"},
	})

	pulseRingKF = goxstyles.DefineKeyframes("mediovaPulseRing", map[string]goxstyles.Style{
		"0%":   {Transform: "scale(0.85)", Opacity: "0.75"},
		"70%":  {Transform: "scale(1.38)", Opacity: "0"},
		"100%": {Transform: "scale(1.38)", Opacity: "0"},
	})

	shimmerKF = goxstyles.DefineKeyframes("mediovaShimmer", map[string]goxstyles.Style{
		"0%":   {Extra: map[string]string{"background-position": "200% 0"}},
		"100%": {Extra: map[string]string{"background-position": "-200% 0"}},
	})

	liveInKF = goxstyles.DefineKeyframes("mediovaLiveIn", map[string]goxstyles.Style{
		"0%":   {Opacity: "0", Transform: "translateY(-14px) scale(0.98)"},
		"100%": {Opacity: "1", Transform: "translateY(0) scale(1)"},
	})

	liveDotKF = goxstyles.DefineKeyframes("mediovaLiveDot", map[string]goxstyles.Style{
		"0%":   {Opacity: "1", Transform: "scale(1)"},
		"50%":  {Opacity: "0.45", Transform: "scale(1.35)"},
		"100%": {Opacity: "1", Transform: "scale(1)"},
	})

	marqueeKF = goxstyles.DefineKeyframes("mediovaMarquee", map[string]goxstyles.Style{
		"0%":   {Transform: "translateX(0)"},
		"100%": {Transform: "translateX(-50%)"},
	})

	floatKF = goxstyles.DefineKeyframes("mediovaFloat", map[string]goxstyles.Style{
		"0%":   {Transform: "translateY(0px)"},
		"50%":  {Transform: "translateY(-10px)"},
		"100%": {Transform: "translateY(0px)"},
	})

	baseBtn = goxstyles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "8px",
		Border:         "none",
		Cursor:         "pointer",
		FontFamily:     "inherit",
		Transition:     "all 0.2s ease",
	}
)
