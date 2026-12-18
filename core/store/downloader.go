package store

import (
	"strconv"
	"strings"
	"time"

	"github.com/newoxanamerym/GoVex/pkg/flow"
	"mediova/internal/formats"
	"mediova/internal/jobs"
)

// DownloaderState holds the reactive state for URL lookup, clip configuration, and download jobs.
type DownloaderState struct {
	URLInput    string
	OverlayOpen bool
	LookupSeq   int
	Loading     bool
	ErrMsg      string
	Info        *formats.VideoInfo
	Initialized bool

	CurrentKind      string
	SelectedFormatID string

	ClipEnabled     bool
	ClipStartStr    string
	ClipEndStr      string
	ClipGIF         bool
	ClipPreviewOpen bool

	DLJobID    string
	DLState    string // "", "running", "done", "failed", "cancelled"
	DLProgress float64
	DLTitle    string
	DLDetail   string
	DLFileURL  string
}

// DownloaderActions exposes all business-logic mutations for the media downloader flow.
type DownloaderActions struct {
	SetURLInput        func(v string)
	ClearInput         func()
	ApplyClipboardText func(clipText string)
	InitFromQuery      func(urlQ, textQ string)
	SubmitURL          func()
	TrySample          func(sample string)
	CloseOverlay       func()
	SelectKind         func(kind string)
	SelectFormat       func(id string)
	ToggleClip         func()
	TogglePreview      func()
	SetClipStart       func(v string)
	SetClipEnd         func(v string)
	OnSliderStart      func(val string)
	OnSliderEnd        func(val string)
	ToggleGIF          func()
	StartDownload      func()
	CancelDownload     func()
}

// DurationSec returns the media duration in seconds (0 if unavailable).
func (s DownloaderState) DurationSec() int {
	if s.Info == nil || s.Info.Duration <= 0 {
		return 0
	}
	return s.Info.Duration
}

// YouTubeID extracts the YouTube video ID from the loaded media URL, if applicable.
func (s DownloaderState) YouTubeID() string {
	if s.Info == nil {
		return ""
	}
	return ExtractYouTubeID(s.Info.URL)
}

// Kinds returns the available media tabs for the loaded VideoInfo.
func (s DownloaderState) Kinds() KindFlags {
	return DetectKinds(s.Info)
}

// Clip evaluates the current clip bounds and validation status.
func (s DownloaderState) Clip() ClipState {
	return EvaluateClip(s.ClipEnabled, s.CurrentKind, s.ClipStartStr, s.ClipEndStr, s.DurationSec(), s.ClipGIF)
}

// FilteredFormats returns formats matching the active tab.
func (s DownloaderState) FilteredFormats() []formats.Format {
	return FilterFormats(s.Info, s.CurrentKind)
}

// Downloader is the per-session GoVex flow managing lookup, clip editing, and download progress.
var Downloader = flow.DefineWithActions("downloader", DownloaderState{
	CurrentKind:  "video",
	ClipStartStr: "0:00",
	ClipEndStr:   "0:30",
}, func(ctrl flow.Controller[DownloaderState]) DownloaderActions {
	clearIdleDownload := func(s *DownloaderState) {
		if s.DLState != "running" {
			s.DLState = ""
			s.DLTitle = ""
			s.DLDetail = ""
			s.DLFileURL = ""
		}
	}

	resetDownload := func(s *DownloaderState) {
		if s.DLJobID != "" && s.DLState == "running" {
			CancelDownload(s.DLJobID)
		}
		s.DLJobID = ""
		s.DLState = ""
		s.DLProgress = 0
		s.DLTitle = ""
		s.DLDetail = ""
		s.DLFileURL = ""
	}

	runLookup := func(target string) {
		var reqSeq int
		var norm string
		var valid bool

		ctrl.Mutate(func(s *DownloaderState) {
			s.OverlayOpen = true
			n, ok := NormalizeURL(target)
			if !ok {
				s.ErrMsg = "This is not a valid URL. Please paste a video link."
				s.Loading = false
				s.Info = nil
				return
			}
			valid = true
			norm = n
			s.URLInput = n
			s.LookupSeq++
			reqSeq = s.LookupSeq
			s.Loading = true
			s.ErrMsg = ""
			s.Info = nil
			resetDownload(s)
		})

		if !valid {
			return
		}

		go func(u string, seq int) {
			res, err := LookupInfo(u)
			ctrl.Mutate(func(s *DownloaderState) {
				if seq != s.LookupSeq {
					return
				}
				s.Loading = false
				if err != nil {
					s.ErrMsg = err.Error()
					s.Info = nil
					return
				}
				s.Info = res
				s.ErrMsg = ""
				s.ClipEnabled = false
				s.ClipGIF = false
				s.ClipPreviewOpen = false
				s.ClipStartStr = "0:00"
				if res.Duration > 0 && res.Duration < 30 {
					s.ClipEndStr = FormatClock(float64(res.Duration))
				} else {
					s.ClipEndStr = "0:30"
				}
				kf := DetectKinds(res)
				s.CurrentKind = DefaultKind(kf)
				s.SelectedFormatID = PickDefaultFormat(res, s.CurrentKind)
			})
		}(norm, reqSeq)
	}

	return DownloaderActions{
		SetURLInput: func(v string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.URLInput = v
			})
		},
		ClearInput: func() {
			ctrl.Mutate(func(s *DownloaderState) {
				s.URLInput = ""
			})
		},
		ApplyClipboardText: func(clipText string) {
			trimmed := strings.TrimSpace(clipText)
			if trimmed == "" {
				return
			}
			target := trimmed
			if extracted := ExtractURL(trimmed); extracted != "" {
				target = extracted
			}
			ctrl.Mutate(func(s *DownloaderState) {
				s.URLInput = target
			})
			lower := strings.ToLower(target)
			if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
				runLookup(target)
			}
		},
		InitFromQuery: func(urlQ, textQ string) {
			cur := ctrl.Get()
			if cur.Initialized {
				return
			}
			shared := ExtractURL(urlQ)
			if shared == "" {
				shared = ExtractURL(textQ)
			}
			ctrl.Mutate(func(s *DownloaderState) {
				s.Initialized = true
				if shared != "" {
					s.URLInput = shared
				}
			})
			if shared != "" {
				runLookup(shared)
			}
		},
		SubmitURL: func() {
			cur := ctrl.Get()
			if cur.Loading {
				return
			}
			runLookup(cur.URLInput)
		},
		TrySample: func(sample string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.URLInput = sample
			})
			runLookup(sample)
		},
		CloseOverlay: func() {
			ctrl.Mutate(func(s *DownloaderState) {
				s.OverlayOpen = false
				s.Loading = false
				s.LookupSeq++
				resetDownload(s)
			})
		},
		SelectKind: func(kind string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.CurrentKind = kind
				s.SelectedFormatID = PickDefaultFormat(s.Info, kind)
				clearIdleDownload(s)
			})
		},
		SelectFormat: func(id string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.SelectedFormatID = id
				clearIdleDownload(s)
			})
		},
		ToggleClip: func() {
			ctrl.Mutate(func(s *DownloaderState) {
				s.ClipEnabled = !s.ClipEnabled
				clearIdleDownload(s)
			})
		},
		TogglePreview: func() {
			ctrl.Mutate(func(s *DownloaderState) {
				s.ClipPreviewOpen = !s.ClipPreviewOpen
			})
		},
		SetClipStart: func(v string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.ClipStartStr = v
			})
		},
		SetClipEnd: func(v string) {
			ctrl.Mutate(func(s *DownloaderState) {
				s.ClipEndStr = v
			})
		},
		OnSliderStart: func(val string) {
			v, err := strconv.Atoi(val)
			if err != nil {
				return
			}
			ctrl.Mutate(func(s *DownloaderState) {
				clip := s.Clip()
				if clip.EndOK && v >= clip.EndSec {
					v = clip.EndSec - 1
					if v < 0 {
						v = 0
					}
				}
				s.ClipStartStr = FormatClock(float64(v))
			})
		},
		OnSliderEnd: func(val string) {
			v, err := strconv.Atoi(val)
			if err != nil {
				return
			}
			ctrl.Mutate(func(s *DownloaderState) {
				clip := s.Clip()
				if clip.StartOK && v <= clip.StartSec {
					v = clip.StartSec + 1
				}
				s.ClipEndStr = FormatClock(float64(v))
			})
		},
		ToggleGIF: func() {
			ctrl.Mutate(func(s *DownloaderState) {
				s.ClipGIF = !s.ClipGIF
				clearIdleDownload(s)
			})
		},
		StartDownload: func() {
			cur := ctrl.Get()
			if cur.Info == nil || cur.SelectedFormatID == "" || cur.DLState == "running" {
				return
			}
			clip := cur.Clip()
			hasClip := cur.ClipEnabled && (cur.CurrentKind == "video" || cur.CurrentKind == "audio")
			if hasClip && clip.Err != "" {
				return
			}

			startSec := 0
			endSec := 0
			isGIF := false
			if hasClip {
				startSec = clip.StartSec
				endSec = clip.EndSec
				isGIF = cur.CurrentKind == "video" && cur.ClipGIF
			}

			snap, err := StartDownload(cur.Info.URL, cur.SelectedFormatID, cur.Info.Title, startSec, endSec, isGIF)
			if err != nil {
				ctrl.Mutate(func(s *DownloaderState) {
					s.DLState = "failed"
					s.DLProgress = 0
					s.DLTitle = err.Error()
					s.DLDetail = ""
				})
				return
			}

			jobID := snap.ID
			fmtID := cur.SelectedFormatID
			title, detail := DescribeJob(snap, fmtID, hasClip, isGIF)

			ctrl.Mutate(func(s *DownloaderState) {
				s.DLJobID = jobID
				s.DLState = "running"
				s.DLProgress = 0
				s.DLFileURL = ""
				s.DLTitle = title
				s.DLDetail = detail
			})

			go func() {
				ticker := time.NewTicker(350 * time.Millisecond)
				defer ticker.Stop()
				for range ticker.C {
					state := ctrl.Get()
					if state.DLJobID != jobID || state.DLState != "running" {
						return
					}

					snapCur, ok := GetJobSnapshot(jobID)
					if !ok {
						ctrl.Mutate(func(s *DownloaderState) {
							if s.DLJobID == jobID && s.DLState == "running" {
								s.DLState = "failed"
								s.DLTitle = "This download has expired. Please start it again."
								s.DLDetail = ""
							}
						})
						return
					}

					if snapCur.Status == jobs.StatusDone {
						fileURL := "/download/file?id=" + jobID
						ctrl.Mutate(func(s *DownloaderState) {
							if s.DLJobID != jobID {
								return
							}
							s.DLState = "done"
							s.DLProgress = 100
							s.DLTitle = "Download started!"
							s.DLDetail = "Check your downloads folder, or use the link below if it did not start."
							s.DLFileURL = fileURL
						})
						return
					}

					if snapCur.Status == jobs.StatusFailed {
						errText := snapCur.Error
						if errText == "" {
							errText = "Download failed. Please try again."
						}
						ctrl.Mutate(func(s *DownloaderState) {
							if s.DLJobID != jobID {
								return
							}
							s.DLState = "failed"
							s.DLProgress = 0
							s.DLTitle = errText
							s.DLDetail = ""
						})
						return
					}

					t, d := DescribeJob(snapCur, fmtID, hasClip, isGIF)
					ctrl.Mutate(func(s *DownloaderState) {
						if s.DLJobID != jobID || s.DLState != "running" {
							return
						}
						s.DLProgress = snapCur.Progress
						s.DLTitle = t
						s.DLDetail = d
					})
				}
			}()
		},
		CancelDownload: func() {
			var id string
			ctrl.Mutate(func(s *DownloaderState) {
				id = s.DLJobID
				s.DLJobID = ""
				s.DLState = "cancelled"
				s.DLProgress = 0
				s.DLTitle = "Download cancelled."
				s.DLDetail = ""
				s.DLFileURL = ""
			})
			if id != "" {
				CancelDownload(id)
			}
		},
	}
})
