package service

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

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

func GetVideoDuration(ctx context.Context, videoURL string) (float64, error) {
	durationCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		durationCtx,
		"yt-dlp",
		"--remote-components", "ejs:github",
		"--no-playlist",
		"--skip-download",
		"--print", "duration",
		videoURL,
	)

	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		if ctxErr := durationCtx.Err(); ctxErr != nil {
			return 0, ctxErr
		}

		return 0, fmt.Errorf("failed to get video duration: %w", err)
	}

	return strconv.ParseFloat(
		strings.TrimSpace(string(output)), 64,
	)
}

func GetVideoTitle(ctx context.Context, videoURL string) (string, error) {
	titleCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		titleCtx,
		"yt-dlp",
		"--remote-components", "ejs:github",
		"--no-playlist",
		"--get-title",
		videoURL,
	)

	output, err := cmd.Output()
	if err != nil {
		if ctxErr := titleCtx.Err(); ctxErr != nil {
			return "", ctxErr
		}

		return "", fmt.Errorf("failed to get title video: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
