package bot

import (
	"context"

	telegram "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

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
