package bot

import (
	"context"
	"errors"
	"go-wav3drop-tgbot/internal/service"
	"log"
	"os"

	telegram "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	maxVideoDuration = 20 * 60
	maxWAVDuration   = 4 * 60
)

var semaphore = make(chan struct{}, 3)

func StartHandler(ctx context.Context, b *telegram.Bot, update *models.Update) {
	if update == nil || update.Message == nil {
		return
	}

	SendTextMessage(ctx, b, update.Message.Chat.ID,
		"Привет! Я Wav3DropBot!\n\n"+
			"Отправь мне ссылку на YouTube, и я пришлю тебе аудио.\n\n"+
			"До 4 минут — MP3 + WAV\n"+
			"Более 4 и до 20 минут — MP3\n"+
			"Более 20 минут — не поддерживается",
	)
}

func YouTubeHandler(ctx context.Context, b *telegram.Bot, update *models.Update) {
	if update == nil || update.Message == nil {
		return
	}

	chatID := update.Message.Chat.ID
	videoURL := update.Message.Text

	if err := service.ValidateYouTubeURL(videoURL); err != nil {
		SendTextMessage(ctx, b, chatID, "Некорректная ссылка на YouTube")
		return
	}

	select {
	case semaphore <- struct{}{}:
	default:
		SendTextMessage(ctx, b, chatID, "Сейчас бот занят. Попробуйте немного позже.")
		return
	}

	defer func() {
		<-semaphore
	}()

	deleteCheckWait := CreateWaitMessage(ctx, b, chatID,
		"Ссылка принята! Проверяю видео, пожалуйста, подождите...")
	defer deleteCheckWait()

	info, err := service.GetVideoInfo(ctx, videoURL)
	if err != nil {
		log.Printf("failed to get video info: %v", err)

		if errors.Is(err, context.DeadlineExceeded) {
			SendTextMessage(ctx, b, chatID,
				"Время ожидания информации о видео истекло. Попробуйте позже")
			return
		}

		SendTextMessage(ctx, b, chatID,
			"Не удалось получить информацию о видео")
		return
	}

	if info.Duration <= 0 {
		SendTextMessage(ctx, b, chatID,
			"Не удалось определить длительность видео")
		return
	}

	if info.Duration > maxVideoDuration {
		SendTextMessage(ctx, b, chatID, "Видео не должно превышать 20 минут")
		return
	}

	log.Printf("Video: %s, duration: %.2f seconds", info.Title, info.Duration)

	deleteCheckWait()

	deleteMP3Wait := CreateWaitMessage(ctx, b, chatID, "Готовлю MP3...")
	defer deleteMP3Wait()

	inputPath, tempDir, err := service.PrepareAudio(ctx, videoURL)
	if err != nil {
		log.Printf("failed to download audio: %v", err)

		if errors.Is(err, context.DeadlineExceeded) {
			SendTextMessage(ctx, b, chatID, "Превышено время ожидания скачивания. Попробуйте позже")
			return
		}

		SendTextMessage(ctx, b, chatID, "Не удалось скачать аудио")
		return
	}

	defer func() {
		if err := os.RemoveAll(tempDir); err != nil {
			log.Printf("failed to remove temp directory: %v", err)
			return
		}

		log.Printf("Temporary directory removed: %s", tempDir)
	}()

	if err := processMP3(ctx, b, chatID, inputPath, tempDir, info.Title); err != nil {
		log.Printf("failed processMP3: %v", err)
		return
	}
	deleteMP3Wait()

	if info.Duration > maxWAVDuration {
		return
	}

	deleteWAVWait := CreateWaitMessage(ctx, b, chatID, "Готовлю WAV...")
	defer deleteWAVWait()

	if err := processWAV(ctx, b, chatID, inputPath, tempDir, info.Title); err != nil {
		log.Printf("failed processWAV: %v", err)
		return
	}
}
