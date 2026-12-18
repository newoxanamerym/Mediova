package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// PageStyles holds styles for secondary content pages (About, Features, FAQ, NotFound).
type PageStyles struct {
	PageWrap     goxstyles.Style
	PageCard     goxstyles.Style
	PageTitle    goxstyles.Style
	PageLead     goxstyles.Style
	FaqList      goxstyles.Style
	FaqItem      goxstyles.Style
	FaqQ         goxstyles.Style
	FaqA         goxstyles.Style
	NotFoundWrap goxstyles.Style
}

func buildPageStyles(p Palette) PageStyles {
	return PageStyles{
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
		NotFoundWrap: goxstyles.Style{
			TextAlign: "center",
			Padding:   "64px 20px",
		},
	}
}
