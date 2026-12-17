# image-signature

A free, open source desktop app (macOS, Windows, Linux) that stamps a signature on many images at once, so images
shared on social media are harder to steal.

Drag and drop images, set the text, opacity and size, and save signed copies. The signature is centered, diagonal
text. Source information (author, URL, rights) is also written into the file metadata.

## Usage

1. Drop images onto the window, or click to choose files. JPEG and PNG are supported.
2. Set the signature text, opacity, size and rotation, plus the author, source URL and rights metadata fields.
3. Choose an output folder and click **Sign**.

Your original images are never modified. Signed copies are written to the output folder as `<name>-signed.<ext>`,
with ` (2)`, ` (3)` and so on added if a name is already taken, so nothing is overwritten.

The author, source URL and rights are written into the file metadata (XMP). Note that social platforms strip
metadata when images are uploaded, so the visible text on the image is the real protection.

## Install

Download the zip for your operating system from the
[Releases page](https://github.com/gusdecool/image-signature/releases), extract it, and run the app.

- Mac with Apple Silicon (M1 or newer): `mac-apple-silicon-...zip`; Mac with an Intel chip: `mac-intel-...zip`
  (Apple menu > About This Mac shows the chip). The app is not signed, so macOS may block it on first launch.
  Right-click the app and choose **Open** to allow it.
- Windows: `windows-...zip`; extract it and run `image-signature.exe`.
- Linux: `linux-...zip`; extract it and run `image-signature`.

## Stack

Go and [Fyne](https://fyne.io) (pure Go, no browser engine).

## Development

| Command | What it does |
|---|---|
| `make format` | Formats Go code with gofmt. |
| `make check` | Format check and `go vet`. |
| `make test` | Runs the tests. |
| `make build` | Builds the app for this machine into `dist/`. |

Fyne needs a C compiler (cgo).

## Release

Releases are cut by pushing a tag. Pushing a `vX.Y.Z` tag runs the GitHub Actions release workflow, which builds the
macOS, Windows and Linux packages, writes `SHA256SUMS`, and creates the GitHub release:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The workflow builds and attaches these assets:

- `mac-apple-silicon-image-signature-<tag>.zip`
- `mac-intel-image-signature-<tag>.zip`
- `windows-image-signature-<tag>.zip`
- `linux-image-signature-<tag>.zip`
- `SHA256SUMS`

The local `make release` is the fallback for a Mac with Go, a C compiler and the `fyne` CLI. It builds the two Darwin
zips and `SHA256SUMS` under `dist/<version>/`, with the same version stamping and zip names as the workflow:

```sh
make install-release-tools
make release VERSION=v0.1.0
```

## License

MIT, see `LICENSE`.
