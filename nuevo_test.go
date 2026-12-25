package main

import (
	"bytes"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestPlantilla(t *testing.T) {
	for _, es := range []bool{false, true} {
		r := t.TempDir() + "/.env"
		s := plantilla(es, map[string]string{"BRIDGE_1": "6e <> -1/2", "BRIDGE_10": "6g > -3", "BRIDGE_2": "6s < -4"})
		os.WriteFile(r, []byte(s), 0o600)
		m, err := leerEnv(r)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, o := range opts {
			if o.k == "" {
				continue
			}
			n++
			if v, ok := m[o.k]; !ok || v != o.def && o.k != "BRIDGE_1" || o.en == "" || o.es == "" {
				t.Fatal(o.k, v)
			}
		}
		if len(m) != n+2 || m["BRIDGE_1"] != "6e <> -1/2" || strings.Index(s, "BRIDGE_2=6s < -4\nBRIDGE_10=6g > -3\n\n") < 0 {
			t.Fatal(len(m), n)
		}
		f := map[bool]string{false: ".env.example", true: ".env.example.es"}[es]
		if os.Getenv("UPDATE") != "" {
			os.WriteFile(f, []byte(plantilla(es, map[string]string{"BRIDGE_LANGUAGE": map[bool]string{false: "en", true: "es"}[es]})), 0o644)
		}
		if b, _ := os.ReadFile(f); string(b) != plantilla(es, map[string]string{"BRIDGE_LANGUAGE": map[bool]string{false: "en", true: "es"}[es]}) {
			t.Fatal(f + " is old: UPDATE=1 go test -run TestPlantilla .")
		}
	}
}

func TestConfigurar(t *testing.T) {
	b := armar(t)
	b.p.c.uniones[0].chat = 1
	f := b.t
	f.mu.Lock()
	f.cola = nil
	f.mu.Unlock()
	t.Setenv("TELEGRAM_API_URL", b.p.t.url)
	r := t.TempDir() + "/.env"
	var o bytes.Buffer
	if err := configurar(r, strings.NewReader("2\nmalo\nT\nxx\n-100/7\n6A\n6E, 6g\n\ns\n-100/7\n6s\n1\n-200\n6s\n2\nn\n"), &o); err != nil {
		t.Fatal(err, o.String())
	}
	m, _ := leerEnv(r)
	i, _ := os.Stat(r)
	if m["TELEGRAM_BOT_TOKEN"] != "T" || m["BRIDGE_1"] != "6e,6g <> -100/7" || m["BRIDGE_2"] != "6s > -200" || m["BRIDGE_LANGUAGE"] != "es" || runtime.GOOS != "windows" && i.Mode().Perm() != 0o600 {
		t.Fatal(m, o.String())
	}
	if configurar(t.TempDir()+"/x", strings.NewReader("1\n"), &o) == nil {
		t.Fatal("eof")
	}
}

func TestAnimar(t *testing.T) {
	for _, h := range []string{"lottie_to_png", "img2webp"} {
		if _, err := herramienta(h); err != nil {
			t.Skip(err)
		}
	}
	b, err := os.ReadFile("testdata/ball.tgs")
	if err != nil {
		t.Fatal(err)
	}
	w, err := animar(b)
	if err != nil || string(w[:4]) != "RIFF" || !bytes.Contains(w[:64], []byte("ANIM")) || w[20]&0x12 != 0x12 {
		t.Fatal(err, len(w))
	}
	if _, err = animar([]byte("x")); err == nil {
		t.Fatal("not a tgs")
	}
}
