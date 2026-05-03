package app

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/moutend/cspeak/internal/token"
)

func (a *App) Start(ctx context.Context, u *url.URL) error {
	if err := os.MkdirAll(filepath.Dir(a.inputFilePath), 0700); err != nil {
		return err
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/v1/speak", a.speakHandler)
	mux.HandleFunc("/v1/pause", a.pauseHandler)

	a.server = &http.Server{
		Addr:    u.String(),
		Handler: mux,
		BaseContext: func(listener net.Listener) context.Context {
			return ctx
		},
	}

	a.info.Println("cspeak server starting")
	a.info.Println("listening on", u.String())
	a.info.Println("reading spoken text from", a.inputFilePath)

	go func() {
		a.debug.Println("Starting server:", u)

		if err := a.server.ListenAndServe(); err != nil {
			if err != http.ErrServerClosed {
				a.info.Println("server error:", err)
			}

			a.debug.Println(err)
		}
	}()

	return nil
}

func (a *App) Stop(ctx context.Context) error {
	a.info.Println("cspeak server stopping")
	a.debug.Println("Stopping server")

	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}

	a.info.Println("cspeak server stopped")

	return nil
}

func (a *App) speakHandler(w http.ResponseWriter, r *http.Request) {
	a.info.Println("received speak request")
	a.debug.Println("Called /v1/speak")

	data, err := os.ReadFile(a.inputFilePath)

	if err != nil {
		a.info.Println("failed to read spoken text:", err)
		http.Error(w, `{"error": "invalid request"}`, http.StatusBadRequest)

		return
	}

	tokens, err := token.Split(string(data))

	if err != nil {
		a.info.Println("failed to parse spoken text:", err)
		http.Error(w, `{"error": "failed to parse request"}`, http.StatusBadRequest)

		return
	}

	a.info.Println("speaking", len(tokens), "tokens")
	a.engine.Speak(context.Background(), tokens, a.processOption)
}

func (a *App) pauseHandler(w http.ResponseWriter, r *http.Request) {
	a.info.Println("received pause request")
	a.debug.Println("Called /v1/pause")
	a.engine.Pause(a.processOption)
}
