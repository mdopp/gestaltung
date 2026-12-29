# Working in gestaltung

This project follows the household's Blaupause, https://github.com/mdopp/blaupause (`regeln/`):
security, look, documentation, size, working with the owner, review. A rule is changed there, not here.

## What this project is

The household's shared look: tokens, base components and the page patterns. Its decisions are in
`docs/adr/`; the README says how a program uses it.

## Build, test, run

`go test ./...` must be green; `go run ./cmd/vorschau > vorschau.html` draws the preview.

## Only here

- Every program pins a tag of this module: a change reaches nobody until they move the pin.
- A colour, a size or a pattern changes with the owner's yes, shown to them as a picture first.
