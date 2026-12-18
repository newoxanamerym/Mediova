package store

import "math/rand/v2"

// LiveComment represents a realistic supporter comment displayed in the live community feed.
type LiveComment struct {
	Seq     int
	Name    string
	Message string
	TimeAgo string
	Method  string
}

var baseSupporterComments = []LiveComment{
	{
		Name:    "Bro Kevin",
		Message: "Bro c'est trop propre ce downloader 🔥🔥",
		TimeAgo: "37m ago",
		Method:  "Djamo",
	},
	{
		Name:    "Yannick Z.",
		Message: "You're killing it man! Keep it up 💪",
		TimeAgo: "38m ago",
		Method:  "Wave",
	},
	{
		Name:    "Mariam T.",
		Message: "Merci pour l'outil, ça m'a sauvé la vie hier 🙏😭",
		TimeAgo: "40m ago",
		Method:  "Orange",
	},
	{
		Name:    "Jordan P.",
		Message: "Bro the MP3 export is insane, thanks man 🎧",
		TimeAgo: "42m ago",
		Method:  "Card",
	},
	{
		Name:    "Anonymous",
		Message: "Même pas une pub, c'est rare 😂 Bravo bro !",
		TimeAgo: "44m ago",
		Method:  "MTN",
	},
	{
		Name:    "Kader S.",
		Message: "Huge respect for the work, my guy! 🚀",
		TimeAgo: "46m ago",
		Method:  "Djamo",
	},
	{
		Name:    "Chloé M.",
		Message: "Super pratique pour mes montages, merci ❤️",
		TimeAgo: "48m ago",
		Method:  "Card",
	},
	{
		Name:    "Ismaël B.",
		Message: "Bro it downloads at lightning speed ⚡",
		TimeAgo: "50m ago",
		Method:  "Wave",
	},
	{
		Name:    "Tony R.",
		Message: "Dude, best downloader ever. Coffee's on me ☕",
		TimeAgo: "52m ago",
		Method:  "Card",
	},
	{
		Name:    "Rokia D.",
		Message: "Petit don pour te soutenir, tu le mérites 🥰",
		TimeAgo: "54m ago",
		Method:  "Moov",
	},
	{
		Name:    "Anonymous",
		Message: "Clip trimming is a game changer 🤯",
		TimeAgo: "56m ago",
		Method:  "Djamo",
	},
	{
		Name:    "Josué A.",
		Message: "Bro j'utilise ça tous les jours, force à toi 🙌",
		TimeAgo: "58m ago",
		Method:  "Orange",
	},
	{
		Name:    "Léa F.",
		Message: "Interface clean, zéro prise de tête 👌",
		TimeAgo: "1h ago",
		Method:  "Card",
	},
	{
		Name:    "Ben O.",
		Message: "Legend! Keep shipping features bro 🛠️🔥",
		TimeAgo: "1h ago",
		Method:  "Card",
	},
	{
		Name:    "Salif K.",
		Message: "Mon gars, merci pour les téléchargements gratuits 🙏",
		TimeAgo: "1h ago",
		Method:  "MTN",
	},
	{
		Name:    "Inès G.",
		Message: "So happy I found this, thank you! 😍",
		TimeAgo: "1h ago",
		Method:  "Djamo",
	},
	{Name: "Anonymous", Message: "Petit café pour le dev 😎☕", TimeAgo: "1h ago", Method: "Wave"},
	{
		Name:    "Emmanuel Y.",
		Message: "Bro, dark mode looks so good 🌙",
		TimeAgo: "1h ago",
		Method:  "Djamo",
	},
	{
		Name:    "Sam W.",
		Message: "Works perfectly on my phone, thanks mate 📱👍",
		TimeAgo: "1h ago",
		Method:  "Card",
	},
	{
		Name:    "Mamadou L.",
		Message: "Allez bro, on est derrière toi ! 💯",
		TimeAgo: "1h ago",
		Method:  "Orange",
	},
	{
		Name:    "Gnagne P.",
		Message: "Frérot, ça télécharge à la vitesse de l'éclair ⚡",
		TimeAgo: "1h ago",
		Method:  "Djamo",
	},
	{
		Name:    "Olivia H.",
		Message: "No ads, no sign-up, just works. Love it 💜",
		TimeAgo: "1h ago",
		Method:  "Card",
	},
	{
		Name:    "Brice T.",
		Message: "Le trimming de clips est une dinguerie 🤯",
		TimeAgo: "1h ago",
		Method:  "Wave",
	},
	{
		Name:    "Anonymous",
		Message: "Tiny tip for a tool I use daily 🙌",
		TimeAgo: "1h ago",
		Method:  "MTN",
	},
	{
		Name:    "Fanta C.",
		Message: "Gros respect pour le boulot, bro ! 🚀🔥",
		TimeAgo: "1h ago",
		Method:  "Moov",
	},
	{
		Name:    "Ryan D.",
		Message: "Bro this saved my whole editing workflow 🎬",
		TimeAgo: "2h ago",
		Method:  "Card",
	},
	{
		Name:    "Aya N.",
		Message: "Trop content de l'avoir trouvé, merci ! 😍",
		TimeAgo: "2h ago",
		Method:  "Djamo",
	},
	{
		Name:    "Michael J.",
		Message: "Fast, clean, free. What more could you want? 👏",
		TimeAgo: "2h ago",
		Method:  "Card",
	},
	{
		Name:    "Hamed S.",
		Message: "Ça marche nickel sur mon téléphone 📱👍",
		TimeAgo: "2h ago",
		Method:  "Orange",
	},
	{
		Name:    "Anonymous",
		Message: "Keep Mediova ad-free bro, we love it 🫶",
		TimeAgo: "2h ago",
		Method:  "Djamo",
	},
	{
		Name:    "Cédric K.",
		Message: "Le mode sombre c'est la classe, bravo 🌙",
		TimeAgo: "2h ago",
		Method:  "Wave",
	},
	{
		Name:    "Priya L.",
		Message: "Thank you for building this, seriously 🙏✨",
		TimeAgo: "2h ago",
		Method:  "Card",
	},
	{
		Name:    "Moustapha B.",
		Message: "Mon frère, continue comme ça, on te soutient 💪",
		TimeAgo: "3h ago",
		Method:  "Djamo",
	},
	{
		Name:    "Chris A.",
		Message: "Legit the best media downloader out there 🏆",
		TimeAgo: "3h ago",
		Method:  "Card",
	},
	{
		Name:    "Esther Y.",
		Message: "Merci pour le café offert à tous 😄☕",
		TimeAgo: "3h ago",
		Method:  "MTN",
	},
}

// RandomizeSupporters returns a freshly shuffled slice of 20 realistic supporter comments.
func RandomizeSupporters() []LiveComment {
	out := make([]LiveComment, len(baseSupporterComments))
	copy(out, baseSupporterComments)
	rand.Shuffle(len(out), func(i, j int) {
		out[i], out[j] = out[j], out[i]
	})
	for i := range out {
		out[i].Seq = i + 1
	}
	return out
}
