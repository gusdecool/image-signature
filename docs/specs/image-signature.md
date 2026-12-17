# image-signature: design

Mockup (open in a browser): `docs/specs/image-signature-mockup.html`

A desktop app (macOS, Windows, Linux, Go and Fyne) that stamps a centered diagonal text signature on many images
and writes source information into each file's metadata. First release is text only.

## First screen: drop everything

On start, with no images loaded, the whole window is one large drop zone ("Drop your images here, or click to choose
files"). No other controls are shown, so the user knows the first step. After the first images are added, the editor
below appears; the left drop zone shrinks to "Drop more images here". "Clear all" returns to this first screen.

## Editor layout (one window, about 900 x 600)

| Area | Content |
|---|---|
| Left: image list | Drop zone ("Drop images here or click to add"). After a drop, a list of rows: thumbnail, file name, status (Ready, Signed, Error). Row remove button. "Clear all" button. |
| Right top: live preview | The selected image with the signature drawn as it will be saved. Updates on every control change. |
| Right middle: signature | Text field (default `© <your name>`), Opacity slider 5-100% (default 40%), Size slider 2-20% of image width (default 8%), Rotation slider -90 to 90 degrees (default -30), Color (White or Black). |
| Right middle: metadata | Author, Source URL. Both optional. Written into every output file. |
| Bottom bar | Output folder (Choose button), progress bar, **Sign N images** button. |

Settings (text, opacity, size, color, author, source, output folder) are remembered between runs with Fyne preferences.

## Screens (all clickable in the mockup)

| # | Screen | What the user sees | Leaves when |
|---|---|---|---|
| 1 | First screen | One full-window drop zone, nothing else. | Images are dropped or chosen. |
| 2 | Editor | Image list, live preview, signature and metadata fields, output folder, Sign button. | Sign is clicked, or Clear all (back to 1). |
| 3 | Editor, empty text | Text field turns red with "Enter the signature text." and Sign is disabled. | Text is entered. |
| 4 | Signing | Title "Signing 2 of 3", progress bar, per-file status, Cancel. | All files done (to 5), or Cancel (back to 2). |
| 5 | Done | "All 3 images signed", list of output names, Open output folder, Back to editor, Sign more images. | A button is clicked. |
| 6 | Done with errors | "2 signed, 1 failed", the failed row shows the error. Same buttons as 5. | A button is clicked. |

Screens 5 and 6 end with a credit line at the bottom: "Created by gusdecool at
https://github.com/gusdecool/image-signature" (the link opens in the default browser).

Unsupported files (for example `.webp`) show "Not supported" in the list, have no preview, and are not counted in
the Sign button.

## Behavior

- Accepted input: JPEG and PNG (`.jpg`, `.jpeg`, `.png`), by drag and drop onto the window, a folder drop (images
  inside, not recursive) or the Add button. Other files are skipped and listed as "Not supported".
- The signature is one line of text, centered, rotated by the chosen angle (-90 to 90 degrees, default -30, which rises to
  the right; positive angles tilt down to the right), drawn over the original pixels with the chosen opacity. Size is a percentage of the image width, so every image gets the same look.
- Output: a copy named `<name>-signed.<ext>` in the output folder. The default output folder is `signed/` next to
  the first image. The original is never changed. An existing output file is not overwritten; the app adds
  ` (2)`, ` (3)`.
- Metadata (only when a value is filled in): XMP with `dc:creator` (Author), `dc:source` (Source URL) and
  `dc:rights` (the signature text). JPEG gets an XMP APP1 segment, PNG gets an `iTXt` chunk. Existing EXIF is kept.
- Signing runs in the background, one image at a time, with a progress bar. A failed image shows its error in its
  row and does not stop the rest.
- Large images are processed at full size. JPEG output quality is 92.

## Not in the first release

Image logos, tiled mode, other fonts, WebP/HEIC input, recursive folders, invisible watermarks.

## Notes

- Social platforms strip metadata on upload, so the visible text is the real protection; the metadata helps for
  files sent directly and for proving ownership from the originals.
- Mockup only; no application code is written until the owner approves this design.
