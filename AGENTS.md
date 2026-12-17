# image-signature repository rules

This is a public repository. Never name the owner's clients, employers, projects or domains in any file, commit,
PR or issue. Why: public repositories must not expose client identities.

- Stack: Go and Fyne, pure Go UI. Why: the owner wants low memory use and no Electron or webview.
- Targets: macOS, Windows and Linux. Release binaries are built by `make release` when a release is cut, not
  committed. Why: the owner wants the output made at release time.
- First release is text only: centered diagonal text, user-set opacity and size. Why: keeps the first version small.
- Never write to or overwrite the user's original images; always save copies to an output folder.
  Why: a signing tool that damages originals loses the user's photos.
- Tests never touch live external services. Why: tests must run offline and fast.
- Specs live in `docs/specs/<module>.md` and plans in `docs/plans/<module>.md`. Why: one file per module, global
  standard.
- Run `make format`, then `make check` and `make test` before every commit. Why: no CI is set up yet.
