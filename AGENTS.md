# Working on this Fyne starter

Keep the starter small enough to copy and rename. Keep window startup separate from widget construction so tests can exercise the UI without opening a desktop window. Keep business logic independent of Fyne. Add packages when a feature needs them, not to anticipate a larger app.

## Read the guide for the task

| When you are about to… | Read |
| --- | --- |
| Add a widget, arrange a screen, or fix resizing | [Widgets and layout](agents/ui.md) |
| Handle input, start slow work, or update a widget from a worker | [Callbacks and background work](agents/callbacks.md) |
| Change visible behavior, write a test, or verify a UI change | [Testing and verification](agents/testing.md) |
| Install prerequisites, run the desktop app, or copy the template | [Project README](README.md) |

For Fyne API questions, use the official pages linked in the guides (or the `fyne-docs` skill if available). The version selected in [go.mod](go.mod) is the compatibility target: check unfamiliar calls locally, e.g. `go doc fyne.io/fyne/v2.Do`, rather than upgrading Fyne to match an example.

## Growing the guidance

When a feature introduces a convention the next contributor will need, update the relevant guide in the same change. If the task doesn't fit an existing guide, add a focused file under `agents/` and link it in the table above. Describe the decision and how to verify it; use examples to illustrate the rule, not as required file or function names.
