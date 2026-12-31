package main

import "testing"

func TestVersionName(t *testing.T) {
	for recorded, want := range map[string]string{
		"v0.8.0":                             "0.8.0",
		"(devel)":                            "dev",
		"":                                   "dev",
		"v0.0.0-20261231120000-1521892e19f8": "0.0.0-20261231120000-1521892e19f8",
	} {
		if got := versionName(recorded); got != want {
			t.Errorf("versionName(%q) = %q, want %q", recorded, got, want)
		}
	}
}
