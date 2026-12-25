package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"fiatjaf.com/nostr"
)

func (b *banco) en(chat, tema, id int, txt, resto string) {
	b.u++
	t := ""
	if tema != 0 {
		t = fmt.Sprintf(`"message_thread_id":%d,"is_topic_message":true,`, tema)
	}
	b.t.mu.Lock()
	b.t.cola = append(b.t.cola, fmt.Sprintf(`{"update_id":%d,"message":{"message_id":%d,%s"date":%d,"chat":{"id":%d},"from":{"id":3,"first_name":"Leo"},"text":"%s"%s}}`, b.u, id, t, time.Now().Unix(), chat, txt, resto))
	b.t.mu.Unlock()
}

func TestVarios(t *testing.T) {
	t.Setenv("BRIDGE_2", "6ex0 <> -100/8")
	t.Setenv("BRIDGE_3", "6g3n > -200")
	t.Setenv("BRIDGE_4", "6s < -300")
	b := armar(t)
	b.en(-100, 7, 1, "uno", "")
	b.esperar(2)
	b.en(-100, 8, 2, "dos", "")
	b.esperar(3)
	b.en(-300, 0, 1, "cuatro", "")
	l := b.esperar(4)
	b.en(-200, 0, 1, "solo lee", "")
	b.en(-100, 0, 9, "sin tema", "")
	b.en(-300, 5, 9, "otro tema", "")
	time.Sleep(300 * time.Millisecond)
	b.esperar(4)
	for i, z := range map[int]string{2: "6ex0", 3: "6s"} {
		if etiqueta(l[i], "g") != z || l[i].PubKey != l[0].PubKey {
			t.Fatal(i, l[i])
		}
	}
	for i, x := range []struct {
		z          string
		chat, tema any
	}{{"6ex0", -100.0, 8.0}, {"6g3n", -200.0, nil}} {
		b.r.entrar(deNostr(x.z, "Eva", "hola "+x.z, nil))
		if s := b.salidas(i + 1)[i]; s["chat_id"] != x.chat || s["message_thread_id"] != x.tema {
			t.Fatal(s)
		}
	}
	b.r.entrar(deNostr("6s", "Eva", "no se lee", nil))
	b.salidas(2)
	b.esperar(7)
	b.r.entrar(deNostr("6g3n", "Eva", "ajeno", nostr.Tags{{"e", l[2].ID.Hex()}}))
	if s := b.salidas(3)[2]; s["reply_parameters"] != nil {
		t.Fatal("cita de otro puente", s)
	}
	b.en(-300, 0, 2, "va", `,"reply_to_message":{"message_id":2,"from":{"id":4,"first_name":"Ana"},"text":"otra cosa"}`)
	if e := b.esperar(9)[8]; etiqueta(e, "e") != "" || !strings.Contains(e.Content, "Ana") {
		t.Fatal(e)
	}
}

func TestTopePorGrupo(t *testing.T) {
	t.Setenv("BRIDGE_2", "6ex0 <> -100/8")
	t.Setenv("BRIDGE_3", "6g3n > -200")
	b := armar(t, "--link-geohashes", "0", "--max-per-minute-to-telegram", "5")
	for i := range 6 {
		for _, z := range []string{"6e", "6ex0", "6g3n"} {
			b.r.entrar(deNostr(z, "n", fmt.Sprint("texto ", i), nil))
		}
	}
	n := map[any]int{}
	for _, s := range b.salidas(10) {
		n[s["chat_id"]]++
	}
	if n[-100.0] != 5 || n[-200.0] != 5 {
		t.Fatal(n)
	}
}

func TestUniones(t *testing.T) {
	for _, s := range []string{"6e", "6e - -100", "6a <> -100", "<> -100", ", <> -100", "6e <> grupo", "6e <> -100/x", "6e <> -100/", "6e <> -99999999999999999999"} {
		if u, err := uniones(map[string]string{"BRIDGE_1": s}); err == nil {
			t.Fatal(s, u)
		}
	}
	for _, s := range []string{"6g,6e <> -200", "6g <> -100/7", "6g < -100/7"} {
		if u, err := uniones(map[string]string{"BRIDGE_1": "6e <> -100/7", "BRIDGE_2": s}); err == nil {
			t.Fatal(s, u)
		}
	}
	u, err := uniones(map[string]string{"BRIDGE_1": "", "BRIDGE_10": "6g>-100/7", "BRIDGE_2": " 6E, 6s,6e<>-100/7 ", "BRIDGE_X": "mal"})
	if err != nil || len(u) != 2 || u[0].cual != "BRIDGE_2" || strings.Join(u[0].zonas, ",") != "6e,6s" || u[1].aNostr || !u[1].aTG || u[0].tema != 7 {
		t.Fatal(u, err)
	}
}
