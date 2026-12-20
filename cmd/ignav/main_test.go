package main

import (
	"os"
	"testing"
)

func TestMainVersion(t *testing.T) {
	origArgs := os.Args
	origExit := exit
	defer func() {
		os.Args = origArgs
		exit = origExit
	}()

	var gotCode = -1
	exit = func(code int) { gotCode = code }
	os.Args = []string{"ignav", "--version"}

	main()
	if gotCode != 0 {
		t.Fatalf("expected exit 0, got %d", gotCode)
	}
}
