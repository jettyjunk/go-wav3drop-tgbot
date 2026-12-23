package service

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func DownloadAudio(ctx context.Context, videoURL, outputPath string) (string, error) {
	downloadCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	cmd := exec.CommandContext(
		downloadCtx,
		"yt-dlp",
		"--remote-components", "ejs:github",
		"--no-playlist",
		"-f", "bestaudio",
		"-o", outputPath,
		videoURL,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if errCtx := downloadCtx.Err(); errCtx != nil {
			return "", errCtx
		}
		return "", fmt.Errorf("failed to download audio: %w", err)
	}

	files, err := filepath.Glob(
		filepath.Join(filepath.Dir(outputPath), "source.*"),
	)

	if err != nil {
		return "", err
	}

	if len(files) == 0 {
		return "", ErrAudioNotFound
	}

	return files[0], nil
}

func PrepareAudio(ctx context.Context, videoURL string) (string, string, error) {
	tempDir, err := os.MkdirTemp("", "wav3drop-*")
	if err != nil {
		return "", "", err
	}

	outputPath := filepath.Join(tempDir, "source.%(ext)s")

	filePath, err := DownloadAudio(ctx, videoURL, outputPath)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", "", err
	}

	return filePath, tempDir, nil
}
