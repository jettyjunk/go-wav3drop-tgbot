package bot

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenAudioFile(t *testing.T) {
	dir := t.TempDir()

	filePath := filepath.Join(dir, "test.mp3")

	if err := os.WriteFile(filePath, []byte("test audio"), 0600); err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	file, err := openAudioFile(filePath)
	if err != nil {
		t.Fatalf("failed to open file: %v", err)
	}

	defer file.Close()
}

func TestOpenAudioFileNotFound(t *testing.T) {
	dir := t.TempDir()

	filePath := filepath.Join(dir, "test.mp3")

	_, err := openAudioFile(filePath)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}

}

func TestOpenAudioFileTooLarge(t *testing.T) {
	dir := t.TempDir()

	filePath := filepath.Join(dir, "test.mp3")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatalf("failed to create file: %v", err)
	}

	if err := file.Truncate(maxFileSize + 1); err != nil {
		t.Fatalf("failed up size file: %v", err)
	}

	defer file.Close()

	_, err = openAudioFile(filePath)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
}
