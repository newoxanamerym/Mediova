package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"mediova/internal/cache"
	"mediova/internal/formats"
	"mediova/internal/handlers"
	"mediova/internal/jobs"
	"mediova/utils"
)

var (
	mu      sync.RWMutex
	cacheDB *cache.Cache
	jobsMgr *jobs.Manager
	handler *handlers.Handler

	formatIDRegex = regexp.MustCompile(`^[a-zA-Z0-9+_-]{1,64}$`)
	urlExtractRe  = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
)

// Init wires the shared backend services for GoVex components.
func Init(c *cache.Cache, j *jobs.Manager, h *handlers.Handler) {
	mu.Lock()
	defer mu.Unlock()
	cacheDB = c
	jobsMgr = j
	handler = h
}

func getServices() (*cache.Cache, *jobs.Manager, *handlers.Handler) {
	mu.RLock()
	defer mu.RUnlock()
	return cacheDB, jobsMgr, handler
}

// NormalizeURL trims, prepends https:// when needed, and validates the URL.
func NormalizeURL(raw string) (string, bool) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", false
	}
	if !strings.HasPrefix(strings.ToLower(u), "http://") && !strings.HasPrefix(strings.ToLower(u), "https://") {
		if strings.Contains(u, ".") {
			u = "https://" + u
		} else {
			return "", false
		}
	}
	parsed, err := url.ParseRequestURI(u)
	if err != nil || parsed.Host == "" {
		return "", false
	}
	return u, true
}

// ExtractURL returns the first http(s) URL found inside arbitrary text.
func ExtractURL(raw string) string {
	return urlExtractRe.FindString(strings.TrimSpace(raw))
}

// LookupInfo validates the URL and fetches media metadata + formats.
func LookupInfo(rawURL string) (*formats.VideoInfo, error) {
	_, _, h := getServices()
	if h == nil {
		return nil, errors.New("Server is still starting up. Please try again.")
	}
	if !utils.ValidateURL(rawURL) {
		return nil, errors.New(utils.UnsupportedMessage(rawURL))
	}
	raw, _, err := h.Lookup(rawURL)
	if err != nil {
		return nil, err
	}
	var info formats.VideoInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, errors.New("Could not read this video's details. Please try again.")
	}
	return &info, nil
}

// StartDownload validates parameters and starts a background download job.
func StartDownload(rawURL, formatID, title string, start, end int, gif bool) (jobs.Snapshot, error) {
	_, jm, _ := getServices()
	if jm == nil {
		return jobs.Snapshot{}, errors.New("Server is still starting up. Please try again.")
	}
	if rawURL == "" || !utils.ValidateURL(rawURL) {
		return jobs.Snapshot{}, errors.New(utils.UnsupportedMessage(rawURL))
	}
	if !formatIDRegex.MatchString(formatID) {
		return jobs.Snapshot{}, errors.New("Invalid format selected.")
	}
	clip := jobs.Clip{Start: start, End: end, GIF: gif}
	if err := clip.Validate(); err != nil {
		return jobs.Snapshot{}, err
	}
	if clip.Enabled() {
		_, _, isSubtitle := formats.ParseSubtitleFormat(formatID)
		if isSubtitle || strings.HasPrefix(formatID, "photo-") {
			return jobs.Snapshot{}, errors.New("Clips are only available for video and audio.")
		}
		if clip.GIF && IsAudioOnlyFormat(formatID) {
			return jobs.Snapshot{}, errors.New("GIF export is only available for video formats.")
		}
	}
	job := jm.StartClip(rawURL, formatID, utils.SanitizeTitle(title), clip)
	return job.Snapshot(), nil
}

// GetJobSnapshot returns the current snapshot for a background download job.
func GetJobSnapshot(id string) (jobs.Snapshot, bool) {
	_, jm, _ := getServices()
	if jm == nil || id == "" {
		return jobs.Snapshot{}, false
	}
	job, ok := jm.Get(id)
	if !ok {
		return jobs.Snapshot{}, false
	}
	return job.Snapshot(), true
}

// CancelDownload cancels an active download job by ID.
func CancelDownload(id string) bool {
	_, jm, _ := getServices()
	if jm == nil || id == "" {
		return false
	}
	return jm.Cancel(id)
}

// SupporterItem represents a public supporter entry from Myhappr.
type SupporterItem struct {
	SupporterName string `json:"supporter_name"`
	IsAnonymous   bool   `json:"is_anonymous"`
	SmileCount    int    `json:"smile_count"`
	Message       string `json:"message"`
	CreatorReply  string `json:"creator_reply"`
}

const (
	myhapprSupportersURL = "https://api.myhappr.com/api/v1/public/subpages/samueltuoyo/saveit/supporters?limit=20"
	supportersCacheKey   = "supporters:v1"
)

// FetchSupporters returns cached or fresh public Myhappr supporters.
func FetchSupporters(ctx context.Context) []SupporterItem {
	c, _, _ := getServices()
	parse := func(body []byte) []SupporterItem {
		var payload struct {
			Data struct {
				Items []SupporterItem `json:"items"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			return nil
		}
		return payload.Data.Items
	}

	if c != nil {
		if cached, ok := c.Get(supportersCacheKey); ok {
			return parse(cached)
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, myhapprSupportersURL, nil)
	if err != nil {
		return nil
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil || len(body) == 0 {
		return nil
	}
	if c != nil {
		c.Set(supportersCacheKey, body, 5*time.Minute)
	}
	return parse(body)
}

// IsAudioOnlyFormat reports whether the format ID is audio-only.
func IsAudioOnlyFormat(formatID string) bool {
	f := strings.ToLower(formatID)
	return !strings.Contains(f, "+") && (strings.Contains(f, "audio") ||
		f == "139" || f == "140" || f == "141" || f == "249" || f == "250" || f == "251")
}

// SourceHost returns the clean hostname (without www.) for a URL.
func SourceHost(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

// ExtractYouTubeID extracts a YouTube video ID from watch, shorts, live, embed, or youtu.be URLs.
func ExtractYouTubeID(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host == "youtu.be" {
		parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
		if len(parts) > 0 {
			return parts[0]
		}
		return ""
	}
	if host == "youtube.com" || host == "m.youtube.com" || host == "music.youtube.com" {
		if v := u.Query().Get("v"); v != "" {
			return v
		}
		for _, prefix := range []string{"/shorts/", "/live/", "/embed/"} {
			if strings.HasPrefix(u.Path, prefix) {
				rest := strings.TrimPrefix(u.Path, prefix)
				id := strings.Split(rest, "/")[0]
				if len(id) >= 6 {
					return id
				}
			}
		}
	}
	return ""
}

// FormatClock formats seconds as m:ss or h:mm:ss.
func FormatClock(secFloat float64) string {
	sec := int(secFloat)
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

// ParseTimeInput parses "90", "1:30", or "1:02:05" into seconds.
func ParseTimeInput(raw string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) == 0 || len(parts) > 3 {
		return 0, false
	}
	sec := 0
	for i, p := range parts {
		if p == "" || len(p) > 5 {
			return 0, false
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return 0, false
		}
		if i > 0 && n > 59 {
			return 0, false
		}
		sec = sec*60 + n
	}
	return sec, true
}

// ParseTimeOK reports whether raw is a valid time string.
func ParseTimeOK(raw string) bool {
	_, ok := ParseTimeInput(raw)
	return ok
}

// ParseTimeOrZero parses raw or returns 0 if invalid.
func ParseTimeOrZero(raw string) int {
	sec, _ := ParseTimeInput(raw)
	return sec
}

// FormatBytes formats a byte count as KB, MB, or GB.
func FormatBytes(bytes int64) string {
	if bytes >= 1073741824 {
		return fmt.Sprintf("%.1f GB", float64(bytes)/1073741824.0)
	}
	if bytes >= 1048576 {
		return fmt.Sprintf("%d MB", (bytes+524288)/1048576)
	}
	return fmt.Sprintf("%d KB", (bytes+512)/1024)
}

// FormatETA formats remaining seconds into a human-friendly ETA string.
func FormatETA(sec int64) string {
	if sec <= 0 {
		return ""
	}
	if sec < 60 {
		return "less than a minute left"
	}
	min := (sec + 30) / 60
	if min < 60 {
		return fmt.Sprintf("about %d min left", min)
	}
	return fmt.Sprintf("about %d h %d min left", min/60, min%60)
}

// FriendlyQuality maps a Format to a user-friendly label and hint.
func FriendlyQuality(f formats.Format) (string, string) {
	if f.HasPhoto {
		if f.FormatID == "photo-all-zip" {
			return "All Photos", "ZIP archive"
		}
		name := f.Label
		if name == "" {
			name = "Photo"
		}
		hint := strings.ToUpper(f.Ext)
		if hint == "" {
			hint = "JPG"
		}
		if f.Height > 0 {
			hint = fmt.Sprintf("%dp", f.Height)
		}
		return name, hint
	}
	if f.HasVideo {
		h := f.Height
		name := "Video"
		switch {
		case h >= 2160:
			name = "4K"
		case h >= 1440:
			name = "2K"
		case h >= 1080:
			name = "Full HD"
		case h >= 720:
			name = "HD"
		case h >= 480:
			name = "Standard"
		case h >= 360:
			name = "Low"
		case h > 0:
			name = "Lowest"
		}
		hint := ""
		if h > 0 {
			hint = fmt.Sprintf("%dp", h)
		}
		return name, hint
	}
	if f.FormatID == "audio-mp3" || f.FormatID == "audio-m4a" {
		return strings.ToUpper(f.Ext), "Converted · plays anywhere"
	}
	kbps := 0
	if idx := strings.LastIndex(f.Label, "k)"); idx > 0 {
		sub := f.Label[:idx]
		if sp := strings.LastIndexAny(sub, " ("); sp >= 0 {
			kbps, _ = strconv.Atoi(sub[sp+1:])
		}
	}
	name := "Audio"
	switch {
	case kbps >= 160:
		name = "Best sound"
	case kbps >= 112:
		name = "High quality"
	case kbps >= 80:
		name = "Good quality"
	case kbps > 0:
		name = "Small file"
	}
	ext := strings.ToLower(f.Ext)
	hint := ""
	switch ext {
	case "m4a", "mp3":
		hint = "Plays on any device"
	case "webm", "opus":
		hint = "Best for Android & PC"
	}
	return name, hint
}

var langNames = map[string]string{
	"en": "English", "en-us": "English (US)", "en-gb": "English (UK)",
	"fr": "French", "es": "Spanish", "de": "German", "pt": "Portuguese",
	"pt-br": "Portuguese (Brazil)", "it": "Italian", "ja": "Japanese",
	"ko": "Korean", "zh": "Chinese", "zh-cn": "Chinese (Simplified)",
	"zh-tw": "Chinese (Traditional)", "ar": "Arabic", "ru": "Russian",
	"hi": "Hindi", "nl": "Dutch", "pl": "Polish", "tr": "Turkish",
	"vi": "Vietnamese", "id": "Indonesian", "uk": "Ukrainian",
}

// LanguageName returns a readable language name for a caption code.
func LanguageName(code string) string {
	if name, ok := langNames[strings.ToLower(strings.TrimSpace(code))]; ok {
		return name
	}
	return code
}

// DescribeJob produces the progress title and detail message for an active download.
func DescribeJob(snap jobs.Snapshot, formatID string, hasClip, isGIF bool) (string, string) {
	if snap.Status == jobs.StatusQueued {
		return "Starting...", "It will save to your device automatically."
	}
	if strings.HasPrefix(formatID, "subs-") {
		return "Getting your captions ready...", "An SRT file. It will save to your device automatically."
	}
	if strings.HasPrefix(formatID, "photo-") {
		if snap.Phase == "merging" || formatID == "photo-all-zip" {
			return "Almost done...", "Packaging photos into a ZIP archive."
		}
		return fmt.Sprintf("Getting your photo ready · %d%%", int(snap.Progress)), "It will save to your device automatically."
	}
	if snap.Phase == "converting" {
		if hasClip && isGIF {
			return fmt.Sprintf("Converting to GIF · %d%%", int(snap.Progress)), "Creating your animated GIF."
		}
		target := "MP3"
		if formatID == "audio-m4a" {
			target = "M4A"
		}
		return fmt.Sprintf("Converting audio · %d%%", int(snap.Progress)), "Converting the audio to " + target + "."
	}
	if snap.Phase == "merging" {
		return fmt.Sprintf("Merging streams · %d%%", int(snap.Progress)), "Joining the video and sound together."
	}
	if snap.Phase == "connecting" {
		return fmt.Sprintf("Connecting to source · %d%%", int(snap.Progress)), "Fetching media page details..."
	}
	if snap.Phase == "resolving" {
		return fmt.Sprintf("Resolving stream · %d%%", int(snap.Progress)), "Extracting direct stream URL & formats..."
	}
	if snap.Phase == "starting_dl" {
		return fmt.Sprintf("Starting download · %d%%", int(snap.Progress)), "Stream ready, beginning transfer..."
	}
	if snap.Total == 0 && snap.Phase == "" {
		return fmt.Sprintf("Initializing · %d%%", int(snap.Progress)), "Starting downloader engine..."
	}
	merged := strings.Contains(formatID, "+")
	title := "Getting your clip ready"
	if !hasClip {
		title = "Getting your file ready"
		if merged {
			if snap.Part > 1 {
				title = "Getting the sound"
			} else {
				title = "Getting the video"
			}
		}
	}
	title = fmt.Sprintf("%s · %d%%", title, int(snap.Progress))
	var bits []string
	if snap.Total > 0 {
		bits = append(bits, FormatBytes(snap.Done)+" of "+FormatBytes(snap.Total))
	}
	if eta := FormatETA(snap.ETA); eta != "" {
		bits = append(bits, eta)
	}
	detail := "It will save to your device automatically."
	if len(bits) > 0 {
		detail = strings.Join(bits, " · ") + ". " + detail
	}
	return title, detail
}
