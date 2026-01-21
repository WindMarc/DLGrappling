package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"flowdl/downloader"
	"flowdl/scraper"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: flowdl <file_list>")
		os.Exit(1)
	}

	fileListPath := os.Args[1]
	if err := processFileList(fileListPath); err != nil {
		log.Fatalf("Error processing file list: %v", err)
	}
}

func processFileList(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	var currentPerson string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			currentPerson = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			continue
		}

		if currentPerson != "" {
			fmt.Printf("Processing %s - %s\n", currentPerson, line)

			title, m3u8Link, err := scraper.FetchM3U8UrlAndTitle(line)
			if err != nil {
				log.Printf("Error fetching details for %s: %v", line, err)
				continue
			}
			fmt.Printf("Title: %s - M3U8 Link: %s\n", title, m3u8Link)

			videoUrl, audioUrl, err := scraper.GetPlaylistUrls(m3u8Link)
			if err != nil {
				log.Printf("Error getting playlist URLs: %v", err)
				continue
			}
			fmt.Printf("Video URL: %s - Audio URL: %s\n", videoUrl, audioUrl)

			if videoUrl != "" && audioUrl != "" {
				cwd, _ := os.Getwd()
				videoDir := filepath.Join(cwd, "Videos", currentPerson)
				if err := os.MkdirAll(videoDir, 0755); err != nil {
					log.Printf("Error creating directory %s: %v", videoDir, err)
					continue
				}

				safeTitle := strings.ReplaceAll(title, " ", "_")
				outputVideo := filepath.Join(videoDir, safeTitle+".mp4")
				fmt.Printf("Output Video: %s\n", outputVideo)

				if err := downloader.DownloadAndMerge(videoUrl, audioUrl, outputVideo); err != nil {
					log.Printf("Error downloading/merging: %v", err)
				}
			} else {
				fmt.Printf("Video or Audio stream not found for %s\n", currentPerson)
			}
		}
	}

	return scanner.Err()
}
