# Visual testing: inspect the running app

Use this loop for changes to layout, focus, navigation, or visible behavior. It runs the native Linux binary on a private Xvfb display, not Fyne's test driver. For repeatable assertions use [automated tests](testing.md) instead; a UI change may warrant both.

1. State what you expect the user to see or be able to do. From the repo root, run `./scripts/ui start` and keep the absolute session directory it prints. Each start builds the current code and opens a fresh app with temporary settings.
2. Run `./scripts/ui shot SESSION` (replace `SESSION` with that directory). **Inspect the PNG at the printed path with an inline image-reading tool.** If none is available, stop the session and report that the screenshot was not inspected; don't launch a desktop viewer. Locate the target in that image, not in source code or a previous run. If the first frame hasn't painted yet, take another shot.
3. Run `./scripts/ui click SESSION X Y` using pixel coordinates from the full-size PNG, or `./scripts/ui key SESSION Tab` to send a key to the focused window. Take another shot and inspect it inline. Compare what is visible with the expectation; a successful click command alone proves nothing.
4. If the result is wrong, isolate the cause. After a code change, stop and start again to test the new build. If you find a repeatable behavior bug, add a Go regression test where practical, not a test that hard-codes screenshot coordinates.
5. Run `./scripts/ui stop SESSION` even after a failed check. Report what you actually observed and any limits. Screenshots and `session.log` stay in the temporary session directory for inspection; remove that directory when no longer needed.

See the [README](../README.md) for dependencies. Never substitute the user's active display if startup fails. The session expires after 30 minutes and has no window manager: it can show Fyne content but not how the user's desktop handles decorations or window switching. It uses a temporary home and private session bus, not a filesystem or network sandbox.
