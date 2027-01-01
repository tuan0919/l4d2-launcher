package steam

import "testing"

func TestParseID(t *testing.T) {
	for in, want := range map[string]string{
		"76561197960265731": "STEAM_1:1:1",
		"https://steamcommunity.com/profiles/76561197960265731/": "STEAM_1:1:1",
		"STEAM_0:1:1":                     "STEAM_1:1:1",
		"[U:1:3]":                         "STEAM_1:1:1",
		"https://steamcommunity.com/id/x": "",
		"123":                             "",
	} {
		if got, err := ParseID(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%s: %q %v", in, got, err)
		}
	}
}
