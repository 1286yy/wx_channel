package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var ErrFFmpegNotFound = errors.New("ffmpeg executable not found")

// FindFFmpeg resolves FFmpeg from an explicit environment variable, beside the
// application executable, or from PATH. Keeping the binary external avoids
// adding a large third-party executable to the repository.
func FindFFmpeg() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("WX_CHANNEL_FFMPEG_PATH")); configured != "" {
		if info, err := os.Stat(configured); err == nil && !info.IsDir() {
			return configured, nil
		}
		return "", fmt.Errorf("%w: WX_CHANNEL_FFMPEG_PATH=%s", ErrFFmpegNotFound, configured)
	}

	if executable, err := os.Executable(); err == nil {
		for _, name := range []string{"ffmpeg.exe", "ffmpeg"} {
			candidate := filepath.Join(filepath.Dir(executable), name)
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				return candidate, nil
			}
		}
	}

	if ffmpeg, err := exec.LookPath("ffmpeg"); err == nil {
		return ffmpeg, nil
	}
	return "", ErrFFmpegNotFound
}

// ExtractMP3 converts the first audio stream to a broadly compatible MP3.
func ExtractMP3(ctx context.Context, inputPath, outputPath string) error {
	ffmpeg, err := FindFFmpeg()
	if err != nil {
		return err
	}

	cmd := exec.CommandContext(
		ctx,
		ffmpeg,
		"-nostdin",
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", inputPath,
		"-map", "0:a:0",
		"-vn",
		"-codec:a", "libmp3lame",
		"-b:a", "192k",
		"-id3v2_version", "3",
		outputPath,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		message := strings.TrimSpace(stderr.String())
		if len(message) > 800 {
			message = message[len(message)-800:]
		}
		if message != "" {
			return fmt.Errorf("ffmpeg: %s", message)
		}
		return fmt.Errorf("ffmpeg: %w", err)
	}

	info, err := os.Stat(outputPath)
	if err != nil {
		return fmt.Errorf("audio output missing: %w", err)
	}
	if info.Size() == 0 {
		return fmt.Errorf("audio output is empty")
	}
	return nil
}
