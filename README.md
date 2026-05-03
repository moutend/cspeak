# cspeak

`cspeak` is a small speech synthesis command-line tool and HTTP server. It splits input text into alphabet, number, symbol, and Unicode tokens, then reads them aloud with macOS speech voices and embedded WAV assets for ASCII characters.

## Requirements

- Go 1.20 or later
- macOS `say`
- SoX `play`

Install SoX with Homebrew if needed:

```sh
brew install sox
```

## Installation

```sh
go install github.com/moutend/cspeak/cmd/cspeak@latest
```

For local development:

```sh
go build ./cmd/cspeak
```

## Usage

Read text directly:

```sh
cspeak process "Hello, 123. こんにちは"
```

Read text from a file:

```sh
cspeak process --file message.txt
```

Select voices and rates:

```sh
cspeak process \
  --english-voice Alex \
  --english-rate 280 \
  --japanese-voice Kyoko \
  --japanese-rate 480 \
  "Hello, こんにちは"
```

Start the HTTP server:

```sh
cspeak serve --host localhost --port 8501
```

The server reads text from:

```text
~/.local/state/cspeak/spoken.txt
```

Trigger speech:

```sh
curl -X POST http://localhost:8501/v1/speak
```

Pause current speech:

```sh
curl -X POST http://localhost:8501/v1/pause
```

## Commands

- `cspeak process`: speak the given text or the contents of a file.
- `cspeak serve`: start an HTTP server with speak and pause endpoints.
- `cspeak version`: print the build version.

Use `--debug` with any command to print debug logs.

## Development

Run tests:

```sh
go test ./...
```

Generate embedded WAV assets with the helper command:

```sh
go run ./cmd/prepare
```

The helper uses `say` and `sox`, and writes WAV files for embedded ASCII audio assets.

## License

MIT
