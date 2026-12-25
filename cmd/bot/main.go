package main

import (
	"context"
	"errors"
	"go-wav3drop-tgbot/internal/bot"
	"go-wav3drop-tgbot/internal/config"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("failed to load .env: ", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("failed to load config: ", err)
	}

	taskCtx, cancelTasks := context.WithCancel(context.Background())
	defer cancelTasks()

	h := bot.NewHandler(taskCtx)

	b, err := bot.NewBot(cfg.Token, h)
	if err != nil {
		log.Fatal("failed to create bot: ", err)
	}

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Print("Wav3DropBot started")

	b.Start(signalCtx)

	log.Print("Stopping Wav3DropBot...")

	h.Stop()
	done := make(chan struct{})
	go func() {
		h.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Println("Все задачи завершены")

	case <-time.After(3 * time.Minute):
		log.Println("Время ожидания истекло")
		cancelTasks()

		select {
		case <-done:
			log.Println("Все задачи завершены после отмены")
		case <-time.After(10 * time.Second):
			log.Println("Принудительное завершение приложения")
		}
	}

	log.Print("Wav3DropBot stopped")
}
