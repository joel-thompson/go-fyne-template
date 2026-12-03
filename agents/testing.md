# Automated Go and Fyne tests

For a UI behavior change, construct the real controls in a test app. Simulate the user's action with `test.Tap` or `test.Type` and assert the visible result instead of calling a callback directly. Keep references to the controls under test; don't look them up by child index unless their order is what you're testing. Test calculations and parsing with ordinary Go tests, without a Fyne app.

Use `test.NewTempApp(t)` when a test needs its own app; it registers cleanup for you. Fyne's current app is process-wide, so don't run tests that replace it in parallel.

## Before finishing a change

- Format changed Go files with `gofmt`.
- Run the suite with `go test ./...`. Without native GUI dependencies, use `CGO_ENABLED=0 go test -tags ci ./...`. The [lint instructions](../README.md#local-static-analysis) cover headless builds and running without Task.

A passing widget test can prove a label changed, not that its text fits or that the native app launches. For those questions, use the separate [visual testing guide](visual-testing.md). The automated tests do not need the visual tools.

Source: [Fyne: Testing Graphical Apps](https://docs.fyne.io/started/testing/).
