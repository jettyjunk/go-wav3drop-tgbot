package service

import (
	"os"
	"os/exec"
	"path/filepath"
)

func DownloadAudio(videoURL, outputPath string) (string, error) {
	cmd := exec.Command(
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
		return "", err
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

func PrepareAudio(videoURL string) (string, string, error) {
	tempDir, err := os.MkdirTemp("", "wav3drop-*")
	if err != nil {
		return "", "", err
	}

	outputPath := filepath.Join(tempDir, "source.%(ext)s")

	filePath, err := DownloadAudio(videoURL, outputPath)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", "", err
	}

	return filePath, tempDir, nil
}
