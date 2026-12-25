package main

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"fiatjaf.com/nostr"
)

const geo32 = "0123456789bcdefghjkmnpqrstuvwxyz"

var listas = []string{
	"https://raw.githubusercontent.com/permissionlesstech/georelays/main/nostr_relays.csv",
	"https://raw.githubusercontent.com/permissionlesstech/bitchat/main/relays/online_relays_gps.csv",
}

func centro(z string) (lat, lon float64) {
	a, o, par := [2]float64{-90, 90}, [2]float64{-180, 180}, true
	for _, c := range z {
		n := strings.IndexRune(geo32, c)
		for i := 4; i >= 0; i-- {
			r := &a
			if par {
				r = &o
			}
			m := (r[0] + r[1]) / 2
			if n>>i&1 == 1 {
				r[0] = m
			} else {
				r[1] = m
			}
			par = !par
		}
	}
	return (a[0] + a[1]) / 2, (o[0] + o[1]) / 2
}

func lejos(a, o, b, p float64) float64 {
	const g = math.Pi / 180
	x := math.Pow(math.Sin((b-a)*g/2), 2) + math.Cos(a*g)*math.Cos(b*g)*math.Pow(math.Sin((p-o)*g/2), 2)
	return 12742 * math.Asin(math.Sqrt(x))
}

func cercanos(datos, z string, n int) (r []string) {
	f, _ := csv.NewReader(strings.NewReader(datos)).ReadAll()
	type R struct {
		u string
		d float64
	}
	var l []R
	a, o := centro(z)
	for _, x := range f {
		if len(x) < 3 {
			continue
		}
		b, e1 := strconv.ParseFloat(strings.TrimSpace(x[1]), 64)
		p, e2 := strconv.ParseFloat(strings.TrimSpace(x[2]), 64)
		if e1 == nil && e2 == nil {
			u := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(x[0]), "wss://"), "/")
			l = append(l, R{"wss://" + strings.TrimSuffix(u, ":443"), lejos(a, o, b, p)})
		}
	}
	slices.SortStableFunc(l, func(x, y R) int { return cmp.Compare(x.d, y.d) })
	for _, x := range l[:min(n, len(l))] {
		r = append(r, x.u)
	}
	return r
}

func relaysDe(c *Conf) (map[string][]string, error) {
	r := map[string][]string{}
	if len(c.relays) > 0 {
		for _, z := range c.zonas {
			r[z] = c.relays
		}
		return r, nil
	}
	for i, u := range listas {
		copia := filepath.Join(c.S("DATA_DIR"), "relays"+strconv.Itoa(i)+".csv")
		b, err := bajar(http.DefaultClient, u, 1<<20)
		if err == nil && len(cercanos(string(b), "0", 5)) == 5 {
			if err = os.WriteFile(copia, b, 0o600); err != nil {
				log.Printf("Could not save the relay list: %v", err)
			}
		} else if b, err = os.ReadFile(copia); err != nil {
			log.Printf("Relay list %d not available", i)
			continue
		}
		for _, z := range c.zonas {
			for _, x := range cercanos(string(b), z, 5) {
				if !slices.Contains(r[z], x) {
					r[z] = append(r[z], x)
				}
			}
		}
	}
	for _, z := range c.zonas {
		for _, x := range c.sumar {
			if !slices.Contains(r[z], x) {
				r[z] = append(r[z], x)
			}
		}
	}
	if len(r) == 0 {
		return nil, errors.New("no relay list; set NOSTR_RELAYS")
	}
	return r, nil
}

func secreto(c *Conf) ([]byte, error) {
	if s := c.S("NOSTR_KEY_SECRET"); s != "" {
		return []byte(s), nil
	}
	ruta := filepath.Join(c.S("DATA_DIR"), "secret.key")
	b, err := os.ReadFile(ruta)
	if err == nil && len(b) >= 32 || err != nil && !os.IsNotExist(err) {
		return b, err
	}
	b = []byte(rand.Text() + rand.Text())
	return b, os.WriteFile(ruta, b, 0o600)
}

func clave(sec []byte, autor string) nostr.SecretKey {
	for i := byte(0); ; i++ {
		h := hmac.New(sha256.New, sec)
		h.Write([]byte(autor))
		h.Write([]byte{i})
		if k, err := nostr.SecretKeyFromHex(hex.EncodeToString(h.Sum(nil))); err == nil {
			return k
		}
	}
}

func publicar(pool *nostr.Pool, us []string, ev nostr.Event) int {
	ctx, fin := context.WithTimeout(context.Background(), 12*time.Second)
	defer fin()
	n := 0
	var fallos []string
	for r := range pool.PublishMany(ctx, us, ev) {
		if r.Error == nil {
			n++
		} else {
			fallos = append(fallos, r.RelayURL+": "+cortar(unaLinea(r.Error.Error()), 90))
		}
	}
	if n == 0 {
		log.Printf("No relay accepted the message: %s", strings.Join(fallos, " | "))
	}
	return n
}
