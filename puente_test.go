package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"fiatjaf.com/nostr"
	"github.com/coder/websocket"
)

type relayFalso struct {
	mu   sync.Mutex
	evs  []nostr.Event
	subs map[string]func(nostr.Event)
	n    int
}

func (f *relayFalso) entrar(e nostr.Event) {
	f.mu.Lock()
	f.evs = append(f.evs, e)
	var l []func(nostr.Event)
	for _, s := range f.subs {
		l = append(l, s)
	}
	f.mu.Unlock()
	for _, s := range l {
		s(e)
	}
}

func (f *relayFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	ctx := context.Background()
	for {
		_, b, err := c.Read(ctx)
		if err != nil {
			return
		}
		var m []json.RawMessage
		json.Unmarshal(b, &m)
		switch string(m[0]) {
		case `"EVENT"`:
			var e nostr.Event
			json.Unmarshal(m[1], &e)
			ok := e.VerifySignature() && e.CheckID()
			c.Write(ctx, websocket.MessageText, fmt.Appendf(nil, `["OK","%s",%t,""]`, e.ID.Hex(), ok))
			if ok {
				f.entrar(e)
			}
		case `"REQ"`:
			var fi nostr.Filter
			json.Unmarshal(m[2], &fi)
			id := string(m[1])
			f.mu.Lock()
			f.n++
			f.subs[fmt.Sprint(f.n)] = func(e nostr.Event) {
				if fi.Matches(e) {
					j, _ := json.Marshal(e)
					c.Write(ctx, websocket.MessageText, fmt.Appendf(nil, `["EVENT",%s,%s]`, id, j))
				}
			}
			f.mu.Unlock()
			c.Write(ctx, websocket.MessageText, fmt.Appendf(nil, `["EOSE",%s]`, id))
		}
	}
}

type tgFalso struct {
	mu   sync.Mutex
	cola []string
	sale []map[string]any
	foto int
	cual []string
	sube int
	n    int64
}

func (f *tgFalso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	switch _, m, _ := strings.Cut(r.URL.Path, "/botT/"); {
	case r.URL.Path == "/api/upload":
		f.sube++
		io.WriteString(w, `{"success":true,"url":"https://files.evogb.win/abc.jpg"}`)
	case strings.HasPrefix(r.URL.Path, "/bot") && !strings.HasPrefix(r.URL.Path, "/botT/"):
		io.WriteString(w, `{"ok":false,"error_code":401,"description":"Unauthorized"}`)
	case r.URL.Path == "/roto/upload":
		w.WriteHeader(500)
	case r.URL.Path == "/bueno/upload":
		x := r.Header.Get("X-Sha-256")
		if a := r.Header.Get("Authorization"); r.Method != "PUT" || !strings.HasPrefix(a, "Nostr ") || string(b) != "datos" {
			w.WriteHeader(401)
			return
		}
		f.sube++
		fmt.Fprintf(w, `{"sha256":"%s","url":"x"}`, x)
	case strings.HasPrefix(r.URL.Path, "/file/"):
		io.WriteString(w, "datos")
	case m == "getMe":
		io.WriteString(w, `{"ok":true,"result":{"id":99,"username":"p","can_read_all_group_messages":true}}`)
	case m == "getChatMember":
		s := "member"
		if strings.Contains(string(b), `"user_id":1}`) {
			s = "administrator"
		}
		fmt.Fprintf(w, `{"ok":true,"result":{"status":"%s"}}`, s)
	case m == "getFile":
		io.WriteString(w, `{"ok":true,"result":{"file_path":"a/b.jpg"}}`)
	case m == "getUpdates":
		if len(f.cola) == 0 {
			f.mu.Unlock()
			time.Sleep(50 * time.Millisecond)
			f.mu.Lock()
		}
		io.WriteString(w, `{"ok":true,"result":[`+strings.Join(f.cola, ",")+`]}`)
		f.cola = nil
	case m == "sendMessage":
		var d map[string]any
		json.Unmarshal(b, &d)
		f.sale = append(f.sale, d)
		f.n++
		fmt.Fprintf(w, `{"ok":true,"result":{"message_id":%d}}`, 5000+f.n)
	default:
		f.foto++
		f.cual = append(f.cual, m)
		io.WriteString(w, `{"ok":true,"result":{"message_id":7000}}`)
	}
}

type banco struct {
	*testing.T
	r *relayFalso
	t *tgFalso
	p *Puente
	u int
}

func armar(t *testing.T, cfg ...string) *banco {
	r, f := &relayFalso{subs: map[string]func(nostr.Event){}}, &tgFalso{}
	sr, st := httptest.NewServer(r), httptest.NewServer(f)
	t.Setenv("TELEGRAM_BOT_TOKEN", "T")
	cfg = append([]string{"--bridge-language", "es"}, cfg...)
	c, err := leerConf(append([]string{"--bridge-1", "6e,6g <> -100/7", "--data-dir", t.TempDir(), "--telegram-api-url", st.URL, "--upload-servers", st.URL + "/roto," + st.URL + "/api/upload",
		"--nostr-relays", "ws" + strings.TrimPrefix(sr.URL, "http")}, cfg...))
	if err != nil {
		t.Fatal(err)
	}
	p, err := nuevoPuente(c)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, u := range c.uniones {
		if u.aTG {
			n += len(u.zonas)
		}
	}
	if p.escucharTodo(); n > 0 {
		for range 100 {
			r.mu.Lock()
			k := len(r.subs)
			r.mu.Unlock()
			if k == n {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	fin, listo := make(chan struct{}), make(chan struct{})
	go func() { p.leerTG(fin); close(listo) }()
	t.Cleanup(func() { close(fin); <-listo; p.enviar.Wait(); p.pool.Close("fin"); st.Close() })
	return &banco{t, r, f, p, 0}
}

func (b *banco) tg(id int, resto string) {
	b.u++
	b.t.mu.Lock()
	b.t.cola = append(b.t.cola, fmt.Sprintf(`{"update_id":%d,"message":{"message_id":%d,"message_thread_id":7,"is_topic_message":true,"date":%d,"chat":{"id":-100},%s}}`, b.u, id, time.Now().Unix(), resto))
	b.t.mu.Unlock()
}

const matter = `"from":{"id":5,"is_bot":true,"first_name":"mb"}`

func (b *banco) wa(id int, nom, txt, resto string) {
	s, _ := json.Marshal("🆆 " + nom + ": " + txt)
	b.tg(id, fmt.Sprintf(`%s,"text":%s,"entities":[{"type":"bold","offset":3,"length":%d}]%s`, matter, s, len(nom), resto))
}

func (b *banco) esperar(n int) []nostr.Event {
	b.Helper()
	for range 150 {
		b.r.mu.Lock()
		l := append([]nostr.Event{}, b.r.evs...)
		b.r.mu.Unlock()
		if len(l) >= n {
			time.Sleep(80 * time.Millisecond)
			b.r.mu.Lock()
			defer b.r.mu.Unlock()
			if len(b.r.evs) != n {
				b.Fatalf("%d eventos, quiero %d: %v", len(b.r.evs), n, b.r.evs)
			}
			return l
		}
		time.Sleep(20 * time.Millisecond)
	}
	b.Fatalf("no llegaron %d eventos: %v", n, b.r.evs)
	return nil
}

func (b *banco) salidas(n int) []map[string]any {
	b.Helper()
	for range 100 {
		b.t.mu.Lock()
		k := len(b.t.sale)
		b.t.mu.Unlock()
		if k >= n {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(150 * time.Millisecond)
	b.t.mu.Lock()
	defer b.t.mu.Unlock()
	if len(b.t.sale) != n {
		b.Fatalf("%d salidas, quiero %d: %v", len(b.t.sale), n, b.t.sale)
	}
	return b.t.sale
}

func (b *banco) zona(evs []nostr.Event, z string) (r []nostr.Event) {
	for _, e := range evs {
		if etiqueta(e, "g") == z {
			r = append(r, e)
		}
	}
	return r
}

func deNostr(z, nom, txt string, extra nostr.Tags) nostr.Event {
	return evento(nostr.Generate(), z, nom, txt, extra)
}

func TestIda(t *testing.T) {
	b := armar(t)
	b.wa(1, "Juan", "hola", "")
	e := b.zona(b.esperar(2), "6e")[0]
	if e.Content != "hola" || etiqueta(e, "n") != "🆆 Juan" || len(e.PubKey.Hex()) != 64 {
		t.Fatal(e)
	}
	b.wa(2, "Ana", "chau", fmt.Sprintf(`,"reply_to_message":{"message_id":1,%s,"text":"🆆 Juan: hola","entities":[{"type":"bold","offset":3,"length":4}]}`, matter))
	r := b.zona(b.esperar(4), "6e")[1]
	if r.Content != "> @🆆 Juan#"+e.PubKey.Hex()[60:]+": hola\nchau" || etiqueta(r, "e") != e.ID.Hex() || r.PubKey == e.PubKey {
		t.Fatal(r)
	}
	b.wa(3, "Juan", "otra", `,"reply_to_message":{"message_id":7,"from":{"id":1,"first_name":"x"}}`)
	r = b.zona(b.esperar(6), "6e")[2]
	if r.Content != "otra" || r.PubKey != e.PubKey {
		t.Fatal("clave fija o tema como cita", r)
	}
	b.tg(4, `"from":{"id":99,"is_bot":true,"first_name":"yo"},"text":"propio"`)
	b.t.mu.Lock()
	b.t.cola = append(b.t.cola, `{"update_id":900,"message":{"message_id":9,"date":1,"chat":{"id":-100},"text":"viejo"}}`,
		fmt.Sprintf(`{"update_id":901,"message":{"message_id":9,"message_thread_id":8,"is_topic_message":true,"date":%d,"chat":{"id":-100},"text":"otro tema"}}`, time.Now().Unix()))
	b.t.mu.Unlock()
	time.Sleep(300 * time.Millisecond)
	b.esperar(6)
}

func TestMedia(t *testing.T) {
	b := armar(t)
	b.tg(1, matter+`,"caption":"🆆 Juan:","caption_entities":[{"type":"bold","offset":3,"length":4}],"photo":[{"file_id":"a"}]`)
	e := b.zona(b.esperar(2), "6e")[0]
	if e.Content != "📷 https://files.evogb.win/abc.jpg" || etiqueta(e, "file-type") != "image/jpeg" || len(etiqueta(e, "x")) != 64 || etiqueta(e, "n") != "🆆 Juan" {
		t.Fatal(e)
	}
	for i := range 4 {
		c := ""
		if i == 0 {
			c = `,"caption":"fotos a.com b.com"`
		}
		b.tg(10+i, `"from":{"id":3,"first_name":"Leo"},"media_group_id":"g","photo":[{"file_id":"a"}]`+c)
	}
	e = b.zona(b.esperar(4), "6e")[1]
	if strings.Count(e.Content, "evogb") != 2 || !strings.HasSuffix(e.Content, "(+2 más)") || !strings.HasPrefix(e.Content, "fotos (enlace) (enlace)\n") || etiqueta(e, "x") != "" {
		t.Fatal(e)
	}
	b.tg(20, `"from":{"id":3,"first_name":"Leo"},"sticker":{"emoji":"😀"}`)
	if e = b.zona(b.esperar(6), "6e")[2]; e.Content != "🏷️ 😀" {
		t.Fatal(e)
	}
}

func TestFiltrosIda(t *testing.T) {
	b := armar(t, "--allow-links-to-nostr", "0", "--ignore-messages", "(?i)spam", "--ignore-authors", "Malo", "--max-message-length", "50", "--single-nickname", "Chat", "--send-files-to-nostr", "0")
	b.wa(1, "Juan", "mira https://a.b/c", "")
	b.wa(2, "Juan", "esto es SPAM", "")
	b.wa(3, "Malo", "hola", "")
	b.wa(4, "Juan", strings.Repeat("ñ", 200), "")
	e := b.zona(b.esperar(2), "6e")[0]
	if len([]rune(e.Content)) != 50 || !strings.HasPrefix(e.Content, "🆆 Juan: ñ") || etiqueta(e, "n") != "Chat" {
		t.Fatal(e)
	}
	b.tg(5, `"from":{"id":3,"first_name":"Leo"},"document":{"file_id":"a","file_name":"x.pdf"}`)
	if e = b.zona(b.esperar(4), "6e")[1]; e.Content != "Leo: \n📎 x.pdf" && e.Content != "Leo:\n📎 x.pdf" || b.t.sube != 0 {
		t.Fatalf("%q", e.Content)
	}
}

func TestVuelta(t *testing.T) {
	b := armar(t)
	b.wa(1, "Juan", "quien va?", "")
	o := b.zona(b.esperar(2), "6g")[0]
	n := deNostr("6g", "<b>Beto</b>", "> @🆆 Juan#"+o.PubKey.Hex()[60:]+": quien va?\nyo & vos", nil)
	b.r.entrar(n)
	s := b.salidas(1)[0]
	if s["text"] != "🅽 <b>&lt;b&gt;Beto&lt;/b&gt;#"+n.PubKey.Hex()[60:]+"</b>: yo &amp; vos" || s["message_thread_id"] != 7.0 || s["reply_parameters"].(map[string]any)["message_id"] != 1.0 {
		t.Fatal(s)
	}
	x := b.zona(b.esperar(4), "6e")[1]
	if !strings.HasSuffix(x.Content, "\nyo & vos") || etiqueta(x, "n") != "<b>Beto</b>" || etiqueta(x, "e") == "" {
		t.Fatal(x)
	}
	b.wa(2, "Ana", "bien", fmt.Sprintf(`,"reply_to_message":{"message_id":5001,"from":{"id":99,"is_bot":true},"text":"🅽 <b>Beto</b>#%s: yo & vos"}`, n.PubKey.Hex()[60:]))
	r := b.zona(b.esperar(6), "6g")
	if u := r[len(r)-1]; u.Content != "> @<b>Beto</b>#"+n.PubKey.Hex()[60:]+": <b>Beto</b>#"+n.PubKey.Hex()[60:]+": yo & vos\nbien" && !strings.HasSuffix(u.Content, ": yo & vos\nbien") || etiqueta(u, "e") != n.ID.Hex() {
		t.Fatalf("%q %v", u.Content, u.Tags)
	}
	for _, m := range []string{"[react:abcd1234:👍]", "https://x.com/a", "mira t.me/abc", "[FAVORITED]", "* A hugs B *", "\u202e  ", "cashuAabc", "bitchat1:zz"} {
		b.r.entrar(deNostr("6e", "z", m, nil))
	}
	b.r.entrar(n)
	malo := deNostr("6e", "z", "firma mala", nil)
	malo.Content = "cambiado"
	b.r.entrar(malo)
	b.salidas(1)
	b.r.entrar(deNostr("6e", "Eva", "📷 https://files.evogb.win/q.jpg", nostr.Tags{{"x", "00"}, {"file-type", "image/png"}}))
	if s = b.salidas(2)[1]; !strings.HasSuffix(s["text"].(string), "</b>: 📎 envió una imagen") {
		t.Fatal(s)
	}
	k := nostr.Generate()
	for i := range 12 {
		b.r.entrar(evento(k, "6e", "flood", fmt.Sprint("mensaje ", i), nil))
	}
	b.salidas(8)
}

func TestVueltaApagada(t *testing.T) {
	b := armar(t, "--bridge-1", "6e,6g < -100/7")
	b.r.entrar(deNostr("6e", "z", "hola", nil))
	b.salidas(0)
	b.esperar(1)
}

func TestTope(t *testing.T) {
	b := armar(t, "--link-geohashes", "0", "--max-per-minute-to-telegram", "5")
	for i := range 20 {
		b.r.entrar(deNostr("6e", fmt.Sprint("n", i), fmt.Sprint("texto ", i), nil))
	}
	b.salidas(5)
	b.esperar(20)
}

func TestSecretoYZonas(t *testing.T) {
	d := t.TempDir()
	c := &Conf{v: map[string]string{"DATA_DIR": d}}
	a, _ := secreto(c)
	b, _ := secreto(c)
	i, _ := os.Stat(d + "/secret.key")
	if string(a) != string(b) || len(a) < 32 || runtime.GOOS != "windows" && i.Mode().Perm() != 0o600 || clave(a, "x") != clave(b, "x") || clave(a, "x") == clave(a, "y") {
		t.Fatal("secreto")
	}
	if la, lo := centro("6e"); la != -25.3125 || lo != -61.875 {
		t.Fatal(la, lo)
	}
	r := cercanos("Relay URL,Latitude,Longitude\nlejos.a,48.8,2.3\nwss://cerca.b:443/,-25.3,-57.6\nno.str.cr,9.3,-83.6\n", "6e", 2)
	if len(r) != 2 || r[0] != "wss://cerca.b" || r[1] != "wss://no.str.cr" {
		t.Fatal(r)
	}
	if s := conEnlaces("😀 ver aca", []Ent{{"text_link", 3, 3, "https://a.b"}}); s != "😀 ver (https://a.b) aca" {
		t.Fatal(s)
	}
}

func TestSticker(t *testing.T) {
	b := armar(t)
	b.p.c.v["UPLOAD_SERVERS"] = b.p.t.url + "/roto," + b.p.t.url + "/bueno"
	b.tg(1, `"from":{"id":3,"first_name":"Leo"},"sticker":{"file_id":"a","emoji":"😀"}`)
	e := b.zona(b.esperar(2), "6e")[0]
	if !strings.HasPrefix(e.Content, "🏷️ 😀 "+b.p.t.url+"/bueno/"+etiqueta(e, "x")) || !strings.HasSuffix(e.Content, ".webp") || etiqueta(e, "file-type") != "image/webp" {
		t.Fatal(e)
	}
	b.tg(2, `"from":{"id":3,"first_name":"Leo"},"sticker":{"file_id":"a","emoji":"😀","is_animated":true}`)
	if e = b.zona(b.esperar(4), "6e")[1]; e.Content != "🏷️ 😀" {
		t.Fatal(e)
	}
	b.p.c.maxMedia = 3
	b.tg(3, `"from":{"id":3,"first_name":"Leo"},"photo":[{"file_id":"a"}]`)
	if e = b.zona(b.esperar(6), "6e")[2]; e.Content != "📷 foto.jpg" || b.t.sube != 1 {
		t.Fatal(e, b.t.sube)
	}
}

func TestMediaVuelta(t *testing.T) {
	png := "\x89PNG\r\n\x1a\n0000"
	n := 0
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.URL.Path == "/salta.png" {
			http.Redirect(w, r, "/a.png", 302)
			return
		}
		if r.URL.Path == "/a.html" {
			io.WriteString(w, "<html>")
			return
		}
		io.WriteString(w, png)
	}))
	defer s.Close()
	b := armar(t, "--send-files-to-telegram", "1", "--download-hosts", strings.TrimPrefix(s.URL, "https://"))
	b.p.t.h.Transport = s.Client().Transport
	b.r.entrar(deNostr("6e", "a", "mira "+s.URL+"/a.png", nil))
	x := b.zona(b.esperar(2), "6g")[0]
	if !strings.Contains(x.Content, "/a.png") {
		t.Fatal(x)
	}
	time.Sleep(200 * time.Millisecond)
	b.salidas(0)
	if b.t.foto != 1 || b.t.cual[0] != "sendPhoto" {
		t.Fatal(b.t.cual)
	}
	b.r.entrar(deNostr("6e", "b", s.URL+"/a.png", nostr.Tags{{"x", strings.Repeat("0", 64)}, {"file-type", "image/png"}}))
	b.r.entrar(deNostr("6e", "c", s.URL+"/salta.png", nil))
	b.r.entrar(deNostr("6e", "d", s.URL+"/a.html", nil))
	b.r.entrar(deNostr("6e", "e", "https://otro.com/a.png", nil))
	for _, m := range b.salidas(3) {
		if !strings.Contains(m["text"].(string), "📎 envió un") || strings.Contains(m["text"].(string), "http") {
			t.Fatal(m)
		}
	}
	if b.t.foto != 1 || n != 4 {
		t.Fatal(b.t.foto, n)
	}
}
