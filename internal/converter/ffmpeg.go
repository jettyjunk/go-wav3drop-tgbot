package converter

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func ConvertToWAV(ctx context.Context, inputPath, outputPath string) error {
	wavCtx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	cmd := exec.CommandContext(
		wavCtx,
		"ffmpeg",
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", inputPath,
		"-vn",
		"-ar", "44100",
		"-c:a", "pcm_s16le",
		outputPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctxErr := wavCtx.Err(); ctxErr != nil {
			return ctxErr
		}

		return fmt.Errorf("failed to convert WAV: %w", err)
	}

	return nil
}

func ConvertToMP3(ctx context.Context, inputPath, outputPath string) error {
	mp3Ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	cmd := exec.CommandContext(
		mp3Ctx,
		"ffmpeg",
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", inputPath,
		"-vn",
		"-ar", "44100",
		"-c:a", "libmp3lame",
		"-b:a", "320k",
		outputPath,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if ctxErr := mp3Ctx.Err(); ctxErr != nil {
			return ctxErr
		}

		return fmt.Errorf("failed to convert MP3: %w", err)
	}

	return nil
}
