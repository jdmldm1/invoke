package main

import (
	"slices"
	"testing"
)

func TestRedactArgs(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"no args", []string{"invoke"}, []string{"invoke"}},
		{"other command", []string{"invoke", "serve", "--port", "8080"}, []string{"invoke", "serve", "--port", "8080"}},
		{"password", []string{"invoke", "set-network-password", "hunter2"}, []string{"invoke", "set-network-password", "[redacted]"}},
		{"password with flag", []string{"invoke", "--system", "set-network-password", "hunter2", "--system"}, []string{"invoke", "--system", "set-network-password", "[redacted]", "--system"}},
		{"command without password", []string{"invoke", "set-network-password"}, []string{"invoke", "set-network-password"}},
	}
	for _, c := range cases {
		in := slices.Clone(c.in)
		if got := redactArgs(in); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if !slices.Equal(in, c.in) {
			t.Errorf("%s: input was modified", c.name)
		}
	}
}
