package bot

import (
	"context"
	"log"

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

func SendTextMessage(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	text string,
) {
	_, err := b.SendMessage(ctx, &telegram.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	})

	if err != nil {
		log.Printf("failed to send messages: %v", err)
	}
}

func CreateWaitMessage(
	ctx context.Context,
	b *telegram.Bot,
	chatID int64,
	text string,
) func() {
	messageID, err := SendWaitMessage(ctx, b, chatID, text)
	if err != nil {
		log.Printf("failed to send wait message: %v", err)
	}

	return func() {
		if messageID == 0 {
			return
		}

		if err := DeleteWaitMessage(ctx, b, chatID, messageID); err != nil {
			log.Printf("failed to delete wait message: %v", err)
			return
		}

		messageID = 0
	}
}
