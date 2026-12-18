package theme

// Set holds all compiled GoVex styles for a given theme polarity, composed from domain groups.
type Set struct {
	LayoutStyles
	HomeStyles
	VideoStyles
	PageStyles
	CommunityStyles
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
	return Set{
		LayoutStyles:    buildLayoutStyles(p),
		HomeStyles:      buildHomeStyles(p),
		VideoStyles:     buildVideoStyles(p),
		PageStyles:      buildPageStyles(p),
		CommunityStyles: buildCommunityStyles(p),
	}
}
