package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// VideoStyles holds styles for video lookup overlay, loading animation, preview card, clip editor, format picker, and download progress.
type VideoStyles struct {
	OverlayBackdrop     goxstyles.Style
	OverlayScrim        goxstyles.Style
	OverlayModal        goxstyles.Style
	OverlayModalCompact goxstyles.Style
	OverlayCloseBtn     goxstyles.Style
	LoaderWrap          goxstyles.Style
	LoaderOrbit         goxstyles.Style
	LoaderPulse         goxstyles.Style
	LoaderRingOuter     goxstyles.Style
	LoaderRingInner     goxstyles.Style
	LoaderCore          goxstyles.Style
	LoaderTitle         goxstyles.Style
	LoaderSub           goxstyles.Style
	LoaderNotice        goxstyles.Style
	LoaderUrlPill       goxstyles.Style
	LoaderSkeleton      goxstyles.Style
	LoaderShimmer       goxstyles.Style
	LoaderShimmerSm     goxstyles.Style
	ErrorBox            goxstyles.Style
	ErrorIconWrap       goxstyles.Style
	ErrorTitle          goxstyles.Style
	ErrorMsg            goxstyles.Style
	ErrorCloseBtn       goxstyles.Style
	Container           goxstyles.Style
	StateLoading        goxstyles.Style
	Spinner             goxstyles.Style
	BtnSpinner          goxstyles.Style
	StateError          goxstyles.Style
	StateResult         goxstyles.Style
	VideoCard           goxstyles.Style
	VideoLeft           goxstyles.Style
	ThumbWrap           goxstyles.Style
	ThumbImg            goxstyles.Style
	ThumbVideo          goxstyles.Style
	SourceBadge         goxstyles.Style
	ClipRow             goxstyles.Style
	ClipHead            goxstyles.Style
	ClipToggle          goxstyles.Style
	ClipPreviewBtn      goxstyles.Style
	ClipInputs          goxstyles.Style
	ClipPlayerWrap      goxstyles.Style
	ClipIframe          goxstyles.Style
	ClipTimeline        goxstyles.Style
	ClipTrack           goxstyles.Style
	ClipScale           goxstyles.Style
	ClipDurBadge        goxstyles.Style
	ClipFields          goxstyles.Style
	ClipInput           goxstyles.Style
	ClipInputErr        goxstyles.Style
	ClipSep             goxstyles.Style
	ClipHint            goxstyles.Style
	ClipHintErr         goxstyles.Style
	VideoMeta           goxstyles.Style
	VideoTitle          goxstyles.Style
	VideoAuthor         goxstyles.Style
	FormatSection       goxstyles.Style
	FormatHead          goxstyles.Style
	FormatLabel         goxstyles.Style
	SegToggle           goxstyles.Style
	SegBtn              goxstyles.Style
	SegBtnActive        goxstyles.Style
	FormatGrid          goxstyles.Style
	FormatOpt           goxstyles.Style
	FormatOptSel        goxstyles.Style
	FormatRes           goxstyles.Style
	FormatName          goxstyles.Style
	FormatHint          goxstyles.Style
	FormatMeta          goxstyles.Style
	TagExt              goxstyles.Style
	TagSize             goxstyles.Style
	DownloadBtn         goxstyles.Style
	DownloadBusy        goxstyles.Style
	DlProgress          goxstyles.Style
	DlProgressErr       goxstyles.Style
	DlBar               goxstyles.Style
	DlStatus            goxstyles.Style
	DlTitle             goxstyles.Style
	DlDetail            goxstyles.Style
	DlFallback          goxstyles.Style
	DlCancel            goxstyles.Style
}

func buildVideoStyles(p Palette) VideoStyles {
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

	overlayModalBase := goxstyles.Style{
		Position:       "relative",
		ZIndex:         "1",
		Width:          "100%",
		MaxWidth:       "980px",
		MaxHeight:      "90vh",
		OverflowY:      "auto",
		BoxSizing:      "border-box",
		Bg:             p.Surface,
		Border:         "1px solid " + p.CardBorder,
		Radius:         "24px",
		Padding:        "24px",
		Md:             &goxstyles.Style{Padding: "28px"},
		Shadow:         p.CardShadow,
		BackdropFilter: "blur(24px)",
		Keyframes:      []goxstyles.Keyframes{modalInKF},
		Animation:      "mediovaModalIn 0.28s cubic-bezier(0.16, 1, 0.3, 1)",
		ReducedMotion:  goxstyles.ReducedMotionNone(),
	}

	shimmerBase := goxstyles.Style{
		Height:        "12px",
		Radius:        "9999px",
		Keyframes:     []goxstyles.Keyframes{shimmerKF},
		Animation:     "mediovaShimmer 1.6s ease-in-out infinite",
		ReducedMotion: goxstyles.ReducedMotionNone(),
		Extra: map[string]string{
			"background":      "linear-gradient(90deg, " + p.Surface2 + " 25%, " + p.BadgeBg + " 50%, " + p.Surface2 + " 75%)",
			"background-size": "200% 100%",
		},
	}

	return VideoStyles{
		OverlayBackdrop: goxstyles.Style{
			Position:       "fixed",
			ZIndex:         "1000",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Padding:        "16px",
			BoxSizing:      "border-box",
			Bg:             p.OverlayBg,
			BackdropFilter: "blur(14px)",
			Keyframes:      []goxstyles.Keyframes{overlayInKF},
			Animation:      "mediovaOverlayIn 0.22s ease-out",
			ReducedMotion:  goxstyles.ReducedMotionNone(),
			Extra:          map[string]string{"inset": "0"},
		},
		OverlayScrim: goxstyles.Style{
			Position: "absolute",
			Width:    "100%",
			Height:   "100%",
			Bg:       "transparent",
			Border:   "none",
			Padding:  "0",
			Cursor:   "pointer",
			Extra:    map[string]string{"inset": "0"},
		},
		OverlayModal: overlayModalBase,
		OverlayModalCompact: overlayModalBase.Merge(goxstyles.Style{
			MaxWidth: "480px",
			Padding:  "32px 28px",
		}),
		OverlayCloseBtn: baseBtn.Merge(goxstyles.Style{
			Position: "absolute",
			Top:      "14px",
			Right:    "14px",
			ZIndex:   "10",
			Width:    "36px",
			Height:   "36px",
			Radius:   "50%",
			Bg:       p.Surface2,
			Border:   "1px solid " + p.Border,
			Color:    p.Muted,
			Padding:  "0",
			Hover: &goxstyles.Style{
				Bg:        p.IconBtnHover,
				Color:     p.Text,
				Transform: "scale(1.06)",
			},
		}),
		LoaderWrap: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
			TextAlign:     "center",
			Gap:           "14px",
			Padding:       "12px 4px 4px",
		},
		LoaderOrbit: goxstyles.Style{
			Position:       "relative",
			Width:          "92px",
			Height:         "92px",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			MarginBottom:   "6px",
		},
		LoaderPulse: goxstyles.Style{
			Position:      "absolute",
			Width:         "86px",
			Height:        "86px",
			Radius:        "50%",
			Border:        "2px solid " + p.Accent,
			Keyframes:     []goxstyles.Keyframes{pulseRingKF},
			Animation:     "mediovaPulseRing 1.8s cubic-bezier(0.24, 0, 0.38, 1) infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		LoaderRingOuter: goxstyles.Style{
			Position:      "absolute",
			Width:         "84px",
			Height:        "84px",
			Radius:        "50%",
			Border:        "3px solid " + p.Border,
			BorderTop:     "3px solid " + p.Accent,
			Keyframes:     []goxstyles.Keyframes{spinKF},
			Animation:     "mediovaSpin 1.1s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		LoaderRingInner: goxstyles.Style{
			Position:      "absolute",
			Width:         "64px",
			Height:        "64px",
			Radius:        "50%",
			Border:        "2px dashed " + p.BadgeBorder,
			BorderBottom:  "2px solid " + p.Accent,
			Keyframes:     []goxstyles.Keyframes{spinRevKF},
			Animation:     "mediovaSpinRev 1.6s linear infinite",
			ReducedMotion: goxstyles.ReducedMotionNone(),
		},
		LoaderCore: goxstyles.Style{
			Width:          "44px",
			Height:         "44px",
			Radius:         "50%",
			Color:          "#ffffff",
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Shadow:         "0 8px 24px rgba(0, 102, 255, 0.38)",
			Extra:          map[string]string{"background": p.AccentGrad},
		},
		LoaderTitle: goxstyles.Style{
			FontSize:   "1.2rem",
			FontWeight: "700",
			Color:      p.Text,
		},
		LoaderSub: goxstyles.Style{
			FontSize:  "0.88rem",
			Color:     p.Muted,
			MaxWidth:  "340px",
			MarginTop: "-4px",
			Extra:     map[string]string{"line-height": "1.45"},
		},
		LoaderNotice: goxstyles.Style{
			Display:        "inline-flex",
			AlignItems:     "center",
			JustifyContent: "center",
			Gap:            "8px",
			MaxWidth:       "390px",
			Padding:        "8px 12px",
			Radius:         "12px",
			Bg:             p.BadgeBg,
			Border:         "1px solid " + p.BadgeBorder,
			Color:          p.BadgeText,
			FontSize:       "0.78rem",
			FontWeight:     "500",
			Extra:          map[string]string{"line-height": "1.4"},
		},
		LoaderUrlPill: goxstyles.Style{
			MaxWidth:   "100%",
			Padding:    "6px 12px",
			Radius:     "9999px",
			Bg:         p.Surface2,
			Border:     "1px solid " + p.Border,
			Color:      p.BadgeText,
			FontSize:   "0.78rem",
			FontWeight: "500",
			Overflow:   "hidden",
			WhiteSpace: "nowrap",
			Extra:      map[string]string{"text-overflow": "ellipsis"},
		},
		LoaderSkeleton: goxstyles.Style{
			Width:         "100%",
			Display:       "flex",
			FlexDirection: "column",
			Gap:           "10px",
			MarginTop:     "10px",
			Padding:       "14px",
			Radius:        "14px",
			Bg:            p.Surface2,
			Border:        "1px solid " + p.Border,
			BoxSizing:     "border-box",
		},
		LoaderShimmer:   shimmerBase.Merge(goxstyles.Style{Width: "100%"}),
		LoaderShimmerSm: shimmerBase.Merge(goxstyles.Style{Width: "64%"}),
		ErrorBox: goxstyles.Style{
			Display:       "flex",
			FlexDirection: "column",
			AlignItems:    "center",
			TextAlign:     "center",
			Gap:           "12px",
			Padding:       "10px 4px 4px",
		},
		ErrorIconWrap: goxstyles.Style{
			Width:          "52px",
			Height:         "52px",
			Radius:         "50%",
			Bg:             p.ErrorBg,
			Border:         "1px solid " + p.ErrorBorder,
			Color:          p.ErrorText,
			Display:        "flex",
			AlignItems:     "center",
			JustifyContent: "center",
		},
		ErrorTitle: goxstyles.Style{
			FontSize:   "1.1rem",
			FontWeight: "700",
			Color:      p.Text,
		},
		ErrorMsg: goxstyles.Style{
			FontSize: "0.9rem",
			Color:    p.ErrorText,
			MaxWidth: "360px",
			Extra:    map[string]string{"line-height": "1.5"},
		},
		ErrorCloseBtn: baseBtn.Merge(goxstyles.Style{
			MarginTop:  "4px",
			Padding:    "10px 20px",
			Radius:     "12px",
			Bg:         p.Surface2,
			Border:     "1px solid " + p.Border,
			Color:      p.Text,
			FontSize:   "0.88rem",
			FontWeight: "600",
			Hover:      &goxstyles.Style{Bg: p.IconBtnHover},
		}),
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
			Width: "100%",
		},
		VideoCard: goxstyles.Style{
			Display:             "grid",
			GridTemplateColumns: "1fr",
			Md:                  &goxstyles.Style{GridTemplateColumns: "330px minmax(0, 1fr)"},
			Gap:                 "28px",
			PaddingTop:          "8px",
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
			Bg:         "transparent",
			Border:     "1px solid " + p.Border,
			Radius:     "8px",
			Padding:    "4px 10px",
			Color:      p.Accent,
			FontSize:   "0.78rem",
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
			Bg:         "transparent",
			Border:     "1px solid " + p.Border,
			Radius:     "8px",
			Padding:    "6px 12px",
			Color:      p.Text,
			FontSize:   "0.8rem",
			FontWeight: "600",
		}),
	}
}
