package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	rootpkg "mediova/.gox/gen/__app__"
	"mediova/core/store"
	"mediova/internal/cache"
	"mediova/internal/discord"
	"mediova/internal/formats"
	"mediova/internal/handlers"
	"mediova/internal/jobs"
	"mediova/internal/telegram"
	"mediova/internal/ytdlp"
	"mediova/utils"

	"github.com/joho/godotenv"
	"github.com/newoxanamerym/GoVex/pkg/server"
)

//go:embed all:public
var embeddedPublic embed.FS

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	log.Printf("Mediova (GoVex) starting on %d CPU cores", runtime.NumCPU())

	if os.Getenv("RAILWAY_ENVIRONMENT") == "" && os.Getenv("DOCKER_ENV") == "" {
		_ = godotenv.Load()
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	redisCache, err := cache.New(redisURL)
	if err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}
	defer redisCache.Close()

	maxDownloads, maxInfo := concurrencyLimits()
	downloadTTL := time.Duration(envInt("DOWNLOAD_TTL_MIN", 10)) * time.Minute

	discordWebhook := strings.TrimSpace(os.Getenv("DISCORD_WEBHOOK_URL"))

	jobManager, err := jobs.NewManager(jobs.Config{
		Dir:           envStr("DOWNLOAD_DIR", filepath.Join(os.TempDir(), "saveit")),
		MaxConcurrent: maxDownloads,
		JobTimeout:    time.Duration(envInt("DOWNLOAD_TIMEOUT_MIN", 45)) * time.Minute,
		TTL:           downloadTTL,
		AbandonAfter:  2 * time.Minute,
		MaxDiskBytes:  int64(envInt("DOWNLOAD_MAX_DISK_MB", 512)) << 20,
		OnComplete: func(mediaURL, format string, size int64) {
			go func() {
				platform := utils.PlatformName(mediaURL)
				kind := downloadKind(format)
				redisCache.RecordDownload(platform, kind, size)
				if discordWebhook != "" {
					stats, _ := redisCache.GetStats()
					discord.NotifyDownload(discordWebhook, platform, kind, size, stats)
				}
			}()
		},
	})
	if err != nil {
		log.Fatalf("download dir setup failed: %v", err)
	}

	ytdlp.StartAutoUpdater(12 * time.Hour)
	ytdlp.InitCookies()
	ytdlp.StartPOTServer()

	h := handlers.New(redisCache, jobManager, maxInfo)
	store.Init(redisCache, jobManager, h)

	if token := os.Getenv("TELEGRAM_BOT_TOKEN"); token != "" {
		bot := telegram.New(telegram.Config{
			Token:         token,
			PublicBaseURL: os.Getenv("PUBLIC_BASE_URL"),
			Lookup:        h.Lookup,
			Downloads:     telegram.Jobs(jobManager),
			TTL:           downloadTTL,
		})
		go bot.Run(context.Background())
	}

	cfg := rootpkg.AppConfig()
	title := cfg.Title
	if title == "" {
		title = "Mediova | Download Any Video or Audio"
	}
	app := server.NewWithRouter(title, rootpkg.BuildRouter())
	if cfg.Lang != "" {
		app.Lang = cfg.Lang
	}
	app.TitleTemplate = cfg.TitleTemplate
	app.Transitions = cfg.Transitions
	app.HeadHTML = cfg.HeadHTML
	subPublic, subErr := fs.Sub(embeddedPublic, "public")
	if subErr == nil {
		app.StaticFS = subPublic
	}
	app.StaticDir = "public"
	app.Use(trackVisitorsMiddleware(redisCache))

	app.Handle(
		"/static/",
		withCacheControl(
			"public, max-age=604800",
			http.StripPrefix("/static/", http.FileServer(http.Dir("static"))),
		),
	)
	if subErr == nil {
		app.Handle(
			"/public/",
			withCacheControl(
				"public, max-age=604800",
				http.StripPrefix("/public/", http.FileServer(http.FS(subPublic))),
			),
		)
		app.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, subPublic, "sitemap.xml")
		})
		app.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, subPublic, "robots.txt")
		})
		app.HandleFunc("/manifest.webmanifest", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
			http.ServeFileFS(w, r, subPublic, "manifest.webmanifest")
		})
		app.HandleFunc("/sw.js", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFileFS(w, r, subPublic, "sw.js")
		})
	}
	app.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	app.HandleFunc("/api/stats", h.Stats)
	app.HandleFunc("/download/file", h.DownloadFile)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if discordWebhook != "" {
		go startDailyDiscordReport(ctx, redisCache, discordWebhook)
		log.Printf("[discord] webhook notifications enabled")
	}

	log.Printf("Mediova (GoVex) listening on :%s", port)
	if err := app.ListenAndServeContext(ctx, ":"+port, 10*time.Second); err != nil {
		log.Fatal(err)
	}
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil && v > 0 {
		return v
	}
	return def
}

func downloadKind(format string) string {
	if _, _, ok := formats.ParseSubtitleFormat(format); ok {
		return "captions"
	}
	if strings.HasPrefix(format, "photo-") {
		return "photos"
	}
	f := strings.ToLower(format)
	if !strings.Contains(f, "+") && (strings.Contains(f, "audio") ||
		f == "139" || f == "140" || f == "141" || f == "249" || f == "250" || f == "251") {
		return "audio"
	}
	return "video"
}

func concurrencyLimits() (maxDownloads, maxInfo int) {
	maxDownloads = envInt("MAX_CONCURRENT_DOWNLOADS", 0)
	maxInfo = envInt("MAX_CONCURRENT_INFO", 0)
	if maxDownloads > 0 && maxInfo > 0 {
		return maxDownloads, maxInfo
	}
	memMB := containerMemoryMB()
	if maxDownloads == 0 {
		switch {
		case memMB > 0 && memMB < 768:
			maxDownloads = 2
		case memMB >= 768 && memMB < 2048:
			maxDownloads = 4
		default:
			maxDownloads = 6
		}
	}
	if maxInfo == 0 {
		switch {
		case memMB > 0 && memMB < 768:
			maxInfo = 3
		case memMB >= 768 && memMB < 2048:
			maxInfo = 6
		default:
			maxInfo = 10
		}
	}
	log.Printf(
		"concurrency limits: maxDownloads=%d maxInfo=%d (detected mem=%dMB)",
		maxDownloads,
		maxInfo,
		memMB,
	)
	return maxDownloads, maxInfo
}

func containerMemoryMB() int {
	for _, p := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		if err != nil || v <= 0 || v > 1<<50 {
			continue
		}
		return int(v >> 20)
	}
	return 0
}

func withCacheControl(value string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", value)
		next.ServeHTTP(w, r)
	})
}

func trackVisitorsMiddleware(c *cache.Cache) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := r.URL.Path
			if r.Method == http.MethodGet &&
				!strings.HasPrefix(p, "/public/") &&
				!strings.HasPrefix(p, "/static/") &&
				!strings.HasPrefix(p, "/api/") &&
				!strings.HasPrefix(p, "/ws") &&
				p != "/health" &&
				p != "/sw.js" &&
				p != "/manifest.webmanifest" &&
				p != "/robots.txt" &&
				p != "/sitemap.xml" &&
				p != "/favicon.ico" {
				ip := clientIP(r)
				sum := sha256.Sum256([]byte(ip + "|" + r.UserAgent()))
				hash := hex.EncodeToString(sum[:12])
				go c.RecordVisit(hash)
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("Fly-Client-IP")); ip != "" {
		return ip
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			return strings.TrimSpace(first)
		}
		return xff
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func startDailyDiscordReport(ctx context.Context, c *cache.Cache, webhookURL string) {
	for {
		now := time.Now().UTC()
		nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 5, 0, time.UTC)
		timer := time.NewTimer(time.Until(nextMidnight))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
			day := time.Now().UTC().Add(-24 * time.Hour).Format("2006-01-02")
			if stats, err := c.GetStats(); err == nil {
				discord.NotifyDailySummary(webhookURL, day, stats)
			}
		}
	}
}
