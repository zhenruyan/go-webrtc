# Contributing to gowebrtc

Thanks for your interest in contributing! This document explains how to get
your changes merged smoothly.

## Code of Conduct

This project adheres to a [Code of Conduct](CODE_OF_CONDUCT.md). By
participating you are expected to uphold it.

## Getting started

```bash
git clone https://github.com/zhenruyan/go-webrtc
cd gowebrtc
go test ./...
```

The project is **pure Go** — it builds with `CGO_ENABLED=0` and requires no C
toolchain or system libraries.

## Development workflow

1. Fork the repo and create a topic branch from `main`.
2. Make your change with tests.
3. Run the full local check suite:

   ```bash
   make check    # fmt-check + vet + lint + test
   ```

4. Commit using [Conventional Commits](https://www.conventionalcommits.org/)
   style messages, e.g. `feat(rtc): add media track support`.
5. Open a Pull Request describing the motivation and the change.

## Coding guidelines

- Format with `gofmt` (run `make fmt`). CI rejects unformatted code.
- Keep the public API faithful to the libdatachannel style where it makes sense
  (callback setters `OnX`, `Description`, `Candidate`, etc.).
- Every exported symbol must have a doc comment.
- Add or update tests for any behavioural change. The `rtc` package has a
  loopback DataChannel test; the `client` package has a full signaling
  integration test — use them as templates.
- Avoid introducing CGo or non-Go dependencies. This is a hard requirement.

## Reporting bugs

Open an issue using the bug report template. Include the Go version, OS, a
minimal reproduction, and logs if possible.

## Proposing features

Open a feature request issue first so the design can be discussed before you
invest implementation effort.

## License

By contributing, you agree that your contributions will be licensed under the
[Mozilla Public License 2.0](LICENSE), the same license as the project.
