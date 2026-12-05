# Contributing

SLD is free software under **GPL-3.0-or-later**. Contributions are accepted
under the same license. We do not require a CLA.

## Developer Certificate of Origin

Sign off every commit:

```bash
git commit -s -m "Your change"
```

The sign-off certifies that you have the right to submit the contribution
under the project license.

## Before opening a PR

```bash
go test ./...
go vet ./...
cd frontend && npm ci && npm run check
```

Keep changes focused. For UI changes, include a screenshot or short recording.
For printer/connector changes, state the printer model, protocol and test
environment.

## License

By contributing, you agree that your contribution is licensed under
GPL-3.0-or-later. No proprietary exceptions are offered.
