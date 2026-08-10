package services

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestFindFFmpegFromEnvironment(t *testing.T) {
	tempDir := t.TempDir()
	ffmpegPath := filepath.Join(tempDir, "ffmpeg-test")
	if err := os.WriteFile(ffmpegPath, []byte("test"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WX_CHANNEL_FFMPEG_PATH", ffmpegPath)

	got, err := FindFFmpeg()
	if err != nil {
		t.Fatalf("FindFFmpeg() error = %v", err)
	}
	if got != ffmpegPath {
		t.Fatalf("FindFFmpeg() = %q, want %q", got, ffmpegPath)
	}
}

func TestFindFFmpegRejectsInvalidEnvironmentPath(t *testing.T) {
	t.Setenv("WX_CHANNEL_FFMPEG_PATH", filepath.Join(t.TempDir(), "missing-ffmpeg"))

	_, err := FindFFmpeg()
	if !errors.Is(err, ErrFFmpegNotFound) {
		t.Fatalf("FindFFmpeg() error = %v, want ErrFFmpegNotFound", err)
	}
}

func TestExtractMP3Integration(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	t.Setenv("WX_CHANNEL_FFMPEG_PATH", ffmpeg)

	tempDir := t.TempDir()
	inputPath := filepath.Join(tempDir, "input.m4a")
	outputPath := filepath.Join(tempDir, "output.mp3")
	generate := exec.Command(
		ffmpeg,
		"-nostdin", "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=1000:duration=0.25",
		"-codec:a", "aac", inputPath,
	)
	if output, err := generate.CombinedOutput(); err != nil {
		t.Fatalf("generate audio fixture: %v: %s", err, output)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ExtractMP3(ctx, inputPath, outputPath); err != nil {
		t.Fatalf("ExtractMP3() error = %v", err)
	}
	info, err := os.Stat(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("ExtractMP3() produced an empty file")
	}
}
