package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionPrintsAndExitsZero(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--version"}, &out, &errb); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, errb.String())
	}
	if got := out.String(); got != "rex-amq-ui dev\n" {
		t.Fatalf("stdout %q", got)
	}
}

func TestUnknownFlagIsUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"--nope"}, &out, &errb); code != 2 {
		t.Fatalf("exit %d", code)
	}
}

func TestHelpReferencesCorex(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"root", []string{"--help"}, []string{"corex", "$COREX_BIN"}},
		{"open", []string{"open", "--help"}, []string{"corex"}},
		{"waiting", []string{"waiting", "--help"}, []string{"corex", "$COREX_BIN"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := run(tc.args, &out, &errb); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, errb.String())
			}
			help := out.String() + errb.String()
			for _, w := range tc.want {
				if !strings.Contains(help, w) {
					t.Errorf("help missing %q:\n%s", w, help)
				}
			}
			for _, legacy := range []string{"rex-amq-adapter", "REX_AMQ_ADAPTER_BIN"} {
				if strings.Contains(help, legacy) {
					t.Errorf("help still contains %q:\n%s", legacy, help)
				}
			}
		})
	}
}
