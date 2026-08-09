package handlers

import "testing"

func TestBatchTaskOutputIdentity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		task      BatchTask
		wantMode  string
		wantID    string
		wantExt   string
		audioOnly bool
	}{
		{
			name:      "default original video",
			task:      BatchTask{ID: "video-1"},
			wantMode:  batchOutputVideo,
			wantID:    "video-1",
			wantExt:   ".mp4",
			audioOnly: false,
		},
		{
			name:      "specific video quality",
			task:      BatchTask{ID: "video-1", FileFormat: "xWT111"},
			wantMode:  batchOutputVideo,
			wantID:    "video-1_xWT111",
			wantExt:   ".mp4",
			audioOnly: false,
		},
		{
			name:      "audio ignores video quality suffix",
			task:      BatchTask{ID: "video-1", FileFormat: "xWT111", OutputMode: "AUDIO"},
			wantMode:  batchOutputAudio,
			wantID:    "video-1_audio",
			wantExt:   ".mp3",
			audioOnly: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := normalizeBatchOutputMode(tt.task.OutputMode); got != tt.wantMode {
				t.Fatalf("normalizeBatchOutputMode() = %q, want %q", got, tt.wantMode)
			}
			if got := tt.task.GetRecordID(); got != tt.wantID {
				t.Fatalf("GetRecordID() = %q, want %q", got, tt.wantID)
			}
			if got := tt.task.GetOutputExtension(); got != tt.wantExt {
				t.Fatalf("GetOutputExtension() = %q, want %q", got, tt.wantExt)
			}
			if got := tt.task.IsAudioOnly(); got != tt.audioOnly {
				t.Fatalf("IsAudioOnly() = %v, want %v", got, tt.audioOnly)
			}
		})
	}
}

func TestSanitizeBatchRecordIDSuffix(t *testing.T) {
	t.Parallel()
	if got := sanitizeBatchRecordIDSuffix(" xWT/111? "); got != "xWT_111_" {
		t.Fatalf("sanitizeBatchRecordIDSuffix() = %q", got)
	}
}
