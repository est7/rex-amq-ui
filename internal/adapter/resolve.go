package adapter

import (
	"errors"
	"os"
	"os/exec"
)

// HomebrewBin is where `brew install corex` puts the adapter.
const HomebrewBin = "/opt/homebrew/opt/corex/bin/corex"

// ErrNoAdapter is a resolution that found no adapter binary.
var ErrNoAdapter = errors.New("adapter: corex not found: set COREX_BIN, install it with Homebrew, or put it on PATH")

// ResolveBin finds the adapter binary: $COREX_BIN as given (an
// explicit choice is never second-guessed), then the Homebrew install, then
// PATH.
func ResolveBin() (string, error) {
	return resolveBin(os.Getenv, isExecutable, exec.LookPath)
}

func resolveBin(getenv func(string) string, isExec func(string) bool, lookPath func(string) (string, error)) (string, error) {
	if p := getenv("COREX_BIN"); p != "" {
		return p, nil
	}
	if isExec(HomebrewBin) {
		return HomebrewBin, nil
	}
	if p, err := lookPath("corex"); err == nil {
		return p, nil
	}
	return "", ErrNoAdapter
}

func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0
}
