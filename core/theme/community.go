package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// CommunityStyles holds styles for the community goal widget and supporters list.
type CommunityStyles struct {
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
		AlignItems:          "center",
	}

	return CommunityStyles{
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
	}
}
