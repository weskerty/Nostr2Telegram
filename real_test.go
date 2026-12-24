package main

import (
	"context"
	"os"
	"testing"
	"time"

	"fiatjaf.com/nostr"
)

func TestReal(t *testing.T) {
	z := os.Getenv("REAL_GEOHASH")
	if z == "" {
		t.Skip("set REAL_GEOHASH to an empty geohash")
	}
	c := &Conf{v: map[string]string{"DATA_DIR": t.TempDir()}, zonas: []string{z}}
	c.relays = lista(os.Getenv("REAL_RELAYS"))
	rel, err := relaysDe(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(rel[z])
	lee := nostr.NewPool()
	ctx, fin := context.WithTimeout(context.Background(), 25*time.Second)
	defer fin()
	ch := lee.SubscribeMany(ctx, append([]string{}, rel[z]...), nostr.Filter{Kinds: []nostr.Kind{20000}, Tags: nostr.TagMap{"g": {z}}, Since: nostr.Now()}, nostr.SubscriptionOptions{})
	time.Sleep(6 * time.Second)
	ev := deNostr(z, "test", "Nostr2Telegram test", nil)
	ya := time.Now()
	go func() { t.Logf("accepted by %d of %d", publicar(nostr.NewPool(), rel[z], ev), len(rel[z])) }()
	for e := range ch {
		if e.Event.ID == ev.ID {
			t.Logf("arrived through %s in %s", e.Relay.URL, time.Since(ya))
			time.Sleep(13 * time.Second)
			return
		}
	}
	t.Fatal("did not arrive")
}
