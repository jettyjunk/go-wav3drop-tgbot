package bot

import (
	"context"
	"fmt"
	"go-wav3drop-tgbot/internal/converter"
	"os"
	"path/filepath"

	telegram "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	maxFileSize int64 = 50_000_000
)

func processMP3(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	inputPath string,
	tempDir string,
	title string,
) error {
	mp3Path := filepath.Join(tempDir, "audio.mp3")

	if err := converter.ConvertToMP3(inputPath, mp3Path); err != nil {
		SendTextMessage(ctx, b, chatID, "Не удалось создать MP3")
		return fmt.Errorf("failed to convert MP3: %w", err)
	}

	mp3Info, err := os.Stat(mp3Path)
	if err != nil {
		return fmt.Errorf("failed to open MP3: %w", err)
	}

	if mp3Info.Size() > maxFileSize {
		SendTextMessage(ctx, b, chatID, "MP3-файл превышает 50 МБ")
		return fmt.Errorf("MP3 file exceeds size limit")
	}

	mp3File, err := os.Open(mp3Path)
	if err != nil {
		return fmt.Errorf("failed to open MP3: %w", err)
	}

	defer mp3File.Close()

	_, err = b.SendAudio(ctx, &telegram.SendAudioParams{
		ChatID: chatID,
		Audio: &models.InputFileUpload{
			Filename: title + ".mp3",
			Data:     mp3File,
		},
		Title: title,
	})

	if err != nil {
		SendTextMessage(ctx, b, chatID, "Не удалось отправить MP3")
		return fmt.Errorf("failed to send MP3: %w", err)
	}
	return nil
}

func processWAV(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	inputPath string,
	tempDir string,
	title string,
) error {
	wavPath := filepath.Join(tempDir, "audio.wav")

	if err := converter.ConvertToWAV(inputPath, wavPath); err != nil {
		SendTextMessage(ctx, b, chatID, "Не удалось создать WAV")
		return fmt.Errorf("failed to convert WAV: %w", err)

	}

	wavInfo, err := os.Stat(wavPath)
	if err != nil {
		return fmt.Errorf("failed to get WAV info: %w", err)
	}

	if wavInfo.Size() > maxFileSize {
		SendTextMessage(ctx, b, chatID, "WAV-файл превышает 50 МБ")
		return fmt.Errorf("WAV file exceeds size limit")

	}

	wavFile, err := os.Open(wavPath)
	if err != nil {
		return fmt.Errorf("failed to open WAV: %w", err)

	}

	defer wavFile.Close()

	_, err = b.SendDocument(ctx, &telegram.SendDocumentParams{
		ChatID: chatID,
		Document: &models.InputFileUpload{
			Filename: title + ".wav",
			Data:     wavFile,
		},
	})

	if err != nil {
		SendTextMessage(ctx, b, chatID, "Не удалось отправить WAV")
		return fmt.Errorf("failed to send WAV: %w", err)

	}

	return nil
}
