# Callbacks and background work

A quick change belongs in the Fyne callback itself. For example, a button can call a label's `SetText` directly; neither a goroutine nor `fyne.Do` would help.

For work that might block, such as reading a large file:

1. In the callback, read the inputs you need from widgets. Show that work has started; disable the action if starting twice would be a mistake.
2. Pass those input values to a worker goroutine. Do the slow operation there, not inside a Fyne callback.
3. From the worker, use `fyne.Do(func() { ... })` to display the result or error and restore the controls. Don't read widget state from the worker to decide what to compute.

If the screen can close or a newer request can replace the old one, cancel obsolete work where possible. Inside the queued UI update, check that the result still belongs to the active screen and request before changing any controls. Even a canceled worker may already have queued its result.

`fyne.Do` queues the update; returning from it does not mean the update has run. Use `fyne.DoAndWait` from a worker only when its next step actually depends on completion. Never block the UI callback waiting for a worker that needs the UI to proceed.

When adding background work on Fyne 2.8, also run `CGO_ENABLED=0 go test -tags ci,migrated_fynedo ./...`. To inspect the interaction with the same [threading migration](https://docs.fyne.io/explore/migrations/) enabled, start the [private visual session](visual-testing.md) with `GOFLAGS=-tags=migrated_fynedo ./scripts/ui start`.

Source: [Fyne: Using Goroutines](https://docs.fyne.io/started/goroutines/), including version-specific migration notes.
