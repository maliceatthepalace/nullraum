package main

import "testing"

func TestAllowedHost(t *testing.T) {
	cases := []struct {
		host, own string
		ok        bool
	}{
		{"127.0.0.1:7777", "127.0.0.1", true},
		{"localhost:7777", "127.0.0.1", true},
		{"LOCALHOST.:7777", "127.0.0.1", true},
		{"[::1]:7777", "127.0.0.1", true},
		{"192.168.1.20:7777", "0.0.0.0", true},
		{"mypc.local:7777", "mypc.local", true},
		{"evil.example:7777", "127.0.0.1", false},
		{"evil.example", "", false},
		{"localhost.evil.example:7777", "127.0.0.1", false},
	}
	for _, c := range cases {
		if got := allowedHost(c.host, c.own); got != c.ok {
			t.Errorf("allowedHost(%q, %q) = %v, want %v", c.host, c.own, got, c.ok)
		}
	}
}
