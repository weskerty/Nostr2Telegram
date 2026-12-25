package main

import (
	"slices"
	"testing"
)

func TestRelaySumado(t *testing.T) {
	d := t.TempDir()
	c := &Conf{v: map[string]string{"DATA_DIR": d}, zonas: []string{"6e", "6g"}}
	a, err := relaysDe(c)
	if err != nil {
		t.Skip("no relay list")
	}
	c.sumar = []string{"wss://x.example"}
	b, err := relaysDe(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range c.zonas {
		if !slices.Equal(b[z], append(slices.Clone(a[z]), "wss://x.example")) {
			t.Fatalf("%s: %v -> %v", z, a[z], b[z])
		}
	}
}
