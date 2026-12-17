# image-signature: plan

Spec: `docs/specs/image-signature.md`. Mockup: `docs/specs/image-signature-mockup.html`.
Work happens on branch `feat/app`, one commit per task; each commit ticks its own boxes.

### Task 1: Scaffold
- [x] Add Fyne to `go.mod`, an empty window in `main.go`
- [x] `make format`, `make check`, `make test`, `make build` pass

### Task 2: Signing engine (`internal/sign`)
- [x] Decode JPEG and PNG, draw centered rotated text with opacity, size (% of width), rotation, color
- [x] Encode back to the same format (JPEG quality 92)
- [x] Unit tests with generated images

### Task 3: Output rules (`internal/sign`)
- [x] `<name>-signed.<ext>` in the output folder, folder created if missing
- [x] Never overwrite: add ` (2)`, ` (3)`; originals untouched
- [x] Unit tests

### Task 4: Metadata (`internal/sign`)
- [x] XMP packet with author, source URL and rights
- [x] Insert into JPEG (APP1, EXIF kept) and PNG (iTXt)
- [x] Unit tests that read the packet back

### Task 5: UI first screen and file intake (`internal/app`)
- [x] Full-window drop zone, click to choose, folder drop (not recursive)
- [x] Unsupported files flagged "Not supported"

### Task 6: UI editor
- [x] Image list, live preview, signature and metadata fields, rotation, output folder, empty-text validation
- [x] Remembered settings (Fyne preferences)

### Task 7: Signing run and result screens
- [x] Background worker, progress, Cancel
- [x] Done and done-with-errors screens, Open output folder
- [x] Credit line on both result screens: "Created by gusdecool at https://github.com/gusdecool/image-signature" (clickable link)

### Task 8: Release
- [x] `make release` builds macOS, Windows and Linux with `fyne-cross` into `dist/`
- [x] README usage section
