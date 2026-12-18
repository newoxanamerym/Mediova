package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// CommunityStyles holds styles for the community support card and supporters list.
type CommunityStyles struct {
	CommunityRow        goxstyles.Style
	CommunitySolo       goxstyles.Style
	SupportersSec       goxstyles.Style
	SupportersHeadRow   goxstyles.Style
	SupportersHead      goxstyles.Style
	LiveBadge           goxstyles.Style
	LiveDot             goxstyles.Style
	SupportersList      goxstyles.Style
	SupporterItem       goxstyles.Style
	SupporterHead       goxstyles.Style
	SupporterName       goxstyles.Style
	SupporterMeta       goxstyles.Style
	SupporterTime       goxstyles.Style
	SupporterSmile      goxstyles.Style
	SupporterMsg        goxstyles.Style
	SupportCard         goxstyles.Style
	SupportBadge        goxstyles.Style
	SupportSocialProof  goxstyles.Style
	SupportTitle        goxstyles.Style
	SupportSub          goxstyles.Style
	SupportActions      goxstyles.Style
	SupportPrimaryBtn   goxstyles.Style
	SupportSecondaryBtn goxstyles.Style
	SupportBtnLeft      goxstyles.Style
	SupportBtnText      goxstyles.Style
	SupportBtnSub       goxstyles.Style
	SupportBtnTag       goxstyles.Style
	SupportStrip        goxstyles.Style
	SupportStripLeft    goxstyles.Style
	SupportStripIcon    goxstyles.Style
	SupportStripCopy    goxstyles.Style
	SupportStripTitle   goxstyles.Style
	SupportStripSub     goxstyles.Style
	SupportStripBtns    goxstyles.Style
	SupportMiniPrimary  goxstyles.Style
	SupportMiniSecond   goxstyles.Style
}

func buildCommunityStyles(p Palette) CommunityStyles {
	commBase := goxstyles.Style{
		Width:               "100%",
		MaxWidth:            "1080px",
		BoxSizing:           "border-box",
		Padding:             "12px 20px 64px",
		Display:             "grid",
		GridTemplateColumns: "1fr",
		Md:                  &goxstyles.Style{GridTemplateColumns: "minmax(0, 420px) minmax(0, 1fr)"},
		Gap:                 "36px",
		AlignItems:          "start",
	}

	actionLinkBase := goxstyles.Style{
		Display:        "flex",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "100%",
		BoxSizing:      "border-box",
		Padding:        "12px 14px",
		Radius:         "14px",
		Cursor:         "pointer",
		Transition:     "all 0.18s ease",
		Extra:          map[string]string{"text-decoration": "none"},
	}

	return CommunityStyles{
		CommunityRow: commBase,
		CommunitySolo: commBase.Merge(goxstyles.Style{
			GridTemplateColumns: "minmax(0, 420px)",
			JustifyContent:      "center",
		}),
		SupportersSec: goxstyles.Style{
			MinWidth:  "0",
			TextAlign: "left",
		},
		SupportersHeadRow: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "10px",
			MarginBottom:   "14px",
		},
		SupportersHead: goxstyles.Style{
			FontSize:   "1.05rem",
			FontWeight: "700",
			Color:      p.Text,
		},
		LiveBadge: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "6px",
			Padding:    "3px 9px",
			Radius:     "9999px",
			Bg:         "rgba(16, 185, 129, 0.12)",
			Border:     "1px solid rgba(16, 185, 129, 0.32)",
			Color:      "#10b981",
			FontSize:   "0.7rem",
			FontWeight: "800",
			Extra:      map[string]string{"letter-spacing": "0.05em"},
		},
		LiveDot: goxstyles.Style{
			Width:         "7px",
			Height:        "7px",
			Radius:        "50%",
			Bg:            "#10b981",
			Keyframes:     []goxstyles.Keyframes{liveDotKF},
			Animation:     "mediovaLiveDot 1.6s ease-in-out infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		SupportersList: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "10px",
			Overflow:      "hidden",
		},
		SupporterItem: goxstyles.Style{
			Padding:        "12px 14px",
			Bg:             p.Surface,
			Border:         "1px solid " + p.Border,
			Radius:         "14px",
			BackdropFilter: "blur(14px)",
			Keyframes:      []goxstyles.Keyframes{liveInKF},
			Animation:      "mediovaLiveIn 0.45s cubic-bezier(0.16, 1, 0.3, 1)",
			ReducedMotion:  goxstyles.ReducedMotionNone(),
		},
		SupporterHead: goxstyles.Style{
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "8px",
			MarginBottom:   "4px",
		},
		SupporterName: goxstyles.Style{
			FontWeight: "700",
			FontSize:   "0.88rem",
			Color:      p.Text,
		},
		SupporterMeta: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "8px",
		},
		SupporterTime: goxstyles.Style{
			FontSize: "0.74rem",
			Color:    p.Muted,
		},
		SupporterSmile: goxstyles.Style{
			FontSize:   "0.72rem",
			FontWeight: "600",
			Padding:    "2px 7px",
			Radius:     "9999px",
			Bg:         p.BadgeBg,
			Color:      p.BadgeText,
		},
		SupporterMsg: goxstyles.Style{
			FontSize: "0.84rem",
			Color:    p.Muted,
			Extra:    map[string]string{"line-height": "1.4"},
		},
		SupportCard: goxstyles.Style{
			Bg:             p.Surface,
			Border:         "1.5px solid rgba(244, 63, 94, 0.30)",
			Radius:         "20px",
			Padding:        "22px",
			Shadow:         "0 16px 40px rgba(244, 63, 94, 0.12)",
			BackdropFilter: "blur(20px)",
			Display:        "flex",
			FlexDirection:  "column",
			AlignItems:     "flex-start",
			TextAlign:      "left",
			Gap:            "12px",
		},
		SupportBadge: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "6px",
			Padding:    "5px 11px",
			Radius:     "9999px",
			Bg:         "rgba(244, 63, 94, 0.10)",
			Border:     "1px solid rgba(244, 63, 94, 0.32)",
			Color:      "#f43f5e",
			FontSize:   "0.75rem",
			FontWeight: "700",
		},
		SupportSocialProof: goxstyles.Style{
			Display:    "inline-flex",
			AlignItems: "center",
			Gap:        "7px",
			Padding:    "6px 11px",
			Radius:     "10px",
			Bg:         "rgba(16, 185, 129, 0.10)",
			Border:     "1px solid rgba(16, 185, 129, 0.28)",
			Color:      "#10b981",
			FontSize:   "0.8rem",
			FontWeight: "700",
		},
		SupportTitle: goxstyles.Style{
			FontSize:   "1.2rem",
			FontWeight: "800",
			Color:      p.Text,
		},
		SupportSub: goxstyles.Style{
			FontSize: "0.86rem",
			Color:    p.Muted,
			Extra:    map[string]string{"line-height": "1.45"},
		},
		SupportActions: goxstyles.Style{
			Width:         "100%",
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "10px",
			MarginTop:     "4px",
		},
		SupportPrimaryBtn: actionLinkBase.Merge(goxstyles.Style{
			Color:  "#ffffff",
			Border: "1px solid transparent",
			Shadow: "0 8px 22px rgba(244, 63, 94, 0.32)",
			Extra:  map[string]string{"background": "linear-gradient(135deg, #f43f5e 0%, #f59e0b 100%)", "text-decoration": "none"},
			Hover:  &goxstyles.Style{Transform: "translateY(-1px)", Extra: map[string]string{"background": "linear-gradient(135deg, #e11d48 0%, #d97706 100%)", "text-decoration": "none"}},
		}),
		SupportSecondaryBtn: actionLinkBase.Merge(goxstyles.Style{
			Bg:     p.Surface2,
			Border: "1px solid rgba(244, 63, 94, 0.30)",
			Color:  p.Text,
			Hover:  &goxstyles.Style{Border: "1px solid #f43f5e", Transform: "translateY(-1px)"},
		}),
		SupportBtnLeft: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "10px",
			MinWidth:   "0",
		},
		SupportBtnText: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "2px",
			FontSize:      "0.9rem",
			FontWeight:    "700",
		},
		SupportBtnSub: goxstyles.Style{
			FontSize:   "0.75rem",
			FontWeight: "500",
			Opacity:    "0.85",
		},
		SupportBtnTag: goxstyles.Style{
			FontSize:   "0.68rem",
			FontWeight: "700",
			Padding:    "3px 8px",
			Radius:     "9999px",
			Bg:         "rgba(255, 255, 255, 0.22)",
			Color:      "#ffffff",
			FlexShrink: "0",
		},
		SupportStrip: goxstyles.Style{
			MarginTop:      "22px",
			Padding:        "14px 16px",
			Radius:         "16px",
			Bg:             "rgba(244, 63, 94, 0.08)",
			Border:         "1.5px solid rgba(244, 63, 94, 0.30)",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "space-between",
			Gap:            "14px",
			FlexWrap:       "wrap",
			Shadow:         "0 8px 24px rgba(244, 63, 94, 0.10)",
		},
		SupportStripLeft: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "12px",
			MinWidth:   "0",
		},
		SupportStripIcon: goxstyles.Style{
			Width:          "38px",
			Height:         "38px",
			Radius:         "12px",
			Color:          "#ffffff",
			Display:        "inline-flex",
			AlignItems:     "center",
			JustifyContent: "center",
			FlexShrink:     "0",
			Shadow:         "0 6px 16px rgba(244, 63, 94, 0.32)",
			Extra:          map[string]string{"background": "linear-gradient(135deg, #f43f5e 0%, #f59e0b 100%)"},
		},
		SupportStripCopy: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "2px",
			TextAlign:     "left",
		},
		SupportStripTitle: goxstyles.Style{
			FontSize:   "0.92rem",
			FontWeight: "800",
			Color:      p.Text,
		},
		SupportStripSub: goxstyles.Style{
			FontSize: "0.78rem",
			Color:    p.Muted,
		},
		SupportStripBtns: goxstyles.Style{
			Display:    "flex",
			AlignItems: "center",
			Gap:        "8px",
			FlexWrap:   "wrap",
		},
		SupportMiniPrimary: baseBtn.Merge(goxstyles.Style{
			Padding:    "9px 15px",
			Radius:     "11px",
			Color:      "#ffffff",
			FontSize:   "0.84rem",
			FontWeight: "700",
			Shadow:     "0 6px 18px rgba(244, 63, 94, 0.32)",
			Extra:      map[string]string{"background": "linear-gradient(135deg, #f43f5e 0%, #f59e0b 100%)", "text-decoration": "none"},
			Hover:      &goxstyles.Style{Transform: "translateY(-1px)", Extra: map[string]string{"background": "linear-gradient(135deg, #e11d48 0%, #d97706 100%)", "text-decoration": "none"}},
		}),
		SupportMiniSecond: baseBtn.Merge(goxstyles.Style{
			Padding:    "9px 14px",
			Radius:     "11px",
			Bg:         p.Surface,
			Border:     "1px solid rgba(244, 63, 94, 0.32)",
			Color:      p.Text,
			FontSize:   "0.84rem",
			FontWeight: "600",
			Extra:      map[string]string{"text-decoration": "none"},
			Hover:      &goxstyles.Style{Border: "1px solid #f43f5e", Transform: "translateY(-1px)"},
		}),
	}
}
