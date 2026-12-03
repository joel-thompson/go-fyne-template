# Go + Fyne Starter

A minimal desktop app: a window, a greeting, and a button that changes the greeting. Start in `main.go`; `main_test.go` shows how to test widget behavior without opening a window.

For project conventions and task-specific Fyne guides, start with [AGENTS.md](AGENTS.md).

## Run locally

Install Go (see `go.mod` for the minimum version) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). On Debian, Ubuntu, or Linux Mint:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

Agents: launch the app on the [private display](agents/visual-testing.md), not on the user's desktop. For a manual launch on your own graphical desktop, run:

```sh
go run .
```

To build for your current platform, run `go build -o ./bin/ .`. The executable takes its name from your module and lands in the Git-ignored `bin/` directory.

## Automated tests

With the desktop build prerequisites installed, run `go test ./...`. Without native GUI build dependencies, use Fyne's headless build tag:

```sh
CGO_ENABLED=0 go test -tags ci ./...
```

The example uses [Fyne's graphical testing helpers](https://docs.fyne.io/started/testing/). Don't use the `ci` tag to launch the desktop app.

## Local static analysis

From the repo root, run `task lint`. Without native GUI build dependencies, run `CGO_ENABLED=0 GOFLAGS='-tags=ci' task lint` instead.

[Task](https://taskfile.dev/docs/installation) is optional: you can also run the two commands in [Taskfile.yml](Taskfile.yml) directly. They run `go vet` and a pinned [Staticcheck](https://staticcheck.dev/docs/getting-started/) via `go run`, so no separate analyzer install is needed. Staticcheck requires Go 1.26+ to build; Go can download that toolchain with `GOTOOLCHAIN=auto` without changing the app’s `go.mod`.

## Optional: explore the native UI (Linux)

For a screenshot-and-click session, install the additional tools (Debian/Ubuntu/Mint): `sudo apt install xvfb xauth xdotool dbus-daemon python3-pil`. Follow the [visual testing guide](agents/visual-testing.md). This runs the native build on its own X display; it is not part of `go test`.

## Start a new project

1. Copy the starter files into a new directory, leaving any `.git` and `bin/` directories behind.
2. Run `go mod edit -module example.com/your-app`, substituting your own module path.
3. Rename the window and replace the example widgets in `main.go`. Update the test to match.
4. Replace the starter description in this README. Review `AGENTS.md` and the linked guides: keep conventions that still apply and update examples or paths changed by your app.
5. Run `go mod tidy`, then `go test ./...`. Verify the copied app launches: use the [private display](agents/visual-testing.md) for agent runs or `go run .` for a manual launch on your own desktop.
