package tts

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	cspeak "github.com/moutend/cspeak"
	"github.com/moutend/cspeak/internal/token"
)

type ProcessOption struct {
	Debug         *log.Logger
	EnglishVoice  string
	EnglishRate   int
	JapaneseVoice string
	JapaneseRate  int
}

var embeddedAudio struct {
	dir  string
	err  error
	once sync.Once
}

func embeddedAudioDir() (string, error) {
	embeddedAudio.once.Do(func() {
		dir, err := os.MkdirTemp("", "cspeak-audio-*")

		if err != nil {
			embeddedAudio.err = err

			return
		}

		if err := fs.WalkDir(cspeak.WAVs, "wavs", func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			data, err := cspeak.WAVs.ReadFile(path)

			if err != nil {
				return err
			}

			return os.WriteFile(filepath.Join(dir, filepath.Base(path)), data, 0600)
		}); err != nil {
			embeddedAudio.err = err

			return
		}

		embeddedAudio.dir = dir
	})

	return embeddedAudio.dir, embeddedAudio.err
}

func Process(ctx context.Context, ts []token.Token, option ProcessOption) error {
	var cmd *exec.Cmd

	englishVoice := option.EnglishVoice
	englishRate := fmt.Sprint(option.EnglishRate)
	japaneseVoice := option.JapaneseVoice
	japaneseRate := fmt.Sprint(option.JapaneseRate)

	for _, t := range ts {
		switch t.Kind {
		case token.Number, token.Symbol:
			audioDir, err := embeddedAudioDir()

			if err != nil {
				return err
			}

			args := []string{}

			for _, r := range []rune(t.Text) {
				args = append(args, filepath.Join(audioDir, fmt.Sprintf("%03d.wav", r+1)))
			}
			if len(args) == 0 {
				continue
			}

			cmd = exec.CommandContext(ctx, "play", args...)
		case token.Alphabet:
			cmd = exec.CommandContext(ctx, "say", "-v", englishVoice, "-r", englishRate, fmt.Sprintf("%q", t.Text))
		case token.Unicode:
			cmd = exec.CommandContext(ctx, "say", "-v", japaneseVoice, "-r", japaneseRate, fmt.Sprintf("%q", t.Text))
		}

		go option.Debug.Println("Processing:", cmd.String())

		if err := cmd.Run(); err != nil {
			return err
		}
	}

	return nil
}

type Engine struct {
	cancelFuncCounter int
	cancelFuncMap     map[int]context.CancelFunc
	cancelFuncMutex   sync.Mutex
}

func (e *Engine) Speak(ctx context.Context, tokens []token.Token, option ProcessOption) {
	e.cancelFuncMutex.Lock()
	defer e.cancelFuncMutex.Unlock()

	for k := range e.cancelFuncMap {
		if cancel, ok := e.cancelFuncMap[k]; ok {
			cancel()
		}

		delete(e.cancelFuncMap, k)
	}

	ctx, cancel := context.WithCancel(ctx)

	e.cancelFuncCounter += 1
	e.cancelFuncMap[e.cancelFuncCounter] = cancel

	go option.Debug.Println("Speak function invoked:", e.cancelFuncCounter)
	go Process(ctx, tokens, option)
}

func (e *Engine) Pause(option ProcessOption) {
	e.cancelFuncMutex.Lock()
	defer e.cancelFuncMutex.Unlock()

	for k := range e.cancelFuncMap {
		if cancel, ok := e.cancelFuncMap[k]; ok {
			cancel()
		}

		delete(e.cancelFuncMap, k)
	}

	go option.Debug.Println("Pause function invoked:", e.cancelFuncCounter)
}

func (e *Engine) Close() {
}

func NewEngine() *Engine {
	return &Engine{
		cancelFuncMap: map[int]context.CancelFunc{},
	}
}
