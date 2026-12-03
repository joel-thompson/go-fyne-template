# Reference apps

Use these examples when a local guide leaves a design question open. Trace one relevant interaction rather than adopting the app's architecture. Verify any API you use against the Fyne version in [go.mod](../go.mod).

| Repository | Question it can help answer | Where to start |
| --- | --- | --- |
| [Rymdport](https://github.com/Jacalz/rymdport) | How does a desktop UI coordinate a file transfer? | Follow a transfer from `internal/ui/` into `internal/transport/`. |
| [Supersonic](https://github.com/supersonic-app/supersonic) | How does a music client organize navigation, layouts, and custom widgets? | Start in `ui/browsing/`, `ui/layouts/`, or `ui/widgets/`. Its `go.mod` replaces upstream Fyne with a fork. |

To add a repo, append one row with a concrete question and a file or directory worth opening first. No change to the root index is needed.
