package downloader

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"flowdl-gui/internal/ffmpeg"
)

func DownloadAndMerge(videoUrl, audioUrl, outputPath string, progress func(string)) error {
	// 1. Get FFMPEG path
	ffmpegPath, err := ffmpeg.EnsureFFMPEG()
	if err != nil {
		return fmt.Errorf("failed to get ffmpeg: %w", err)
	}

	// 2. Setup temp paths
	cwd, _ := os.Getwd()
	// In Wails app, cwd might be different. Let's use a temp dir relative to the binary or a system temp.
	// For consistency with CLI, we keep local dir, but strictly `os.TempDir()` is better for GUI apps.
	// But let's stick to local "downloaded_segments" for now as per logic.
	tempDir := filepath.Join(cwd, "downloaded_segments")
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return err
	}
	
	videoFile := filepath.Join(tempDir, "video.ts")
	audioFile := filepath.Join(tempDir, "audio.ts")
	
	defer func() {
		os.Remove(videoFile)
		os.Remove(audioFile)
	}()

	// Video
	if progress != nil {
		progress("Downloading video...")
	}
	if err := runSilent(ffmpegPath, "-i", videoUrl, "-c", "copy", "-y", videoFile); err != nil {
		return fmt.Errorf("error downloading video: %w", err)
	}

	// Audio
	if progress != nil {
		progress("Downloading audio...")
	}
	if err := runSilent(ffmpegPath, "-i", audioUrl, "-c", "copy", "-y", audioFile); err != nil {
		return fmt.Errorf("error downloading audio: %w", err)
	}

	// Merge
	if progress != nil {
		progress("Merging...")
	}
	if err := runSilent(ffmpegPath, 
		"-i", videoFile, 
		"-i", audioFile, 
		"-c:v", "copy", 
		"-c:a", "aac", 
		"-y", outputPath,
	); err != nil {
		return fmt.Errorf("error merging: %w", err)
	}
	
	if progress != nil {
		progress("Done")
	}
	
	return nil
}

func runSilent(command string, args ...string) error {
	cmd := exec.Command(command, args...)
	// For GUI, we might want to capture output to logs, but for now silent is fine.
	cmd.Stdout = nil
	cmd.Stderr = nil 
	return cmd.Run()
}
