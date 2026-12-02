# Testing and verification

For a UI behavior change, construct the real controls in a test app. Simulate the user's action with `test.Tap` or `test.Type` and assert the visible result instead of calling a callback directly. Keep references to the controls under test; don't look them up by child index unless their order is what you're testing. Test calculations and parsing with ordinary Go tests, without a Fyne app.

Use `test.NewTempApp(t)` when a test needs its own app; it registers cleanup for you. Fyne's current app is process-wide, so don't run tests that replace it in parallel.

## Before finishing a change

- Format changed Go files with `gofmt`.
- With native development dependencies installed, run `go test ./...` and `go vet ./...`. Without them, run `CGO_ENABLED=0 go test -tags ci ./...` and `CGO_ENABLED=0 go vet -tags ci ./...`.
- If appearance, focus, or window behavior changed, run `go run .` on a graphical desktop. Try the affected interaction and resize the window. A headless test can verify that a label changed; it doesn't prove the text fits or the native window launches.
- Report which checks ran. If no desktop was available, say so rather than claiming a visual check.

Source: [Fyne: Testing Graphical Apps](https://docs.fyne.io/started/testing/).
