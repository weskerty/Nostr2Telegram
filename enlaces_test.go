package main

import (
	"strings"
	"testing"

	"fiatjaf.com/nostr"
)

func TestHayEnlace(t *testing.T) {
	for s, si := range map[string]bool{
		"mira malo.dev/a": true, "MALO.STORE": true, "a.b.malo.dev:80": true, "tg://resolve?domain=x": true, "t.me/abc": true, "https://1.2.3.4/a": true, "malo.com,hola": true,
		"hola.como estas": false, "son 3.500 gs": false, "a las 10.30": false, "bueno...dale": false, "": false,
	} {
		if hayEnlace(s) != si {
			t.Errorf("%q: quiero %v", s, si)
		}
	}
}

func TestEnlacesATelegram(t *testing.T) {
	b := armar(t, "--allow-links-to-telegram", "0")
	b.r.entrar(deNostr("6e", "ana", "mira malo.dev/a", nil))
	b.r.entrar(deNostr("6e", "malo.com", "hola gente", nil))
	b.r.entrar(deNostr("6e", "ana", "> @x.dev: https://malo.com/a\nhola malo.dev", nostr.Tags{{"x", "00"}, {"file-type", "image/png"}}))
	for _, s := range b.salidas(2) {
		if x := s["text"].(string); hayEnlace(x) || !strings.Contains(x, "hola") {
			t.Errorf("%q", x)
		}
	}
}
