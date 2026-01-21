package downloader

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"flowdl/ffmpeg"
	"github.com/briandowns/spinner"
)

func DownloadAndMerge(videoUrl, audioUrl, outputPath string) error {
	// 1. Get FFMPEG path
	ffmpegPath, err := ffmpeg.EnsureFFMPEG()
	if err != nil {
		return fmt.Errorf("failed to get ffmpeg: %w", err)
	}

	// 2. Setup temp paths
	cwd, _ := os.Getwd()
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

	s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
	
	// Video
	s.Suffix = " Downloading video..."
	s.Start()
	if err := runSilent(ffmpegPath, "-i", videoUrl, "-c", "copy", "-y", videoFile); err != nil {
		s.Stop()
		return fmt.Errorf("error downloading video: %w", err)
	}
	s.Stop()
	fmt.Println("✓ Video Downloaded")

	// Audio
	s.Suffix = " Downloading audio..."
	s.Restart()
	if err := runSilent(ffmpegPath, "-i", audioUrl, "-c", "copy", "-y", audioFile); err != nil {
		s.Stop()
		return fmt.Errorf("error downloading audio: %w", err)
	}
	s.Stop()
	fmt.Println("✓ Audio Downloaded")

	// Merge
	s.Suffix = " Merging..."
	s.Restart()
	if err := runSilent(ffmpegPath, 
		"-i", videoFile, 
		"-i", audioFile, 
		"-c:v", "copy", 
		"-c:a", "aac", 
		"-y", outputPath,
	); err != nil {
		s.Stop()
		return fmt.Errorf("error merging: %w", err)
	}
	s.Stop()
	fmt.Println("✓ Merged Successfully!")
	
	return nil
}

func runSilent(command string, args ...string) error {
	cmd := exec.Command(command, args...)
	// Silence output, but keep stderr for debugging in case of error if needed?
	// User requested "silent".
	// We can capture it to a buffer and only show if error.
	
	cmd.Stdout = nil
	cmd.Stderr = nil 
	
	// Better: capture Output to return error with details if it fails?
	// But let's keep it simple as requested.
	return cmd.Run()
}
