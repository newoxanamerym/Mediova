package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// LayoutStyles holds styles for the outer application shell, header, navigation, and footer.
type LayoutStyles struct {
	Shell           goxstyles.Style
	Header          goxstyles.Style
	BrandLink       goxstyles.Style
	BrandLogo       goxstyles.Style
	BrandText       goxstyles.Style
	BrandTextAccent goxstyles.Style
	NavWrap         goxstyles.Style
	NavLink         goxstyles.Style
	NavActive       goxstyles.Style
	HeaderActions   goxstyles.Style
	ThemeSwitchBtn  goxstyles.Style
	ThemeTrack      goxstyles.Style
	ThemeThumbOn    goxstyles.Style
	ThemeThumbOff   goxstyles.Style
	TipPillBtn      goxstyles.Style
	MainShell       goxstyles.Style
	Footer          goxstyles.Style
	FooterLink      goxstyles.Style
	FooterSep       goxstyles.Style
}

func buildLayoutStyles(p Palette) LayoutStyles {
	return LayoutStyles{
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
			Gap:        "10px",
			Padding:    "4px 2px",
			Extra:      map[string]string{"text-decoration": "none"},
		},
		BrandLogo: goxstyles.Style{
			Height:  "34px",
			Width:   "34px",
			Display: "block",
			Extra:   map[string]string{"filter": "drop-shadow(0 4px 10px rgba(0, 102, 255, 0.22))"},
		},
		BrandText: goxstyles.Style{
			FontSize:   "1.35rem",
			FontWeight: "800",
			Color:      p.Text,
			Extra: map[string]string{
				"letter-spacing": "-0.04em",
				"line-height":    "1",
			},
		},
		BrandTextAccent: goxstyles.Style{
			Color: p.Accent,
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
	}
}
