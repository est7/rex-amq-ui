package adapter

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestResolveBinOrder(t *testing.T) {
	if HomebrewBin != "/opt/homebrew/opt/corex/bin/corex" {
		t.Fatalf("HomebrewBin = %q", HomebrewBin)
	}
	if msg := ErrNoAdapter.Error(); !strings.Contains(msg, "corex") || !strings.Contains(msg, "COREX_BIN") || strings.Contains(msg, "rex-amq-adapter") || strings.Contains(msg, "REX_AMQ_ADAPTER_BIN") {
		t.Fatalf("ErrNoAdapter = %q", msg)
	}

	envMap := func(kv map[string]string) func(string) string {
		return func(k string) string { return kv[k] }
	}
	env := func(v string) func(string) string {
		return envMap(map[string]string{"COREX_BIN": v})
	}
	execs := func(paths ...string) func(string) bool {
		return func(p string) bool {
			for _, q := range paths {
				if p == q {
					return true
				}
			}
			return false
		}
	}
	onPath := func(name string) (string, error) {
		if name != "corex" {
			return "", exec.ErrNotFound
		}
		return "/usr/local/bin/corex", nil
	}
	notOnPath := func(string) (string, error) { return "", exec.ErrNotFound }

	cases := []struct {
		name     string
		getenv   func(string) string
		isExec   func(string) bool
		lookPath func(string) (string, error)
		want     string
	}{
		{"the variable wins, even over an installed binary and unchecked", env("/tmp/missing/corex"), execs(HomebrewBin), onPath, "/tmp/missing/corex"},
		{"Homebrew before PATH", env(""), execs(HomebrewBin), onPath, HomebrewBin},
		{"PATH last", env(""), execs(), onPath, "/usr/local/bin/corex"},
		{"legacy REX_AMQ_ADAPTER_BIN is ignored (clean-slate)", envMap(map[string]string{"REX_AMQ_ADAPTER_BIN": "/legacy/rex-amq-adapter"}), execs(), onPath, "/usr/local/bin/corex"},
	}
	for _, c := range cases {
		if got, err := resolveBin(c.getenv, c.isExec, c.lookPath); err != nil || got != c.want {
			t.Errorf("%s: %q %v, want %q", c.name, got, err, c.want)
		}
	}
	if got, err := resolveBin(env(""), execs(), notOnPath); !errors.Is(err, ErrNoAdapter) {
		t.Errorf("nothing found: %q %v", got, err)
	}
	if got, err := resolveBin(envMap(map[string]string{"REX_AMQ_ADAPTER_BIN": "/legacy/rex-amq-adapter"}), execs(), notOnPath); !errors.Is(err, ErrNoAdapter) {
		t.Errorf("legacy env only: %q %v, want ErrNoAdapter", got, err)
	}
}
