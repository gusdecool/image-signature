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

### Task 9: Update engine (`internal/version`, `internal/update`)
- [x] `internal/version.Version` (default `dev`, set by ldflags), semver compare, 24 hour check throttle
- [x] Check GitHub latest release (ignore prereleases and drafts), apply the update with checksum validation, restart helper
- [x] Unit tests with a mocked release source, no live GitHub calls

### Task 10: Update in the UI
- [ ] Banner "Version X is available" with Update now and Later, progress text, Restart now, error line with release link
- [ ] "Check for updates" button in the footer, check at start at most once every 24 hours, remembered in preferences
- [ ] Screens match the mockup state 7

### Task 11: Release and CI workflows
- [x] `.github/workflows/release.yml`: on tag `v*`, build macOS, Windows and Linux zips and `SHA256SUMS`, create the GitHub release
- [x] `.github/workflows/ci.yml`: `make check` and `make test` on pull requests and on main
- [x] Makefile: version ldflags and `SHA256SUMS` for the local `make release`; README and AGENTS.md say Actions is on

### Task 12: App icon and `make app`
- [x] Chosen icon (chibi notary, option 4) saved as `assets/icon.png`; other options removed from the repo
- [ ] Embed the icon in the window and Dock (`main.go`, `SetIcon`), `Icon` in `FyneApp.toml`
- [ ] `make app` builds the `.app` with the icon and opens it (macOS), so no Terminal window opens
