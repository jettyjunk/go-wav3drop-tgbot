package bot

import (
	"context"

	telegram "github.com/go-telegram/bot"
)

func SendWaitMessage(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	text string,
) (int, error) {
	message, err := b.SendMessage(ctx, &telegram.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	})

	if err != nil {
		return 0, err
	}

	return message.ID, nil
}

func DeleteWaitMessage(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	messageID int,
) error {
	_, err := b.DeleteMessage(ctx, &telegram.DeleteMessageParams{
		ChatID:    chatID,
		MessageID: messageID,
	})

	return err
}
