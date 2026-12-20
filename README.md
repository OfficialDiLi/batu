# Batu

**Private, offline speech-to-text on your device.** Batu is a native Go app built with [NSGo](https://github.com/nsgo-dev/nsgo) and the Cactus **Whistle** speech engine. Record from your microphone or open a WAV file, and transcribe locally in 7 languages.

- Landing page: https://officialdili.github.io/batu/
- Downloads: https://github.com/OfficialDiLi/batu/releases/latest

## Features

- **100% offline** — audio is processed locally and never leaves your device.
- **Live mic & WAV import** — capture speech with a live waveform, or load a WAV file (8/16/24/32-bit PCM and 32-bit float, downmixed to mono and resampled to 16 kHz).
- **7 languages** — English, German, French, Spanish, Italian, Dutch, and Polish.
- **Local history** — keeps up to 20 recent transcriptions.
- **Light & dark themes** — obsidian and cactus palettes.
- **Clipboard copy** and transcript viewer.

## Download

Grab the latest packages from [GitHub Releases](https://github.com/OfficialDiLi/batu/releases/latest):

| Platform | Assets |
| :--- | :--- |
| Windows x64 | `batu-<version>-windows-x64-setup.exe` |
| Windows arm64 | `batu-<version>-windows-arm64-setup.exe` |
| Linux x64 | `batu-<version>-linux-x64.zip`, `.deb`, `.rpm` |
| Linux arm64 | `batu-<version>-linux-arm64.zip`, `.deb`, `.rpm` |
| macOS (universal) | `batu-<version>-macos-universal.dmg`, `batu-<version>-macos-universal.zip` (contains `Batu.app`) |
| Android arm64 | `batu-<version>-android-arm64.apk` |
| Android x64 | `batu-<version>-android-x64.apk` |
| Web | `batu-<version>-web.zip` |

Every release also includes `SHA256SUMS.txt`.

macOS builds are ad-hoc signed and not notarized; on first launch, right-click `Batu.app` and choose **Open**.

The Cactus Whistle model is loaded lazily on the first transcription. On the first run, `cactus-go` downloads the Cactus engine library and `whistle.cact` (~17 MB) and caches them under `~/.cache/cactus`; later runs are fully offline. On Linux desktop, live microphone recording requires `arecord` (`alsa-utils`); WAV import works without it.

## Development

Requirements: [Go 1.27.5+](https://go.dev/dl/). `nsgo` is wired in as a Go tool (`go tool nsgo`).

```bash
go tool nsgo dev          # run with hot reload
go test -v ./...          # run tests (fake mic + fake transcriber)
go tool nsgo build        # build targets configured in nsgo.yaml into ./dist
go tool nsgo check        # cross-platform compile check
go tool nsgo build -target linux_x64,windows_x64
```


## Project structure

| File | Responsibility |
| :--- | :--- |
| `app.go` | Entry point (`main`), `nsgo.Run`, dependency wiring, constants. |
| `controller.go` | Reactive state, recording lifecycle, RMS metering, async transcription, WAV loading, clipboard, toasts, history. |
| `welcome.go` | Landing screen with Get Started and Load WAV actions. |
| `view.go` | Main workspace, embedded `logo.png`, responsive layout, waveform canvas, transcript, history. |
| `buttons.go` / `theme.go` | Reusable buttons and light/dark palettes. |
| `recorder.go` | Thread-safe `int16` sample buffer (up to 10 minutes at 16 kHz). |
| `capture_linux.go` / `capture_other.go` | Microphone capture (`arecord` on Linux, `nsgo/microphone` elsewhere). |
| `wav.go` | Pure-Go WAV decoder, mono downmix, resample to 16 kHz. |
| `speech.go` | `whistleTranscriber` wrapper around `cactus.NewWhistle`. |
| `nsgo.yaml` | App identity, build targets, permissions. |
| `index.html` | Landing page hosted on GitHub Pages. |
| `.github/workflows/release.yml` | CI that builds all platform packages and publishes GitHub Releases. |

## Acknowledgements

- [NSGo](https://github.com/nsgo-dev/nsgo) — cross-platform native UI framework for Go.
- [cactus-go](https://github.com/zbiljic/cactus-go) / Cactus Compute Whistle — on-device speech model and engine.
