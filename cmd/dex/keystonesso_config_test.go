package main

import "testing"

func TestKeystoneSSOConfigEntries(t *testing.T) {
	for o, bad := range map[string]bool{
		"https://panel.example.com":     false,
		"http://localhost:3000":         false,
		"https://panel.example.com/":    true,
		"https://panel.example.com/app": true,
		"panel.example.com":             true,
		"":                              true,
		" https://panel.example.com":    true,
		"null":                          true,
		"ftp://panel.example.com":       true,
		"https://panel.example.com?x=1": true,
	} {
		if got := badSSOOrigin(o); got != bad {
			t.Errorf("badSSOOrigin(%q) = %v, want %v", o, got, bad)
		}
	}
	for r, bad := range map[string]bool{
		"https://app.example.com/":        false,
		"https://app.example.com/portal/": false,
		"https://app.example.com/portal":  true,
		"https://app.example.com":         true,
		"http://app.example.com/":         true,
		"https:///portal/":                true,
		"https://app.example.com/?x=1":    true,
		"":                                true,
	} {
		if got := badSSORedirect(r); got != bad {
			t.Errorf("badSSORedirect(%q) = %v, want %v", r, got, bad)
		}
	}
}
