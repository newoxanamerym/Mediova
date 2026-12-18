package store

import (
	"fmt"
	"strings"

	"saveit-govex/internal/formats"
	"saveit-govex/internal/jobs"
)

// KindFlags summarizes which media tabs are available for a VideoInfo.
type KindFlags struct {
	HasVideo    bool
	HasAudio    bool
	HasCaptions bool
	HasPhotos   bool
	ActiveCount int
}

// DetectKinds inspects VideoInfo formats and subtitles to determine available tabs.
func DetectKinds(info *formats.VideoInfo) KindFlags {
	if info == nil {
		return KindFlags{}
	}
	var kf KindFlags
	for _, f := range info.Formats {
		if f.HasVideo {
			kf.HasVideo = true
		}
		if f.HasAudio && !f.HasVideo && !f.HasPhoto {
			kf.HasAudio = true
		}
		if f.HasPhoto {
			kf.HasPhotos = true
		}
	}
	kf.HasCaptions = len(info.Subtitles) > 0
	for _, ok := range []bool{kf.HasVideo, kf.HasAudio, kf.HasCaptions, kf.HasPhotos} {
		if ok {
			kf.ActiveCount++
		}
	}
	return kf
}

// DefaultKind picks the initial tab to show for a lookup result.
func DefaultKind(kf KindFlags) string {
	switch {
	case kf.HasPhotos && !kf.HasVideo:
		return "photos"
	case kf.HasVideo:
		return "video"
	case kf.HasAudio:
		return "audio"
	case kf.HasCaptions:
		return "captions"
	default:
		return "photos"
	}
}

// FilterFormats returns formats matching the selected tab ("video", "audio", "photos").
func FilterFormats(info *formats.VideoInfo, kind string) []formats.Format {
	if info == nil || kind == "captions" {
		return nil
	}
	var out []formats.Format
	for _, f := range info.Formats {
		switch kind {
		case "photos":
			if f.HasPhoto {
				out = append(out, f)
			}
		case "audio":
			if f.HasAudio && !f.HasVideo && !f.HasPhoto {
				out = append(out, f)
			}
		default:
			if f.HasVideo {
				out = append(out, f)
			}
		}
	}
	return out
}

// PickDefaultFormat selects the first available format ID for the given tab.
func PickDefaultFormat(info *formats.VideoInfo, kind string) string {
	if info == nil {
		return ""
	}
	if kind == "captions" {
		if len(info.Subtitles) > 0 {
			return info.Subtitles[0].FormatID
		}
		return ""
	}
	filtered := FilterFormats(info, kind)
	if len(filtered) > 0 {
		return filtered[0].FormatID
	}
	return ""
}

// ClipState holds parsed clip bounds, validation status, and ratio for size estimation.
type ClipState struct {
	StartSec int
	EndSec   int
	StartOK  bool
	EndOK    bool
	Err      string
	Hint     string
	Ratio    float64
}

// EvaluateClip parses and validates clip inputs against duration and GIF rules.
func EvaluateClip(
	enabled bool,
	kind, startStr, endStr string,
	durationSec int,
	gif bool,
) ClipState {
	startOK := strings.TrimSpace(startStr) == "" || ParseTimeOK(startStr)
	startSec := ParseTimeOrZero(startStr)
	endOK := ParseTimeOK(endStr)
	endSec := ParseTimeOrZero(endStr)

	cs := ClipState{
		StartSec: startSec,
		EndSec:   endSec,
		StartOK:  startOK,
		EndOK:    endOK,
		Ratio:    1.0,
	}

	if enabled && (kind == "video" || kind == "audio") {
		switch {
		case !startOK || !endOK:
			cs.Err = "Use times like 0:30 or 1:02:05."
		case endSec <= startSec:
			cs.Err = "The end time must be after the start time."
		case durationSec > 0 && startSec >= durationSec:
			cs.Err = "The video is only " + FormatClock(float64(durationSec)) + " long."
		case durationSec > 0 && endSec > durationSec:
			cs.Err = "The video ends at " + FormatClock(float64(durationSec)) + "."
		case kind == "video" && gif && (endSec-startSec) > jobs.MaxGIFSeconds:
			cs.Err = fmt.Sprintf("GIF clips can be at most %d seconds long.", jobs.MaxGIFSeconds)
		}
	}

	switch {
	case cs.Err != "":
		cs.Hint = cs.Err
	case durationSec > 0:
		cs.Hint = "Use mm:ss or h:mm:ss (video is " + FormatClock(float64(durationSec)) + ")."
	default:
		cs.Hint = "Use seconds or mm:ss (e.g. 0:30)."
	}

	if enabled && cs.Err == "" && durationSec > 0 {
		r := float64(endSec-startSec) / float64(durationSec)
		if r < 0 {
			r = 0
		} else if r > 1 {
			r = 1
		}
		cs.Ratio = r
	}
	return cs
}

// ClipTrackStyle computes the inline CSS left/width for the active clip slider range.
func ClipTrackStyle(startSec, endSec, durationSec int) string {
	if durationSec <= 0 {
		return "left:0%;width:100%"
	}
	left := float64(startSec) / float64(durationSec) * 100.0
	width := float64(endSec-startSec) / float64(durationSec) * 100.0
	if left < 0 {
		left = 0
	}
	if width < 0 {
		width = 0
	}
	return fmt.Sprintf("left:%.2f%%;width:%.2f%%", left, width)
}

// FormatSizeBadge returns the formatted size badge text, adjusted for clip ratio.
func FormatSizeBadge(f formats.Format, kind string, clipRatio float64) string {
	if f.Filesize <= 0 {
		return ""
	}
	prefix := ""
	if f.FilesizeApprox {
		prefix = "~"
	}
	if (kind == "video" || kind == "audio") && clipRatio < 1.0 {
		est := int64(float64(f.Filesize) * clipRatio)
		if est < 1024 {
			est = 1024
		}
		return "~" + FormatBytes(est)
	}
	return prefix + FormatBytes(f.Filesize)
}

// FormatExtBadge returns the uppercase extension label for a format.
func FormatExtBadge(f formats.Format) string {
	if f.Ext != "" {
		return strings.ToUpper(f.Ext)
	}
	if f.HasPhoto {
		return "JPG"
	}
	return "MP4"
}

// AuthorLine formats the author and duration subtitle for the video card.
func AuthorLine(author string, durationSec int) string {
	b := ""
	if author != "" {
		b = "by " + author
	}
	if durationSec > 0 {
		if b != "" {
			b += " · "
		}
		b += FormatClock(float64(durationSec))
	}
	return b
}
