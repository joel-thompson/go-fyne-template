# Working on this Fyne starter

Keep the starter small enough to copy and rename. Keep window startup separate from widget construction so tests can exercise the UI without opening a desktop window. Keep business logic independent of Fyne. Add packages when a feature needs them, not to anticipate a larger app.

For Go changes, run `task lint` from the repo root after each logical change that builds. Fix findings you introduce and rerun after fixes. Before handoff, run the relevant tests.

## Read the guide for the task

| When you are about to… | Read |
| --- | --- |
| Add a widget, arrange a screen, or fix resizing | [Widgets and layout](agents/ui.md) |
| Handle input, start slow work, or update a widget from a worker | [Callbacks and background work](agents/callbacks.md) |
| Change logic or widget behavior | [Automated and headless tests](agents/testing.md) |
| Launch the desktop app or change what the user sees or how they interact | [Private display and visual feedback loop](agents/visual-testing.md) |
| Install prerequisites or copy the template | [Project README](README.md) |
| Look for a working example to resolve a Fyne design question | [Reference apps](agents/reference-apps.md) |

For Fyne API questions, use the official pages linked in the guides (or the `fyne-docs` skill if available). The version selected in [go.mod](go.mod) is the compatibility target: check unfamiliar calls locally, e.g. `go doc fyne.io/fyne/v2.Do`, rather than upgrading Fyne to match an example.

## When no guide covers the decision

- **Start with the feature.** What must work for the user, and how will you check it? Look for an existing project decision. If there isn't one, compare the simplest viable options against today's requirements, not hypothetical ones.
- **Know when to ask.** Implement the requested behavior. If a meaningful product choice is unresolved, existing data is at risk, or the decision is costly to reverse, explain the trade-off and ask with a recommendation. Otherwise, choose a simple, reversible approach and verify it.
- **Keep the lesson, not a diary.** After a choice is settled and verified, ask: would the next contributor need to know *why* we did this to make a related change safely? If so, update the nearest guide in the same change: “When X, prefer Y because Z; verify by …”. If a decision supersedes old advice, replace it rather than leaving both rules in place.
- **Grow the index only as needed.** Add a guide under `agents/` and link it above only when a reusable decision has no natural home. Routine implementation details belong in code and tests. An unresolved option is not a project convention.
