package app

import (
	"context"

	"github.com/moutend/cspeak/internal/token"
	"github.com/moutend/cspeak/internal/tts"
)

func (a *App) Process(ctx context.Context, input string) error {
	tokens, err := token.Split(input)

	if err != nil {
		return err
	}
	if err := tts.Process(ctx, tokens, a.processOption); err != nil {
		return err
	}

	return nil
}
