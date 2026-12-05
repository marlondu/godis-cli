package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunHelpAndUnknown(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, `Use command "godis-cli help"`},
		{"help", []string{"help"}, "The commands are:"},
		{"help topic", []string{"help", "add"}, "godis-cli [parameters] <command>"},
		{"help alias", []string{"h", "list"}, "Params:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(tt.args, &out); err != nil {
				t.Fatalf("run: %v", err)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("output missing %q:\n%s", tt.want, out.String())
			}
		})
	}
	if err := run([]string{"bogus"}, &bytes.Buffer{}); err == nil {
		t.Error("unknown command should return an error")
	}
}
