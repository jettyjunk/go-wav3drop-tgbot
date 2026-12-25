package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

type VideoInfo struct {
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
}

func GetVideoInfo(ctx context.Context, videoURL string) (VideoInfo, error) {
	infoVideoCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		infoVideoCtx,
		"yt-dlp",
		"--remote-components", "ejs:github",
		"--no-playlist",
		"--skip-download",
		"--dump-json",
		videoURL,
	)

	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		if ctxErr := infoVideoCtx.Err(); ctxErr != nil {
			return VideoInfo{}, ctxErr
		}

		return VideoInfo{}, fmt.Errorf("failed to get video info: %w", err)
	}

	var info VideoInfo

	if err := json.Unmarshal(output, &info); err != nil {
		return VideoInfo{}, fmt.Errorf("failed to parse video info: %w", err)
	}

	return info, nil

}

func ValidateYouTubeURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}

	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return ErrInvalidURL
	}

	if parsed.Hostname() != "youtube.com" && parsed.Hostname() != "www.youtube.com" && parsed.Hostname() != "youtu.be" {
		return ErrInvalidHost
	}

	switch parsed.Hostname() {
	case "youtube.com", "www.youtube.com":
		if parsed.Path != "/watch" {
			return ErrInvalidURL
		}

		videoID := parsed.Query().Get("v")
		if !ValidateVideoID(videoID) {
			return ErrInvalidVideoID
		}

	case "youtu.be":
		videoID := strings.TrimPrefix(parsed.Path, "/")
		if !ValidateVideoID(videoID) {
			return ErrInvalidVideoID
		}
	}

	return nil
}

func ValidateVideoID(videoID string) bool {
	if len(videoID) != 11 {
		return false
	}

	for _, ch := range videoID {
		isLower := ch >= 'a' && ch <= 'z'
		isUpper := ch >= 'A' && ch <= 'Z'
		isDigit := ch >= '0' && ch <= '9'
		isSpecial := ch == '_' || ch == '-'

		if isLower || isUpper || isDigit || isSpecial {
			continue
		}

		return false
	}

	return true
}
