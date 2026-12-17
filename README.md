# image-signature

A free, open source desktop app (macOS, Windows, Linux) that stamps a signature on many images at once, so images
shared on social media are harder to steal.

Drag and drop images, set the text, opacity and size, and save signed copies. The signature is centered, diagonal
text. Source information (author, URL) is also written into the file metadata.

Status: setup. The UI mockup comes first, see `docs/specs/image-signature.md` once it exists.

## Stack

Go and [Fyne](https://fyne.io) (pure Go, no browser engine).

## Development

| Command | What it does |
|---|---|
| `make format` | Formats Go code with gofmt. |
| `make check` | Format check and `go vet`. |
| `make test` | Runs the tests. |
| `make build` | Builds the app for this machine into `dist/`. |

Fyne needs a C compiler (cgo). Release builds for macOS, Windows and Linux are made locally with `make release`,
not on GitHub Actions.

## License

MIT, see `LICENSE`.
