package bot

import (
	"context"
	"errors"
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

	if err := converter.ConvertToMP3(ctx, inputPath, mp3Path); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			SendTextMessage(ctx, b, chatID,
				"Превышено время конвертации MP3. Попробуйте позже")
			return err
		}

		SendTextMessage(ctx, b, chatID, "Не удалось создать MP3")
		return err
	}

	mp3File, err := openAudioFile(mp3Path)
	if err != nil {
		if errors.Is(err, ErrFileTooLarge) {
			SendTextMessage(ctx, b, chatID, "MP3-файл превышает 50 МБ")
			return err
		}

		SendTextMessage(ctx, b, chatID, "Не удалось открыть MP3")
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

	if err := converter.ConvertToWAV(ctx, inputPath, wavPath); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			SendTextMessage(ctx, b, chatID,
				"Превышено время конвертации WAV. Попробуйте позже")
			return err
		}

		SendTextMessage(ctx, b, chatID, "Не удалось создать WAV")
		return err
	}

	wavFile, err := openAudioFile(wavPath)
	if err != nil {
		if errors.Is(err, ErrFileTooLarge) {
			SendTextMessage(ctx, b, chatID, "WAV-файл превышает 50 МБ")
			return err
		}

		SendTextMessage(ctx, b, chatID, "Не удалось открыть WAV")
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

func openAudioFile(audioPath string) (*os.File, error) {
	audioInfo, err := os.Stat(audioPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get audio file info: %w", err)
	}

	if audioInfo.Size() > maxFileSize {
		return nil, ErrFileTooLarge
	}

	audioFile, err := os.Open(audioPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	return audioFile, nil
}
