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
	}

	spinKF = goxstyles.DefineKeyframes("mediovaSpin", map[string]goxstyles.Style{
		"to": {Transform: "rotate(360deg)"},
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
)

// Set holds all compiled GoVex styles for a given theme polarity.
type Set struct {
	Shell          goxstyles.Style
	Header         goxstyles.Style
	BrandLink      goxstyles.Style
	BrandLogo      goxstyles.Style
	NavWrap        goxstyles.Style
	NavLink        goxstyles.Style
	NavActive      goxstyles.Style
	HeaderActions  goxstyles.Style
	ThemeSwitchBtn goxstyles.Style
	ThemeTrack     goxstyles.Style
	ThemeThumbOn   goxstyles.Style
	ThemeThumbOff  goxstyles.Style
	TipPillBtn     goxstyles.Style
	MainShell      goxstyles.Style
	Footer         goxstyles.Style
	FooterLink     goxstyles.Style
	FooterSep      goxstyles.Style
	HomePage       goxstyles.Style
	Hero           goxstyles.Style
	HeroGrid       goxstyles.Style
	HeroCopy       goxstyles.Style
	HeroBadge      goxstyles.Style
	HeroH1         goxstyles.Style
	HeroAccent     goxstyles.Style
	HeroUnderline  goxstyles.Style
	HeroP          goxstyles.Style
	HeroVisual     goxstyles.Style
	HeroMockup     goxstyles.Style
	InputWrap      goxstyles.Style
	InputInner     goxstyles.Style
	InputLinkIcon  goxstyles.Style
	URLInput       goxstyles.Style
	IconBtn        goxstyles.Style
	PrimaryBtn     goxstyles.Style
	PlatformRow    goxstyles.Style
	PlatformPill   goxstyles.Style
	PlatformMore   goxstyles.Style
	SampleRow      goxstyles.Style
	SampleLink     goxstyles.Style
	FeaturesWrap   goxstyles.Style
	FeaturesGrid   goxstyles.Style
	FeatureCard    goxstyles.Style
	FeatureIconBox goxstyles.Style
	FeatureTitle   goxstyles.Style
	FeatureDesc    goxstyles.Style
	TrustWrap      goxstyles.Style
	TrustTitle     goxstyles.Style
	TrustIcons     goxstyles.Style
	PageWrap       goxstyles.Style
	PageCard       goxstyles.Style
	PageTitle      goxstyles.Style
	PageLead       goxstyles.Style
	FaqList        goxstyles.Style
	FaqItem        goxstyles.Style
	FaqQ           goxstyles.Style
	FaqA           goxstyles.Style
	MarqueeWrap    goxstyles.Style
	MarqueeTrack   goxstyles.Style
	MarqueeSet     goxstyles.Style
	MarqueeItem    goxstyles.Style
	MarqueeIcon    goxstyles.Style
	Container      goxstyles.Style
	StateLoading   goxstyles.Style
	Spinner        goxstyles.Style
	BtnSpinner     goxstyles.Style
	StateError     goxstyles.Style
	StateResult    goxstyles.Style
	VideoCard      goxstyles.Style
	VideoLeft      goxstyles.Style
	ThumbWrap      goxstyles.Style
	ThumbImg       goxstyles.Style
	ThumbVideo     goxstyles.Style
	SourceBadge    goxstyles.Style
	ClipRow        goxstyles.Style
	ClipHead       goxstyles.Style
	ClipToggle     goxstyles.Style
	ClipPreviewBtn goxstyles.Style
	ClipInputs     goxstyles.Style
	ClipPlayerWrap goxstyles.Style
	ClipIframe     goxstyles.Style
	ClipTimeline   goxstyles.Style
	ClipTrack      goxstyles.Style
	ClipScale      goxstyles.Style
	ClipDurBadge   goxstyles.Style
	ClipFields     goxstyles.Style
	ClipInput      goxstyles.Style
	ClipInputErr   goxstyles.Style
	ClipSep        goxstyles.Style
	ClipHint       goxstyles.Style
	ClipHintErr    goxstyles.Style
	VideoMeta      goxstyles.Style
	VideoTitle     goxstyles.Style
	VideoAuthor    goxstyles.Style
	FormatSection  goxstyles.Style
	FormatHead     goxstyles.Style
	FormatLabel    goxstyles.Style
	SegToggle      goxstyles.Style
	SegBtn         goxstyles.Style
	SegBtnActive   goxstyles.Style
	FormatGrid     goxstyles.Style
	FormatOpt      goxstyles.Style
	FormatOptSel   goxstyles.Style
	FormatRes      goxstyles.Style
	FormatName     goxstyles.Style
	FormatHint     goxstyles.Style
	FormatMeta     goxstyles.Style
	TagExt         goxstyles.Style
	TagSize        goxstyles.Style
	DownloadBtn    goxstyles.Style
	DownloadBusy   goxstyles.Style
	DlProgress     goxstyles.Style
	DlProgressErr  goxstyles.Style
	DlBar          goxstyles.Style
	DlStatus       goxstyles.Style
	DlTitle        goxstyles.Style
	DlDetail       goxstyles.Style
	DlFallback     goxstyles.Style
	DlCancel       goxstyles.Style
	CommunityRow   goxstyles.Style
	CommunitySolo  goxstyles.Style
	GoalFrame      goxstyles.Style
	SupportersSec  goxstyles.Style
	SupportersHead goxstyles.Style
	SupportersList goxstyles.Style
	SupporterItem  goxstyles.Style
	SupporterHead  goxstyles.Style
	SupporterName  goxstyles.Style
	SupporterSmile goxstyles.Style
	SupporterMsg   goxstyles.Style
	SupporterReply goxstyles.Style
	NotFoundWrap   goxstyles.Style
	Disclaimer     goxstyles.Style
	DisclaimerIcon goxstyles.Style
}

var (
	darkSet  = buildSet(DarkPalette)
	lightSet = buildSet(LightPalette)
)

// Get returns the pre-built style set for dark or light mode.
func Get(dark bool) Set {
	if dark {
		return darkSet
	}
	return lightSet
}

func buildSet(p Palette) Set {
	baseBtn := goxstyles.Style{
		Display:        "inline-flex",
		AlignItems:     "center",
		JustifyContent: "center",
		Gap:            "8px",
		Border:         "none",
		Cursor:         "pointer",
		FontFamily:     "inherit",
		Transition:     "all 0.2s ease",
	}

	clipInputBase := goxstyles.Style{
		Width:      "100%",
		Bg:         p.Surface2,
		Border:     "1px solid " + p.Border,
		Radius:     "10px",
		Padding:    "8px 10px",
		Color:      p.Text,
		FontSize:   "0.88rem",
		FontFamily: "inherit",
		TextAlign:  "center",
		Extra:      map[string]string{"outline": "none"},
	}

	segBtnBase := goxstyles.Style{
		Bg:         "transparent",
		Border:     "none",
		Color:      p.Muted,
		Padding:    "6px 12px",
		Radius:     "8px",
		FontSize:   "0.82rem",
		FontWeight: "600",
		FontFamily: "inherit",
		Cursor:     "pointer",
		Transition: "all 0.15s ease",
	}

	formatOptBase := goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "100%",
		Padding:        "12px 14px",
		Bg:             p.Surface2,
		Border:         "1px solid " + p.Border,
		Radius:         "12px",
		Color:          p.Text,
		Cursor:         "pointer",
		FontFamily:     "inherit",
		TextAlign:      "left",
		Transition:     "all 0.15s ease",
		Hover: &goxstyles.Style{
			Border: "1px solid " + p.Accent,
		},
	}

	dlProgBase := goxstyles.Style{
		MarginTop:  "14px",
		Padding:    "14px 16px",
		Bg:         p.Surface2,
		Border:     "1px solid " + p.Border,
		Radius:     "14px",
		Display:    "flex",
		AlignItems: "center",
		Gap:        "14px",
		FlexWrap:   "wrap",
	}

	commBase := goxstyles.Style{
		Width:               "100%",
		MaxWidth:            "1080px",
		BoxSizing:           "border-box",
		Padding:             "12px 20px 64px",
		Display:             "grid",
		GridTemplateColumns: "1fr",
		Md:                  &goxstyles.Style{GridTemplateColumns: "minmax(0, 420px) minmax(0, 1fr)"},
		Gap:                 "36px",
		AlignItems:          "center",
	}

	return Set{
		Shell: goxstyles.Style{
			Width:         "100%",
			MinHeight:     "100vh",
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
			Bg:            p.Bg,
			Color:         p.Text,
			FontFamily:    "'Inter', system-ui, -apple-system, sans-serif",
			Transition:    "background 0.25s ease, color 0.25s ease",
			Extra: map[string]string{
				"box-sizing":            "border-box",
				"background-image":      p.BgImage,
				"background-size":       "cover",
				"background-position":   "center top",
				"background-attachment": "fixed",
				"background-repeat":     "no-repeat",
			},
		},
		Header: goxstyles.Style{
			Width:          "100%",
			MaxWidth:       "1160px",
			BoxSizing:      "border-box",
			Padding:        "16px 24px",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "16px",
			FlexWrap:       "wrap",
		},
		BrandLink: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Bg:         "rgba(255, 255, 255, 0.92)",
			Padding:    "5px 12px",
			Radius:     "12px",
			Extra:      map[string]string{"text-decoration": "none"},
		},
		BrandLogo: goxstyles.Style{
			Height:  "32px",
			Width:   "auto",
			Display: "block",
		},
		NavWrap: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "22px",
			FlexWrap:   "wrap",
		},
		NavLink: goxstyles.Style{
			Display:      "inline-flex",
			AlignItems:   "center",
			Gap:          "6px",
			Padding:      "8px 4px",
			Color:        p.Muted,
			FontSize:     "0.92rem",
			FontWeight:   "500",
			BorderBottom: "2px solid transparent",
			Extra:        map[string]string{"text-decoration": "none"},
			Hover:        &goxstyles.Style{Color: p.Text},
		},
		NavActive: goxstyles.Style{
			Display:      "inline-flex",
			AlignItems:   "center",
			Gap:          "6px",
			Padding:      "8px 4px",
			Color:        p.Accent,
			FontSize:     "0.92rem",
			FontWeight:   "600",
			BorderBottom: "2px solid " + p.Accent,
			Extra:        map[string]string{"text-decoration": "none"},
		},
		HeaderActions: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "14px",
		},
		ThemeSwitchBtn: baseBtn.Merge(goxstyles.Style{
			Bg:      "transparent",
			Padding: "4px",
			Gap:     "8px",
			Color:   p.Muted,
		}),
		ThemeTrack: goxstyles.Style{
			Width:      "40px",
			Height:     "22px",
			Radius:     "9999px",
			Bg:         p.Surface2,
			Border:     "1px solid " + p.Border,
			Padding:    "2px",
			Display:    "flex",
			AlignItems: "center",
			BoxSizing:  "border-box",
		},
		ThemeThumbOff: goxstyles.Style{
			Width:      "16px",
			Height:     "16px",
			Radius:     "50%",
			Bg:         "#ffffff",
			Shadow:     "0 1px 3px rgba(0,0,0,0.2)",
			Transition: "transform 0.2s ease",
		},
		ThemeThumbOn: goxstyles.Style{
			Width:      "16px",
			Height:     "16px",
			Radius:     "50%",
			Bg:         p.Accent,
			Transform:  "translateX(18px)",
			Transition: "transform 0.2s ease",
		},
		TipPillBtn: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "8px",
			Color:      "#ffffff",
			Padding:    "8px 16px",
			Radius:     "9999px",
			FontSize:   "0.82rem",
			FontWeight: "600",
			Shadow:     "0 8px 20px rgba(0, 102, 255, 0.25)",
			Extra: map[string]string{
				"text-decoration": "none",
				"background":      p.AccentGrad,
			},
		},
		MainShell: goxstyles.Style{
			Width:         "100%",
			Flex:          "1",
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
		},
		Footer: goxstyles.Style{
			Width:          "100%",
			BoxSizing:      "border-box",
			Padding:        "24px 20px 36px",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Gap:            "12px",
			Color:          p.Muted,
			FontSize:       "0.85rem",
		},
		FooterLink: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "6px",
			Color:      p.Muted,
			Extra:      map[string]string{"text-decoration": "none"},
			Hover:      &goxstyles.Style{Color: p.Accent},
		},
		FooterSep: goxstyles.Style{
			Opacity: "0.5",
		},
		HomePage: goxstyles.Style{
			Width:         "100%",
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
		},
		Hero: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "1120px",
			BoxSizing: "border-box",
			Padding:   "28px 20px 36px",
		},
		HeroGrid: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "1fr",
			Lg:                  &goxstyles.Style{GridTemplateColumns: "minmax(0, 1.15fr) minmax(0, 0.85fr)"},
			Gap:                 "36px",
			AlignItems:          "center",
		},
		HeroCopy: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
			TextAlign:     "center",
			Lg: &goxstyles.Style{
				AlignItems: "flex-start",
				TextAlign:  "left",
			},
		},
		HeroBadge: goxstyles.Style{
			Display:        "inline-flex",
			AlignItems:     "center",
			Gap:            "8px",
			Padding:        "6px 14px",
			Radius:         "9999px",
			Bg:             p.BadgeBg,
			Border:         "1px solid " + p.BadgeBorder,
			Color:          p.BadgeText,
			FontSize:       "0.78rem",
			FontWeight:     "700",
			MarginBottom:   "18px",
			BackdropFilter: "blur(10px)",
			Extra:          map[string]string{"letter-spacing": "0.02em"},
		},
		HeroH1: goxstyles.Style{
			FontSize:     "clamp(2.2rem, 4.8vw, 3.8rem)",
			FontWeight:   "800",
			Color:        p.Text,
			MarginBottom: "16px",
			Extra:        map[string]string{"line-height": "1.08", "letter-spacing": "-0.04em"},
		},
		HeroAccent: goxstyles.Style{
			Color: p.Accent,
		},
		HeroUnderline: goxstyles.Style{
			BorderBottom: "3px solid " + p.Accent,
			PaddingBottom: "2px",
		},
		HeroP: goxstyles.Style{
			MaxWidth:     "560px",
			Color:        p.Muted,
			FontSize:     "1.04rem",
			MarginBottom: "28px",
			Extra:        map[string]string{"line-height": "1.6"},
		},
		HeroVisual: goxstyles.Style{
			Display:        "flex",
			JustifyContent: "center",
			AlignItems:     "center",
		},
		HeroMockup: goxstyles.Style{
			Width:         "100%",
			MaxWidth:      "430px",
			Height:        "auto",
			Display:       "block",
			Keyframes:     []goxstyles.Keyframes{floatKF},
			Animation:     "mediovaFloat 5.5s ease-in-out infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
			Extra:         map[string]string{"filter": "drop-shadow(0 24px 48px rgba(0, 102, 255, 0.25))"},
		},
		InputWrap: goxstyles.Style{
			Width:          "100%",
			MaxWidth:       "600px",
			BoxSizing:      "border-box",
			Display:        "flex",
			AlignItems:     "center",
			Gap:            "8px",
			Bg:             p.InputBg,
			Border:         "1px solid " + p.InputBorder,
			Radius:         "16px",
			Padding:        "6px 6px 6px 14px",
			Shadow:         p.InputShadow,
			BackdropFilter: "blur(18px)",
		},
		InputInner: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Flex:       "1",
			MinWidth:   "0",
			Gap:        "8px",
		},
		InputLinkIcon: goxstyles.Style{
			Color:      p.Accent,
			Display:    "inline-flex",
			FlexShrink: "0",
		},
		URLInput: goxstyles.Style{
			Width:      "100%",
			Bg:         "transparent",
			Border:     "none",
			Color:      p.Text,
			FontSize:   "0.96rem",
			FontFamily: "inherit",
			Padding:    "10px 4px",
			Extra:      map[string]string{"outline": "none"},
		},
		IconBtn: baseBtn.Merge(goxstyles.Style{
			Width:      "32px",
			Height:     "32px",
			Radius:     "50%",
			Bg:         p.IconBtnBg,
			Color:      p.IconBtnColor,
			Padding:    "0",
			Margin:     "0 4px 0 2px",
			FlexShrink: "0",
			Hover:      &goxstyles.Style{Bg: p.IconBtnHover, Color: p.Text},
		}),
		PrimaryBtn: baseBtn.Merge(goxstyles.Style{
			Color:      "#ffffff",
			Padding:    "12px 22px",
			Radius:     "12px",
			FontSize:   "0.92rem",
			FontWeight: "700",
			FlexShrink: "0",
			Shadow:     "0 8px 20px rgba(0, 102, 255, 0.3)",
			Extra:      map[string]string{"background": p.AccentGrad, "text-decoration": "none"},
			Hover:      &goxstyles.Style{Extra: map[string]string{"background": p.AccentHover}},
		}),
		PlatformRow: goxstyles.Style{
			MarginTop:  "16px",
			Display:    "flex",
			AlignItems: "center",
			Gap:        "8px",
			FlexWrap:   "wrap",
		},
		PlatformPill: goxstyles.Style{
			Display:        "inline-flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Width:          "36px",
			Height:         "36px",
			Radius:         "10px",
			Bg:             p.Surface,
			Border:         "1px solid " + p.Border,
			Color:          p.Accent,
			Shadow:         "0 4px 12px rgba(0, 102, 255, 0.06)",
		},
		PlatformMore: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Height:     "36px",
			Padding:    "0 12px",
			Radius:     "10px",
			Bg:         p.Surface,
			Border:     "1px solid " + p.Border,
			Color:      p.Muted,
			FontSize:   "0.8rem",
			FontWeight: "600",
		},
		SampleRow: goxstyles.Style{
			MarginTop:  "14px",
			Display:    "flex",
			AlignItems: "center",
			Gap:        "6px",
			FlexWrap:   "wrap",
			Color:      p.Muted,
			FontSize:   "0.85rem",
		},
		SampleLink: baseBtn.Merge(goxstyles.Style{
			Bg:         "transparent",
			Color:      p.Accent,
			Padding:    "0",
			FontSize:   "0.85rem",
			FontWeight: "600",
			Extra:      map[string]string{"text-decoration": "underline", "text-underline-offset": "3px"},
		}),
		FeaturesWrap: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "1120px",
			BoxSizing: "border-box",
			Padding:   "12px 20px 28px",
		},
		FeaturesGrid: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "1fr",
			Sm:                  &goxstyles.Style{GridTemplateColumns: "repeat(2, minmax(0, 1fr))"},
			Lg:                  &goxstyles.Style{GridTemplateColumns: "repeat(4, minmax(0, 1fr))"},
			Gap:                 "16px",
		},
		FeatureCard: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "flex-start",
			Gap:            "14px",
			Padding:        "18px",
			Bg:             p.Surface,
			Border:         "1px solid " + p.CardBorder,
			Radius:         "16px",
			Shadow:         "0 10px 28px rgba(0, 102, 255, 0.06)",
			BackdropFilter: "blur(16px)",
		},
		FeatureIconBox: goxstyles.Style{
			Width:          "42px",
			Height:         "42px",
			Radius:         "12px",
			Bg:             p.BadgeBg,
			Color:          p.Accent,
			Display:        "inline-flex",
			AlignItems:     "center",
			JustifyContent: "center",
			FlexShrink:     "0",
		},
		FeatureTitle: goxstyles.Style{
			FontSize:     "0.95rem",
			FontWeight:   "700",
			Color:        p.Text,
			MarginBottom: "4px",
		},
		FeatureDesc: goxstyles.Style{
			FontSize: "0.82rem",
			Color:    p.Muted,
			Extra:    map[string]string{"line-height": "1.4"},
		},
		TrustWrap: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "1080px",
			BoxSizing: "border-box",
			Padding:   "12px 20px 24px",
			TextAlign: "center",
		},
		TrustTitle: goxstyles.Style{
			FontSize:     "0.84rem",
			FontWeight:   "600",
			Color:        p.Muted,
			MarginBottom: "14px",
		},
		TrustIcons: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Gap:            "22px",
			FlexWrap:       "wrap",
			Color:          p.Muted,
			Opacity:        "0.7",
		},
		PageWrap: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "920px",
			BoxSizing: "border-box",
			Padding:   "36px 20px 60px",
		},
		PageCard: goxstyles.Style{
			Bg:             p.Surface,
			Border:         "1px solid " + p.CardBorder,
			Radius:         "22px",
			Padding:        "32px",
			Shadow:         p.CardShadow,
			BackdropFilter: "blur(20px)",
		},
		PageTitle: goxstyles.Style{
			FontSize:     "2rem",
			FontWeight:   "800",
			Color:        p.Text,
			MarginBottom: "10px",
		},
		PageLead: goxstyles.Style{
			FontSize:     "1rem",
			Color:        p.Muted,
			MarginBottom: "28px",
			Extra:        map[string]string{"line-height": "1.6"},
		},
		FaqList: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "14px",
		},
		FaqItem: goxstyles.Style{
			Padding: "18px",
			Bg:      p.Surface2,
			Border:  "1px solid " + p.Border,
			Radius:  "14px",
		},
		FaqQ: goxstyles.Style{
			FontSize:     "1rem",
			FontWeight:   "700",
			Color:        p.Text,
			MarginBottom: "6px",
		},
		FaqA: goxstyles.Style{
			FontSize: "0.9rem",
			Color:    p.Muted,
			Extra:    map[string]string{"line-height": "1.55"},
		},
		MarqueeWrap: goxstyles.Style{
			Width:          "100%",
			Overflow:       "hidden",
			Padding:        "14px 0",
			Bg:             p.MarqueeBg,
			BorderTop:      "1px solid " + p.Border,
			BorderBottom:   "1px solid " + p.Border,
			MarginBottom:   "28px",
			BackdropFilter: "blur(12px)",
		},
		MarqueeTrack: goxstyles.Style{
			Display:       "flex",
			Width:         "max-content",
			Keyframes:     []goxstyles.Keyframes{marqueeKF},
			Animation:     "mediovaMarquee 28s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		MarqueeSet: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "40px",
			Padding:    "0 20px",
		},
		MarqueeItem: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "10px",
			Color:      p.MarqueeColor,
			FontSize:   "0.95rem",
			FontWeight: "600",
			WhiteSpace: "nowrap",
		},
		MarqueeIcon: goxstyles.Style{
			Color:   p.Accent,
			Display: "inline-flex",
		},
		Container: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "1080px",
			BoxSizing: "border-box",
			Padding:   "0 20px 28px",
		},
		StateLoading: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
			Gap:           "18px",
			Padding:       "48px 20px",
			Color:         p.Muted,
			FontSize:      "1rem",
			FontWeight:    "500",
		},
		Spinner: goxstyles.Style{
			Width:         "44px",
			Height:        "44px",
			Border:        "4px solid " + p.Border,
			BorderTop:     "4px solid " + p.Accent,
			Radius:        "50%",
			Keyframes:     []goxstyles.Keyframes{spinKF},
			Animation:     "mediovaSpin 0.8s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		BtnSpinner: goxstyles.Style{
			Width:         "14px",
			Height:        "14px",
			Border:        "2px solid rgba(255,255,255,0.35)",
			BorderTop:     "2px solid #ffffff",
			Radius:        "50%",
			Keyframes:     []goxstyles.Keyframes{spinKF},
			Animation:     "mediovaSpin 0.7s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		StateError: goxstyles.Style{
			Bg:             p.ErrorBg,
			Border:         "1px solid " + p.ErrorBorder,
			Radius:         "14px",
			Padding:        "12px 16px",
			Color:          p.ErrorText,
			FontSize:       "0.9rem",
			FontWeight:     "500",
			Margin:         "16px auto 0",
			MaxWidth:       "460px",
			TextAlign:      "center",
			BackdropFilter: "blur(12px)",
		},
		StateResult: goxstyles.Style{
			MarginTop: "16px",
			Width:     "100%",
		},
		VideoCard: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "1fr",
			Md:                  &goxstyles.Style{GridTemplateColumns: "330px minmax(0, 1fr)"},
			Gap:                 "28px",
			Bg:                  p.Surface,
			Border:              "1px solid " + p.CardBorder,
			Radius:              "22px",
			Padding:             "24px",
			Shadow:              p.CardShadow,
			BackdropFilter:      "blur(20px)",
		},
		VideoLeft: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "16px",
			MinWidth:      "0",
		},
		ThumbWrap: goxstyles.Style{
			Position:    "relative",
			Width:       "100%",
			AspectRatio: "16 / 9",
			Radius:      "14px",
			Overflow:    "hidden",
			Bg:          p.Surface2,
			Border:      "1px solid " + p.Border,
		},
		ThumbImg: goxstyles.Style{
			Width:     "100%",
			Height:    "100%",
			ObjectFit: "cover",
			Display:   "block",
		},
		ThumbVideo: goxstyles.Style{
			Width:     "100%",
			Height:    "100%",
			ObjectFit: "cover",
			Display:   "block",
		},
		SourceBadge: goxstyles.Style{
			Position:   "absolute",
			Top:        "10px",
			Left:       "10px",
			Bg:         "rgba(2, 8, 24, 0.78)",
			Color:      "#7dd3fc",
			Border:     "1px solid rgba(56, 189, 248, 0.3)",
			FontSize:   "0.75rem",
			FontWeight: "600",
			Padding:    "4px 10px",
			Radius:     "9999px",
		},
		ClipRow: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "12px",
			Padding:       "14px",
			Bg:            p.Surface2,
			Border:        "1px solid " + p.Border,
			Radius:        "14px",
		},
		ClipHead: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "8px",
		},
		ClipToggle: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "8px",
			FontSize:   "0.86rem",
			FontWeight: "600",
			Color:      p.Text,
			Cursor:     "pointer",
		},
		ClipPreviewBtn: baseBtn.Merge(goxstyles.Style{
			Bg:       "transparent",
			Border:   "1px solid " + p.Border,
			Radius:   "8px",
			Padding:  "4px 10px",
			Color:    p.Accent,
			FontSize: "0.78rem",
			FontWeight: "600",
		}),
		ClipInputs: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "10px",
		},
		ClipPlayerWrap: goxstyles.Style{
			Width:       "100%",
			AspectRatio: "16 / 9",
			Radius:      "10px",
			Overflow:    "hidden",
			Bg:          "#000",
		},
		ClipIframe: goxstyles.Style{
			Width:  "100%",
			Height: "100%",
			Border: "none",
		},
		ClipTimeline: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "6px",
		},
		ClipTrack: goxstyles.Style{
			Position:   "relative",
			Height:     "24px",
			Display:    "flex",
			AlignItems: "center",
		},
		ClipScale: goxstyles.Style{
			Display:        "flex",
			JustifyContent: "space-between",
			AlignItems:     "center",
			FontSize:       "0.75rem",
			Color:          p.Muted,
		},
		ClipDurBadge: goxstyles.Style{
			Color:      p.Accent,
			FontWeight: "700",
		},
		ClipFields: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "8px",
		},
		ClipInput:    clipInputBase,
		ClipInputErr: clipInputBase.Merge(goxstyles.Style{Border: "1px solid #ef4444"}),
		ClipSep: goxstyles.Style{
			Color:    p.Muted,
			FontSize: "0.82rem",
		},
		ClipHint: goxstyles.Style{
			FontSize: "0.78rem",
			Color:    p.Muted,
		},
		ClipHintErr: goxstyles.Style{
			FontSize: "0.78rem",
			Color:    p.ErrorText,
		},
		VideoMeta: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			MinWidth:      "0",
		},
		VideoTitle: goxstyles.Style{
			FontSize:     "1.35rem",
			FontWeight:   "700",
			Color:        p.Text,
			MarginBottom: "6px",
			Extra:        map[string]string{"line-height": "1.3"},
		},
		VideoAuthor: goxstyles.Style{
			FontSize:     "0.9rem",
			Color:        p.Muted,
			MarginBottom: "20px",
		},
		FormatSection: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "12px",
			MarginBottom:  "20px",
		},
		FormatHead: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "12px",
			FlexWrap:       "wrap",
		},
		FormatLabel: goxstyles.Style{
			FontSize:   "0.85rem",
			FontWeight: "600",
			Color:      p.Muted,
		},
		SegToggle: goxstyles.Style{
			Display: "inline-flex",
			Bg:      p.Surface2,
			Border:  "1px solid " + p.Border,
			Radius:  "10px",
			Padding: "3px",
			Gap:     "2px",
		},
		SegBtn: segBtnBase,
		SegBtnActive: segBtnBase.Merge(goxstyles.Style{
			Color: "#ffffff",
			Extra: map[string]string{"background": p.AccentGrad},
		}),
		FormatGrid: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "repeat(auto-fill, minmax(190px, 1fr))",
			Gap:                 "10px",
		},
		FormatOpt: formatOptBase,
		FormatOptSel: formatOptBase.Merge(goxstyles.Style{
			Border: "1px solid " + p.Accent,
			Bg:     p.SelectedBg,
			Shadow: "0 0 0 1px " + p.Accent,
		}),
		FormatRes: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "2px",
		},
		FormatName: goxstyles.Style{
			FontSize:   "0.94rem",
			FontWeight: "700",
			Color:      p.Text,
		},
		FormatHint: goxstyles.Style{
			FontSize: "0.76rem",
			Color:    p.Muted,
		},
		FormatMeta: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "6px",
		},
		TagExt: goxstyles.Style{
			FontSize:   "0.72rem",
			FontWeight: "700",
			Padding:    "3px 7px",
			Radius:     "6px",
			Bg:         p.IconBtnBg,
			Color:      p.BadgeText,
		},
		TagSize: goxstyles.Style{
			FontSize: "0.74rem",
			Color:    p.Muted,
		},
		DownloadBtn: baseBtn.Merge(goxstyles.Style{
			Width:      "100%",
			Padding:    "14px 20px",
			Color:      "#ffffff",
			Radius:     "14px",
			FontSize:   "1rem",
			FontWeight: "700",
			Shadow:     "0 10px 28px rgba(0, 102, 255, 0.3)",
			Extra:      map[string]string{"background": p.AccentGrad},
			Hover:      &goxstyles.Style{Extra: map[string]string{"background": p.AccentHover}},
		}),
		DownloadBusy: baseBtn.Merge(goxstyles.Style{
			Width:      "100%",
			Padding:    "14px 20px",
			Bg:         p.Surface2,
			Border:     "1px solid " + p.Border,
			Color:      p.Muted,
			Radius:     "14px",
			FontSize:   "1rem",
			FontWeight: "700",
			Cursor:     "not-allowed",
		}),
		DlProgress:    dlProgBase,
		DlProgressErr: dlProgBase.Merge(goxstyles.Style{Border: "1px solid " + p.ErrorBorder, Bg: p.ErrorBg}),
		DlBar: goxstyles.Style{
			Width:    "100%",
			Height:   "6px",
			Bg:       p.Border,
			Radius:   "9999px",
			Overflow: "hidden",
		},
		DlStatus: goxstyles.Style{
			Flex:     "1",
			MinWidth: "0",
		},
		DlTitle: goxstyles.Style{
			FontSize:   "0.9rem",
			FontWeight: "600",
			Color:      p.Text,
		},
		DlDetail: goxstyles.Style{
			FontSize:  "0.8rem",
			Color:     p.Muted,
			MarginTop: "2px",
		},
		DlFallback: goxstyles.Style{
			Color:      p.Accent,
			FontWeight: "600",
		},
		DlCancel: baseBtn.Merge(goxstyles.Style{
			Bg:       "transparent",
			Border:   "1px solid " + p.Border,
			Radius:   "8px",
			Padding:  "6px 12px",
			Color:    p.Text,
			FontSize: "0.8rem",
			FontWeight: "600",
		}),
		CommunityRow: commBase,
		CommunitySolo: commBase.Merge(goxstyles.Style{
			GridTemplateColumns: "minmax(0, 420px)",
			JustifyContent:      "center",
		}),
		GoalFrame: goxstyles.Style{
			Width:    "100%",
			Height:   "272px",
			Border:   "none",
			Radius:   "16px",
			Overflow: "hidden",
			Bg:       "transparent",
			Display:  "block",
		},
		SupportersSec: goxstyles.Style{
			MinWidth:  "0",
			TextAlign: "left",
		},
		SupportersHead: goxstyles.Style{
			FontSize:     "1.05rem",
			FontWeight:   "700",
			Color:        p.Text,
			MarginBottom: "14px",
		},
		SupportersList: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "10px",
			MaxHeight:     "260px",
			OverflowY:     "auto",
		},
		SupporterItem: goxstyles.Style{
			Padding:        "12px 14px",
			Bg:             p.Surface,
			Border:         "1px solid " + p.Border,
			Radius:         "14px",
			BackdropFilter: "blur(14px)",
		},
		SupporterHead: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "8px",
			MarginBottom:   "4px",
		},
		SupporterName: goxstyles.Style{
			FontWeight: "600",
			FontSize:   "0.88rem",
			Color:      p.Text,
		},
		SupporterSmile: goxstyles.Style{
			FontSize: "0.78rem",
			Color:    p.Accent,
		},
		SupporterMsg: goxstyles.Style{
			FontSize: "0.84rem",
			Color:    p.Muted,
		},
		SupporterReply: goxstyles.Style{
			FontSize:  "0.82rem",
			Color:     p.Text,
			MarginTop: "6px",
		},
		NotFoundWrap: goxstyles.Style{
			TextAlign: "center",
			Padding:   "64px 20px",
		},
		Disclaimer: goxstyles.Style{
			MarginTop:      "16px",
			MaxWidth:       "600px",
			Width:          "100%",
			BoxSizing:      "border-box",
			Padding:        "10px 14px",
			Bg:             p.Surface,
			Border:         "1px solid " + p.Border,
			Radius:         "14px",
			Display:        "flex",
			AlignItems:     "flex-start",
			Gap:            "10px",
			TextAlign:      "left",
			Color:          p.Muted,
			FontSize:       "0.78rem",
			BackdropFilter: "blur(12px)",
			Extra:          map[string]string{"line-height": "1.45"},
		},
		DisclaimerIcon: goxstyles.Style{
			FlexShrink: "0",
			MarginTop:  "2px",
			Color:      p.Accent,
		},
	}
}
