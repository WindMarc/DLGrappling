package scraper

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/grafov/m3u8"
)

func FetchM3U8UrlAndTitle(pageUrl string) (string, string, error) {
	client := &http.Client{}
	req, err := http.NewRequest("GET", pageUrl, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("error loading page: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	// 1. Get Title and Event Name via goquery
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(bodyBytes))
	if err != nil {
		return "", "", err
	}

	// Full title (usually "Match Name Event Name")
	titleSelection := doc.Find("h2.headline") // reduced selector specificity for robustness
	fullTitle := strings.TrimSpace(titleSelection.Text())
	if fullTitle == "" {
		fullTitle = "Title_Not_Found"
	}

	// Event Name (to remove from title)
	eventSelection := doc.Find("h1.header-title")
	eventName := strings.TrimSpace(eventSelection.Text())

	// Dynamic cleaning
	cleanedTitle := fullTitle
	if eventName != "" && strings.HasSuffix(fullTitle, eventName) {
		cleanedTitle = strings.TrimSuffix(fullTitle, eventName)
		cleanedTitle = strings.TrimSpace(cleanedTitle)
	} else if eventName != "" {
		// Fallback: try case-insensitive or partial match if needed, 
		// but usually it's a direct suffix.
		// Let's try replacing it if it occurs anywhere (though usually suffix)
		if strings.Contains(fullTitle, eventName) {
			cleanedTitle = strings.Replace(fullTitle, eventName, "", -1)
			cleanedTitle = strings.TrimSpace(cleanedTitle)
		}
	}
	title := cleanedTitle

	bodyString := string(bodyBytes)
	contentUrlKey := "\"contentUrl\":\""
	startIdx := strings.Index(bodyString, contentUrlKey)
	
	var m3u8Link string
	if startIdx != -1 {
		startIdx += len(contentUrlKey)
		endIdx := strings.Index(bodyString[startIdx:], "\"")
		if endIdx != -1 {
			m3u8Link = bodyString[startIdx : startIdx+endIdx]
		}
	}

	if m3u8Link == "" {
		return title, "", fmt.Errorf("URL de playlist M3U8 introuvable")
	}

	return title, m3u8Link, nil
}

func GetPlaylistUrls(masterM3u8Url string) (string, string, error) {
	resp, err := http.Get(masterM3u8Url)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("failed to fetch m3u8: %d", resp.StatusCode)
	}

	// Read body to allow multi-pass parsing if needed
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	p, listType, err := m3u8.DecodeFrom(bytes.NewReader(bodyBytes), true)
	if err != nil {
		return "", "", err
	}

	baseUrl := masterM3u8Url
	if idx := strings.LastIndex(masterM3u8Url, "/"); idx != -1 {
		baseUrl = masterM3u8Url[:idx+1]
	}

	var videoUrl, audioUrl string

	if listType == m3u8.MASTER {
		masterParams := p.(*m3u8.MasterPlaylist)

		// 1. Find Video (1280x720)
		for _, variant := range masterParams.Variants {
			if variant.Resolution == "1280x720" {
				videoUrl = resolveUrl(baseUrl, variant.URI)
				// Check for audio in variants while we are here
				if len(variant.Alternatives) > 0 {
					for _, alt := range variant.Alternatives {
						if alt.Type == "AUDIO" && alt.Default {
							audioUrl = resolveUrl(baseUrl, alt.URI)
						}
					}
				}
				break 
			}
		}
		
		// 2. Fallback for Audio if not found in variant
		if audioUrl == "" {
			// Iterate all variants again to find any default audio
			for _, variant := range masterParams.Variants {
				for _, alt := range variant.Alternatives {
					if alt.Type == "AUDIO" && alt.Default {
						audioUrl = resolveUrl(baseUrl, alt.URI)
						break
					}
				}
				if audioUrl != "" {
					break
				}
			}
		}

		// 3. Fallback Regex if library didn't expose alternatives as expected
		if audioUrl == "" {
			re := regexp.MustCompile(`#EXT-X-MEDIA:TYPE=AUDIO.*URI="(.*?)".*DEFAULT=YES`)
			matches := re.FindStringSubmatch(string(bodyBytes))
			if len(matches) > 1 {
				audioUrl = resolveUrl(baseUrl, matches[1])
			}
		}

	} else {
		return "", "", fmt.Errorf("expected master playlist, got %d", listType)
	}
	
	return videoUrl, audioUrl, nil 
}

func resolveUrl(base, relative string) string {
	u, err := url.Parse(relative)
	if err != nil || u.IsAbs() {
		return relative
	}
	parsedBase, err := url.Parse(base)
	if err != nil {
		return relative
	}
	return parsedBase.ResolveReference(u).String()
}
