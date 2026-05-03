package tts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmbeddedAudioDir(t *testing.T) {
	dir, err := embeddedAudioDir()

	if err != nil {
		t.Fatal(err)
	}
	if dir == "" {
		t.Fatal("embedded audio directory is empty")
	}

	for _, name := range []string{"001.wav", "128.wav", "mute.wav", "right.wav", "wrong.wav"} {
		info, err := os.Stat(filepath.Join(dir, name))

		if err != nil {
			t.Fatal(err)
		}
		if info.Size() == 0 {
			t.Fatalf("%s is empty", name)
		}
	}
}
