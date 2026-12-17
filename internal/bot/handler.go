package bot

import (
	"context"
	"go-wav3drop-tgbot/internal/converter"
	"go-wav3drop-tgbot/internal/service"
	"log"
	"os"
	"path/filepath"

	telegram "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	maxFileSize      int64 = 50_000_000
	maxVideoDuration       = 20 * 60
	maxWAVDuration         = 4 * 60
)

func StartHandler(ctx context.Context, b *telegram.Bot, update *models.Update) {
	if update == nil || update.Message == nil {
		return
	}

	_, err := b.SendMessage(ctx, &telegram.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text: "Привет! Я Wav3DropBot!\n\n" +
			"Отправь мне ссылку на YouTube, и я пришлю тебе аудио.\n\n" +
			"До 4 минут — MP3 + WAV\n" +
			"Более 4 и до 20 минут — MP3\n" +
			"Более 20 минут — не поддерживается",
	})
	if err != nil {
		log.Printf("failed to send message: %v", err)
	}
}

func YouTubeHandler(ctx context.Context, b *telegram.Bot, update *models.Update) {
	if update == nil || update.Message == nil {
		return
	}

	chatID := update.Message.Chat.ID
	videoURL := update.Message.Text

	if err := service.ValidateYouTubeURL(videoURL); err != nil {
		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Некорректная ссылка на YouTube",
		})
		return
	}

	duration, err := service.GetVideoDuration(videoURL)
	if err != nil {
		log.Printf("failed to get duration: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось определить длительность видео",
		})
		return
	}

	if duration > maxVideoDuration {
		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Видео не должно превышать 20 минут",
		})
		return
	}

	title, err := service.GetVideoTitle(videoURL)
	if err != nil {
		log.Printf("failed to get title: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось получить название видео",
		})
		return
	}

	log.Printf("Video: %s, duration: %.2f seconds", title, duration)

	mp3WaitID, err := SendWaitMessage(
		ctx, b, chatID, "Готовлю MP3...",
	)
	if err != nil {
		log.Printf("failed to send wait message: %v", err)
	}

	deleteMP3Wait := func() {
		if mp3WaitID == 0 {
			return
		}

		if err := DeleteWaitMessage(ctx, b, chatID, mp3WaitID); err != nil {
			log.Printf("failed to delete wait message: %v", err)
			return
		}

		mp3WaitID = 0
	}

	defer deleteMP3Wait()

	inputPath, tempDir, err := service.PrepareAudio(videoURL)
	if err != nil {
		log.Printf("failed to download audio: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось скачать аудио",
		})
		return
	}

	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			log.Printf("failed to remove temp directory: %v", err)
			return
		}

		log.Printf("Temporary directory removed: %s", tempDir)
	}()

	mp3Path := filepath.Join(tempDir, "audio.mp3")

	if err := converter.ConvertToMP3(inputPath, mp3Path); err != nil {
		log.Printf("failed to convert MP3: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось создать MP3",
		})
		return
	}

	mp3Info, err := os.Stat(mp3Path)
	if err != nil {
		log.Printf("failed to get MP3 info: %v", err)
		return
	}

	if mp3Info.Size() > maxFileSize {
		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "MP3-файл превышает 50 МБ",
		})
		return
	}

	mp3File, err := os.Open(mp3Path)
	if err != nil {
		log.Printf("failed to open MP3: %v", err)
		return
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
		log.Printf("failed to send MP3: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось отправить MP3",
		})
		return
	}

	deleteMP3Wait()

	if duration > maxWAVDuration {
		return
	}

	wavWaitID, err := SendWaitMessage(
		ctx, b, chatID, "Готовлю WAV...",
	)
	if err != nil {
		log.Printf("failed to send wait message: %v", err)
	}

	deleteWAVWait := func() {
		if wavWaitID == 0 {
			return
		}

		if err := DeleteWaitMessage(ctx, b, chatID, wavWaitID); err != nil {
			log.Printf("failed to delete wait message: %v", err)
			return
		}

		wavWaitID = 0
	}

	defer deleteWAVWait()

	wavPath := filepath.Join(tempDir, "audio.wav")

	if err := converter.ConvertToWAV(inputPath, wavPath); err != nil {
		log.Printf("failed to convert WAV: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось создать WAV",
		})
		return
	}

	wavInfo, err := os.Stat(wavPath)
	if err != nil {
		log.Printf("failed to get WAV info: %v", err)
		return
	}

	if wavInfo.Size() > maxFileSize {
		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "WAV-файл превышает 50 МБ",
		})
		return
	}

	wavFile, err := os.Open(wavPath)
	if err != nil {
		log.Printf("failed to open WAV: %v", err)
		return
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
		log.Printf("failed to send WAV: %v", err)

		b.SendMessage(ctx, &telegram.SendMessageParams{
			ChatID: chatID,
			Text:   "Не удалось отправить WAV",
		})
		return
	}

	deleteWAVWait()
}
