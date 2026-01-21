package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"flowdl-gui/internal/downloader"
	"flowdl-gui/internal/scraper"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// SelectFolder opens a dialog to select the output directory
func (a *App) SelectFolder() string {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Output Folder",
	})
	if err != nil {
		return ""
	}
	return selection
}

// ProcessVideo orchestrates the download process
func (a *App) ProcessVideo(pageUrl, outputDir string) string {
	a.emitLog("Starting process for: " + pageUrl)

	// 1. Scrape
	a.emitLog("Fetching video details...")
	title, m3u8Link, err := scraper.FetchM3U8UrlAndTitle(pageUrl)
	if err != nil {
		a.emitError(fmt.Sprintf("Error scraping: %v", err))
		return fmt.Sprintf("Error: %v", err)
	}
	a.emitLog(fmt.Sprintf("Found: %s", title))

	// 2. Parse Playlist
	a.emitLog("Parsing playlist...")
	videoUrl, audioUrl, err := scraper.GetPlaylistUrls(m3u8Link)
	if err != nil {
		a.emitError(fmt.Sprintf("Error parsing playlist: %v", err))
		return fmt.Sprintf("Error: %v", err)
	}

	if videoUrl == "" || audioUrl == "" {
		a.emitError("Could not find video/audio streams")
		return "Error: Streams not found"
	}

	// 3. Prepare Output
	if outputDir == "" {
		cwd, _ := os.Getwd()
		outputDir = filepath.Join(cwd, "Videos")
	}
	
	// Create subdirectory for the specific person? 
	// The original script created "Videos/PersonName". 
	// Here we just have the URL and the user selected a "Downloads" folder usually.
	// For now, let's just put it in the selected folder, or maybe a subfolder if we parse the name?
	// The scraper doesn't strictly return Person Name anymore, just Title.
	// Let's dump into outputDir directly or `outputDir/Title.mp4`.
	
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		a.emitError("Failed to create output directory")
		return "Error: Output dir creation failed"
	}
	
	safeTitle := strings.ReplaceAll(title, " ", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "/", "-") // Basic sanitization
	outputVideo := filepath.Join(outputDir, safeTitle+".mp4")

	// 4. Download
	a.emitLog("Starting download...")
	progressFunc := func(msg string) {
		a.emitLog(msg)
	}

	if err := downloader.DownloadAndMerge(videoUrl, audioUrl, outputVideo, progressFunc); err != nil {
		a.emitError(fmt.Sprintf("Download failed: %v", err))
		return fmt.Sprintf("Error: %v", err)
	}

	a.emitLog("Success! Video saved to: " + outputVideo)
	return "Success"
}

func (a *App) emitLog(msg string) {
	runtime.EventsEmit(a.ctx, "log", msg)
}

func (a *App) emitError(msg string) {
	runtime.EventsEmit(a.ctx, "error", msg)
}
