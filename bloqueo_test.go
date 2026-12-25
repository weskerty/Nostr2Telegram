package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"fiatjaf.com/nostr"
)

func TestBloqueo(t *testing.T) {
	b := armar(t)
	k := nostr.Generate()
	pub := k.Public().Hex()
	quien := "malo#" + pub[60:]
	manda := func(z, nom string) { b.r.entrar(evento(k, z, nom, "compra "+nom+time.Now().String(), nil)) }
	cita := func(id int, de, orden string, msg int) {
		b.tg(id, fmt.Sprintf(`%s,"text":"%s","reply_to_message":{"message_id":%d,"from":{"id":99,"is_bot":true,"first_name":"p"},"text":"🅽 %s: compra","entities":[{"type":"bold","offset":3,"length":%d}]}`, de, orden, msg, quien, len(quien)))
	}
	admin, otro := `"from":{"id":1,"first_name":"A"}`, `"from":{"id":2,"first_name":"B"}`
	manda("6e", "malo")
	b.salidas(1)
	cita(20, otro, "/block", 5001)
	cita(21, matter, "/block", 5001)
	cita(22, `"from":{"id":8,"is_bot":true,"first_name":"c"},"sender_chat":{"id":-55,"title":"canal"}`, "/block", 5001)
	cita(23, admin, "/block@otrobot", 5001)
	b.salidas(1)
	manda("6e", "malo")
	b.salidas(2)
	cita(24, admin, "/block@P", 5001)
	if s := fmt.Sprint(b.salidas(3)[2]["text"]); s != "🚫 Bloqueado: "+quien {
		t.Fatal(s)
	}
	n := len(b.r.evs)
	manda("6e", "malo")
	manda("6g", "otro nombre")
	b.salidas(3)
	b.esperar(n + 2)
	b.r.entrar(deNostr("6e", "malo", "soy otra persona", nil))
	b.salidas(4)

	p := &Puente{c: b.p.c}
	if err := p.leerBloqueos(); err != nil || !p.bloqueado(-100, pub, "x#0000") || p.bloqueado(-200, pub, quien) {
		t.Fatal(err, p.bloqs)
	}
	cita(25, `"from":{"id":8,"is_bot":true,"first_name":"G"},"sender_chat":{"id":-100,"title":"g"}`, "/unblock", 5001)
	b.salidas(5)
	manda("6e", "malo")
	b.salidas(6)

	b.p.mu.Lock()
	b.p.regs = nil
	b.p.mu.Unlock()
	cita(26, admin, "/block", 5001)
	b.salidas(7)
	if d, _ := os.ReadFile(b.p.rutaB); string(d) != "-100 ? "+quien+"\n" {
		t.Fatal(string(d))
	}
	manda("6e", "malo")
	manda("6e", "nombre nuevo")
	b.salidas(7)
	if d, _ := os.ReadFile(b.p.rutaB); string(d) != "-100 "+pub+" "+quien+"\n" {
		t.Fatal(string(d))
	}
	cita(27, admin, "/block", 5001)
	b.salidas(8)
	if !b.p.bloqueado(-100, pub, "z#0000") {
		t.Fatal("perdio la clave")
	}
	b.tg(28, admin+`,"text":"/unblock `+quien+`"`)
	b.salidas(9)
	manda("6e", "malo")
	b.salidas(10)
	b.tg(29, admin+`,"text":"/block"`)
	if s := fmt.Sprint(b.salidas(11)[10]["text"]); !strings.HasPrefix(s, "Cita un") {
		t.Fatal(s)
	}
}

func TestBloqueoPropio(t *testing.T) {
	b := armar(t)
	b.wa(1, "Juan", "hola", "")
	b.esperar(2)
	b.tg(2, `"from":{"id":1,"first_name":"A"},"text":"/block","reply_to_message":{"message_id":1,`+matter+`,"text":"🆆 Juan: hola"}`)
	if s := fmt.Sprint(b.salidas(1)[0]["text"]); !strings.HasPrefix(s, "Cita un") || len(b.p.bloqs) > 0 {
		t.Fatal(s, b.p.bloqs)
	}
	b.esperar(2)
}
