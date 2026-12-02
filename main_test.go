package main

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestSayHello(t *testing.T) {
	test.NewTempApp(t)

	greeting, button := newGreeting()

	if got := greeting.Text; got != "Hello, world!" {
		t.Fatalf("initial greeting = %q, want %q", got, "Hello, world!")
	}

	test.Tap(button)

	if got := greeting.Text; got != "Hello from Fyne!" {
		t.Errorf("greeting after tap = %q, want %q", got, "Hello from Fyne!")
	}
}
