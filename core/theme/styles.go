package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Palette defines the color tokens for SaveIt's dark and light modes.
type Palette struct {
	Bg           string
	Text         string
	Muted        string
	Surface      string
	Surface2     string
	Border       string
	InputBg      string
	InputBorder  string
	IconBtnBg    string
	IconBtnHover string
	IconBtnColor string
	CardBorder   string
	MarqueeColor string
	SelectedBg   string
	Accent       string
	ErrorBg      string
	ErrorBorder  string
	ErrorText    string
}

var (
	DarkPalette = Palette{
		Bg:           "#000000",
		Text:         "#ffffff",
		Muted:        "#a1a1aa",
		Surface:      "rgba(18, 18, 18, 0.72)",
		Surface2:     "rgba(26, 26, 26, 0.78)",
		Border:       "rgba(255, 255, 255, 0.12)",
		InputBg:      "rgba(20, 20, 20, 0.85)",
		InputBorder:  "rgba(255, 255, 255, 0.16)",
		IconBtnBg:    "rgba(255, 255, 255, 0.1)",
		IconBtnHover: "rgba(255, 255, 255, 0.2)",
		IconBtnColor: "#a1a1aa",
		CardBorder:   "rgba(255, 255, 255, 0.12)",
		MarqueeColor: "#a1a1aa",
		SelectedBg:   "rgba(220, 38, 38, 0.14)",
		Accent:       "#dc2626",
		ErrorBg:      "rgba(239, 68, 68, 0.1)",
		ErrorBorder:  "rgba(239, 68, 68, 0.3)",
		ErrorText:    "#fca5a5",
	}

	LightPalette = Palette{
		Bg:           "#f8fafc",
		Text:         "#0f172a",
		Muted:        "#64748b",
		Surface:      "#ffffff",
		Surface2:     "#f1f5f9",
		Border:       "rgba(15, 23, 42, 0.12)",
		InputBg:      "#ffffff",
		InputBorder:  "rgba(15, 23, 42, 0.16)",
		IconBtnBg:    "rgba(15, 23, 42, 0.08)",
		IconBtnHover: "rgba(15, 23, 42, 0.16)",
		IconBtnColor: "#475569",
		CardBorder:   "rgba(15, 23, 42, 0.12)",
		MarqueeColor: "#475569",
		SelectedBg:   "rgba(220, 38, 38, 0.06)",
		Accent:       "#dc2626",
		ErrorBg:      "rgba(239, 68, 68, 0.08)",
		ErrorBorder:  "rgba(239, 68, 68, 0.3)",
		ErrorText:    "#b91c1c",
	}

	spinKF = goxstyles.DefineKeyframes("saveitSpin", map[string]goxstyles.Style{
		"to": {Transform: "rotate(360deg)"},
	})

	marqueeKF = goxstyles.DefineKeyframes("saveitMarquee", map[string]goxstyles.Style{
		"0%":   {Transform: "translateX(0)"},
		"100%": {Transform: "translateX(-50%)"},
	})
)

// Set holds all compiled GoVex styles for a given theme polarity.
type Set struct {
	Shell          goxstyles.Style
	Header         goxstyles.Style
	BrandLink      goxstyles.Style
	HeaderActions  goxstyles.Style
	ThemeBtn       goxstyles.Style
	TipPillBtn     goxstyles.Style
	MainShell      goxstyles.Style
	Footer         goxstyles.Style
	FooterLink     goxstyles.Style
	FooterSep      goxstyles.Style
	HomePage       goxstyles.Style
	Hero           goxstyles.Style
	HeroH1         goxstyles.Style
	HeroSq         goxstyles.Style
	HeroSqImg      goxstyles.Style
	HeroP          goxstyles.Style
	InputWrap      goxstyles.Style
	InputInner     goxstyles.Style
	URLInput       goxstyles.Style
	IconBtn        goxstyles.Style
	PrimaryBtn     goxstyles.Style
	SampleRow      goxstyles.Style
	SampleLink     goxstyles.Style
	MarqueeWrap    goxstyles.Style
	MarqueeTrack   goxstyles.Style
	MarqueeSet     goxstyles.Style
	MarqueeItem    goxstyles.Style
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
		Bg:           "transparent",
		Border:       "none",
		Color:        p.Muted,
		Padding:      "6px 12px",
		Radius:       "8px",
		FontSize:     "0.82rem",
		FontWeight:   "600",
		FontFamily:   "inherit",
		Cursor:       "pointer",
		Transition:   "all 0.15s ease",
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
			Border: "1px solid rgba(220, 38, 38, 0.45)",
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
		MaxWidth:            "1040px",
		Padding:             "12px 20px 64px",
		Display:             "grid",
		GridTemplateColumns: "minmax(0, 420px) minmax(0, 1fr)",
		Gap:                 "40px",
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
			Transition:    "background 0.2s ease, color 0.2s ease",
			Extra:         map[string]string{"box-sizing": "border-box"},
		},
		Header: goxstyles.Style{
			Width:          "100%",
			MaxWidth:       "1040px",
			BoxSizing:      "border-box",
			Padding:        "18px 20px",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "12px",
		},
		BrandLink: goxstyles.Style{
			FontSize:   "1.25rem",
			FontWeight: "800",
			Color:      p.Text,
			Extra:      map[string]string{"text-decoration": "none", "letter-spacing": "-0.03em"},
		},
		HeaderActions: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "10px",
		},
		ThemeBtn: baseBtn.Merge(goxstyles.Style{
			Bg:       p.IconBtnBg,
			Border:   "1px solid " + p.Border,
			Radius:   "9999px",
			Padding:  "7px 13px",
			Color:    p.Text,
			FontSize: "0.82rem",
			FontWeight: "600",
			Hover:    &goxstyles.Style{Bg: p.IconBtnHover},
		}),
		TipPillBtn: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "8px",
			Bg:         p.Accent,
			Color:      "#ffffff",
			Padding:    "7px 14px",
			Radius:     "9999px",
			FontSize:   "0.82rem",
			FontWeight: "600",
			Extra:      map[string]string{"text-decoration": "none"},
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
			Hover:      &goxstyles.Style{Color: p.Text},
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
			BoxSizing: "border-box",
			Padding:   "56px 20px 44px",
			TextAlign: "center",
			Display:   "flex",
			FlexDirection: "column",
			AlignItems: "center",
		},
		HeroH1: goxstyles.Style{
			FontSize:   "clamp(2.2rem, 5.5vw, 4.2rem)",
			FontWeight: "800",
			Color:      p.Text,
			MarginBottom: "18px",
			Extra:      map[string]string{"line-height": "1.08", "letter-spacing": "-0.04em"},
		},
		HeroSq: goxstyles.Style{
			Display:       "inline-flex",
			Width:         "48px",
			Height:        "48px",
			Radius:        "14px",
			Overflow:      "hidden",
			VerticalAlign: "middle",
			Margin:        "0 4px",
			Border:        "1px solid " + p.Border,
		},
		HeroSqImg: goxstyles.Style{
			Width:     "100%",
			Height:    "100%",
			ObjectFit: "cover",
		},
		HeroP: goxstyles.Style{
			MaxWidth:     "580px",
			Color:        p.Muted,
			FontSize:     "1.05rem",
			MarginBottom: "32px",
			Extra:        map[string]string{"line-height": "1.6"},
		},
		InputWrap: goxstyles.Style{
			Width:          "100%",
			MaxWidth:       "620px",
			Display:        "flex",
			AlignItems:     "center",
			Gap:            "8px",
			Bg:             p.InputBg,
			Border:         "1px solid " + p.InputBorder,
			Radius:         "9999px",
			Padding:        "6px 6px 6px 18px",
			Shadow:         "0 12px 32px rgba(0, 0, 0, 0.2)",
		},
		InputInner: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Flex:       "1",
			MinWidth:   "0",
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
			Width:      "30px",
			Height:     "30px",
			Radius:     "50%",
			Bg:         p.IconBtnBg,
			Color:      p.IconBtnColor,
			Padding:    "0",
			Margin:     "0 8px 0 4px",
			FlexShrink: "0",
			Hover:      &goxstyles.Style{Bg: p.IconBtnHover, Color: p.Text},
		}),
		PrimaryBtn: baseBtn.Merge(goxstyles.Style{
			Bg:         p.Accent,
			Color:      "#ffffff",
			Padding:    "12px 22px",
			Radius:     "9999px",
			FontSize:   "0.92rem",
			FontWeight: "600",
			FlexShrink: "0",
			Hover:      &goxstyles.Style{Bg: "#b91c1c"},
		}),
		SampleRow: goxstyles.Style{
			MarginTop:      "16px",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Gap:            "6px",
			FlexWrap:       "wrap",
			Color:          p.Muted,
			FontSize:       "0.85rem",
		},
		SampleLink: baseBtn.Merge(goxstyles.Style{
			Bg:       "transparent",
			Color:    p.Text,
			Padding:  "0",
			FontSize: "0.85rem",
			FontWeight: "500",
			Extra:    map[string]string{"text-decoration": "underline", "text-underline-offset": "3px"},
		}),
		MarqueeWrap: goxstyles.Style{
			Width:        "100%",
			Overflow:     "hidden",
			Padding:      "16px 0",
			BorderTop:    "1px solid " + p.Border,
			BorderBottom: "1px solid " + p.Border,
			MarginBottom: "28px",
		},
		MarqueeTrack: goxstyles.Style{
			Display:       "flex",
			Width:         "max-content",
			Keyframes:     []goxstyles.Keyframes{marqueeKF},
			Animation:     "saveitMarquee 28s linear infinite",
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
		Container: goxstyles.Style{
			Width:     "100%",
			MaxWidth:  "1040px",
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
			Animation:     "saveitSpin 0.8s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		BtnSpinner: goxstyles.Style{
			Width:         "14px",
			Height:        "14px",
			Border:        "2px solid rgba(255,255,255,0.35)",
			BorderTop:     "2px solid #ffffff",
			Radius:        "50%",
			Keyframes:     []goxstyles.Keyframes{spinKF},
			Animation:     "saveitSpin 0.7s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		StateError: goxstyles.Style{
			Bg:        p.ErrorBg,
			Border:    "1px solid " + p.ErrorBorder,
			Radius:    "12px",
			Padding:   "12px 16px",
			Color:     p.ErrorText,
			FontSize:  "0.9rem",
			FontWeight: "500",
			Margin:    "20px auto 0",
			MaxWidth:  "420px",
			TextAlign: "center",
		},
		StateResult: goxstyles.Style{
			MarginTop: "24px",
			Width:     "100%",
		},
		VideoCard: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "1fr",
			Md:                  &goxstyles.Style{GridTemplateColumns: "320px minmax(0, 1fr)"},
			Gap:                 "28px",
			Bg:                  p.Surface,
			Border:              "1px solid " + p.CardBorder,
			Radius:              "20px",
			Padding:             "24px",
			BackdropFilter:      "blur(16px)",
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
			Bg:         "rgba(0, 0, 0, 0.72)",
			Color:      "#ffffff",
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
			Color:    p.Text,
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
			Position: "relative",
			Height:   "24px",
			Display:  "flex",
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
			Color:      p.Text,
			FontWeight: "600",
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
			FontSize:     "1.3rem",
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
		SegBtn:       segBtnBase,
		SegBtnActive: segBtnBase.Merge(goxstyles.Style{Bg: p.Accent, Color: "#ffffff"}),
		FormatGrid: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "repeat(auto-fill, minmax(190px, 1fr))",
			Gap:                 "10px",
		},
		FormatOpt: formatOptBase,
		FormatOptSel: formatOptBase.Merge(goxstyles.Style{
			Border: "1px solid " + p.Accent,
			Bg:     p.SelectedBg,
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
			Color:      p.Text,
		},
		TagSize: goxstyles.Style{
			FontSize: "0.74rem",
			Color:    p.Muted,
		},
		DownloadBtn: baseBtn.Merge(goxstyles.Style{
			Width:      "100%",
			Padding:    "14px 20px",
			Bg:         p.Accent,
			Color:      "#ffffff",
			Radius:     "14px",
			FontSize:   "1rem",
			FontWeight: "700",
			Hover:      &goxstyles.Style{Bg: "#b91c1c"},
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
			Padding: "12px 14px",
			Bg:      p.Surface,
			Border:  "1px solid " + p.Border,
			Radius:  "12px",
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
			Color:    p.Muted,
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
			MarginTop:  "16px",
			MaxWidth:   "620px",
			Width:      "100%",
			BoxSizing:  "border-box",
			Padding:    "10px 14px",
			Bg:         p.Surface2,
			Border:     "1px solid " + p.Border,
			Radius:     "12px",
			Display:    "flex",
			AlignItems: "flex-start",
			Gap:        "10px",
			TextAlign:  "left",
			Color:      p.Muted,
			FontSize:   "0.78rem",
			Extra:      map[string]string{"line-height": "1.45"},
		},
		DisclaimerIcon: goxstyles.Style{
			FlexShrink: "0",
			MarginTop:  "2px",
			Color:      p.Accent,
		},
	}
}
