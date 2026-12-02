# Go + Fyne Starter

A minimal desktop app: a window, a greeting, and a button that changes the greeting. Start in `main.go`; `main_test.go` shows how to test widget behavior without opening a window.

For project conventions and task-specific Fyne guides, start with [AGENTS.md](AGENTS.md).

## Run locally

Install Go (see `go.mod` for the minimum version) and the [Fyne desktop prerequisites](https://docs.fyne.io/started/quick/). On Debian, Ubuntu, or Linux Mint:

```sh
sudo apt install build-essential pkg-config libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev
```

Then run the app from a graphical desktop session:

```sh
go run .
```

To build for your current platform, run `go build -o ./bin/ .`. The executable takes its name from your module and lands in the Git-ignored `bin/` directory.

## Test

With the desktop build prerequisites installed, run `go test ./...` and `go vet ./...`. On CI or a machine without native GUI build dependencies, use Fyne's headless build tag:

```sh
CGO_ENABLED=0 go test -tags ci ./...
CGO_ENABLED=0 go vet -tags ci ./...
```

The example uses [Fyne's graphical testing helpers](https://docs.fyne.io/started/testing/). Don't use the `ci` tag to launch the desktop app.

## Start a new project

1. Copy the starter files into a new directory, leaving any `.git` and `bin/` directories behind.
2. Run `go mod edit -module example.com/your-app`, substituting your own module path.
3. Rename the window and replace the example widgets in `main.go`. Update the test to match.
4. Replace the starter description in this README. Review `AGENTS.md` and the linked guides: keep conventions that still apply and update examples or paths changed by your app.
5. Run `go mod tidy`, then `go test ./...` and `go run .`.
