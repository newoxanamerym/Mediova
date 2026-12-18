package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// HomeStyles holds styles for the landing hero, URL input bar, feature cards, trust strip, marquee, and disclaimer.
type HomeStyles struct {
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
	MarqueeWrap    goxstyles.Style
	MarqueeTrack   goxstyles.Style
	MarqueeSet     goxstyles.Style
	MarqueeItem    goxstyles.Style
	MarqueeIcon    goxstyles.Style
	Disclaimer     goxstyles.Style
	DisclaimerIcon goxstyles.Style
}

func buildHomeStyles(p Palette) HomeStyles {
	return HomeStyles{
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
			BorderBottom:  "3px solid " + p.Accent,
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
