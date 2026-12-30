package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"log"
	"mime"
	"net/http"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"fiatjaf.com/nostr"
)

const (
	maxReg    = 1000
	maxVistos = 5000
)

var (
	reSha   = regexp.MustCompile(`[0-9a-f]{64}`)
	reLetra = regexp.MustCompile(`[\pL\pN]`)
)

type Reg struct {
	nombre, pub, texto string
	tg                 int64
	u                  *Union
	ev                 map[string]string
}

type Cubo struct {
	n  float64
	en time.Time
}

func (b *Cubo) pasa(tope, porSeg float64, ya time.Time) bool {
	if b.en.IsZero() {
		b.n = tope
	} else {
		b.n = min(tope, b.n+ya.Sub(b.en).Seconds()*porSeg)
	}
	b.en = ya
	if b.n < 1 {
		return false
	}
	b.n--
	return true
}

type Puente struct {
	c      *Conf
	t      *TG
	pool   *nostr.Pool
	rel    map[string][]string
	sec    []byte
	yo     int64
	mu     sync.Mutex
	regs   []*Reg
	mios   map[string]bool
	vistos map[string]bool
	orden  []string
	cubos  map[string]*Cubo
	total  map[int64]*Cubo
	user   string
	bloqs  []Bloq
	rutaB  string
	enviar sync.WaitGroup
}

func nuevoPuente(c *Conf) (*Puente, error) {
	p := &Puente{c: c, pool: nostr.NewPool(), mios: map[string]bool{}, vistos: map[string]bool{}, cubos: map[string]*Cubo{}, total: map[int64]*Cubo{}}
	p.t = &TG{strings.TrimRight(c.S("TELEGRAM_API_URL"), "/"), c.S("TELEGRAM_BOT_TOKEN"), &http.Client{}}
	p.pool.StartPenaltyBox()
	var err error
	if p.sec, err = secreto(c); err != nil {
		return nil, err
	}
	if p.rel, err = relaysDe(c); err != nil {
		return nil, err
	}
	if err = p.leerBloqueos(); err != nil {
		return nil, err
	}
	for i := 0; ; i++ {
		var yo struct {
			ID   int64  `json:"id"`
			User string `json:"username"`
			Lee  bool   `json:"can_read_all_group_messages"`
		}
		err = p.t.llamar("getMe", M{}, &yo, 20*time.Second)
		if err == nil {
			p.yo, p.user = yo.ID, yo.User
			log.Printf("Bot @%s", yo.User)
			for _, u := range c.uniones {
				log.Printf("%s: %s", u.cual, c.S(u.cual))
			}
			if !yo.Lee {
				log.Print("Warning: Group Privacy is on; unless the bot is an admin it cannot see the messages")
			}
			break
		}
		if e, ok := errors.AsType[*errTG](err); ok && (e.Code == 401 || e.Code == 404) {
			return nil, errors.New("Telegram rejected TELEGRAM_BOT_TOKEN")
		}
		log.Printf("Telegram error: %v", err)
		time.Sleep(min(time.Duration(i+1)*5*time.Second, time.Minute))
	}
	for z, r := range p.rel {
		log.Printf("Geohash %s: %s", z, strings.Join(r, " "))
	}
	return p, nil
}

func (p *Puente) correr() {
	p.escucharTodo()
	p.leerTG(nil)
}

func (p *Puente) leerTG(parar <-chan struct{}) {
	var sig int64
	var alb []*Msg
	soltar := func() {
		if len(alb) > 0 {
			p.aNostr(alb)
			alb = nil
		}
	}
	for {
		select {
		case <-parar:
			return
		default:
		}
		espera := 50
		if len(alb) > 0 {
			espera = 2
		}
		ms, s, err := p.t.nuevos(sig, espera)
		if err != nil {
			log.Printf("Telegram error: %v", err)
			d := 5 * time.Second
			if e, ok := errors.AsType[*errTG](err); ok && e.Espera > 0 {
				d = time.Duration(e.Espera) * time.Second
			}
			time.Sleep(d)
			continue
		}
		sig = s
		if len(ms) == 0 {
			soltar()
		}
		for _, m := range ms {
			if p.mandato(m) || !p.sirve(m) {
				continue
			}
			if len(alb) > 0 && alb[0].Grupo != m.Grupo {
				soltar()
			}
			if m.Grupo != "" {
				alb = append(alb, m)
			} else {
				p.aNostr([]*Msg{m})
			}
		}
	}
}

func (p *Puente) escucharTodo() {
	for _, u := range p.c.uniones {
		if u.aTG {
			for _, z := range u.zonas {
				go p.escuchar(u, z)
			}
		}
	}
}

func (p *Puente) union(m *Msg) *Union {
	tema := int64(0)
	if m.EnT {
		tema = m.Tema
	}
	for _, u := range p.c.uniones {
		if u.aNostr && m.Chat.ID == u.chat && tema == u.tema {
			return u
		}
	}
	return nil
}

func (p *Puente) sirve(m *Msg) bool {
	return p.union(m) != nil && (m.From == nil || m.From.ID != p.yo) &&
		time.Since(time.Unix(m.Date, 0)) < time.Duration(p.c.N("SKIP_OLDER_THAN_MINUTES"))*time.Minute
}

func autor(m *Msg) (id, nom, txt string) {
	s, es := m.Text, m.Ents
	if s == "" {
		s, es = m.Caption, m.CEnts
	}
	if m.SChat != nil {
		return "c:" + strconv.FormatInt(m.SChat.ID, 10), nombre(m.SChat.Title), limpiar(conEnlaces(s, es))
	}
	if m.From == nil {
		return "anon", "anon", limpiar(conEnlaces(s, es))
	}
	if m.From.Bot {
		if n, t, ok := separarAutor(s, es); ok {
			return "b:" + unaLinea(limpiar(n)), nombre(n), limpiar(t)
		}
	}
	return "t:" + strconv.FormatInt(m.From.ID, 10), nombre(m.From.First), limpiar(conEnlaces(s, es))
}

func (p *Puente) clave(id string) (nostr.SecretKey, string) {
	k := clave(p.sec, id)
	pub := k.Public().Hex()
	p.mu.Lock()
	p.mios[pub] = true
	p.mu.Unlock()
	return k, pub
}

func (p *Puente) buscar(f func(*Reg) bool) *Reg {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, r := range slices.Backward(p.regs) {
		if f(r) {
			return r
		}
	}
	return nil
}

func (p *Puente) anotar(r *Reg) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.regs = append(p.regs, r); len(p.regs) > maxReg {
		p.regs = slices.Delete(p.regs, 0, len(p.regs)-maxReg)
	}
}

func resumen(m *Msg, txt string) string {
	if txt != "" {
		return txt
	}
	if m.Sticker != nil {
		return "🏷️ " + m.Sticker.Emoji
	}
	if a, ico := m.archivo(); a != nil {
		return ico + " " + a.Name
	}
	return ""
}

func (p *Puente) citado(u *Union, m *Msg) (nom, frag string, r *Reg) {
	q := m.Reply
	if q == nil || m.EnT && q.ID == m.Tema {
		return "", "", nil
	}
	id, nom, txt := autor(q)
	frag = resumen(q, txt)
	if m.Quote != nil && m.Quote.Text != "" {
		frag = limpiar(m.Quote.Text)
	}
	if r = p.buscar(func(r *Reg) bool { return r.u == u && r.tg == q.ID }); r != nil {
		return r.nombre + "#" + r.pub[60:], frag, r
	}
	switch {
	case p.c.S("SINGLE_NICKNAME") != "":
		_, pub := p.clave("n:" + p.c.S("SINGLE_NICKNAME"))
		return nombre(p.c.S("SINGLE_NICKNAME")) + "#" + pub[60:], frag, nil
	case q.From != nil && q.From.ID == p.yo:
		return strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(id, "b:"), p.c.S("NOSTR_LABEL"))), frag, nil
	}
	_, pub := p.clave(id)
	return nom + "#" + pub[60:], frag, nil
}

func (p *Puente) ignorado(nom, txt string) bool {
	return p.c.ignorar != nil && p.c.ignorar.MatchString(txt) || p.c.ignorarNombs != nil && p.c.ignorarNombs.MatchString(nom)
}

func (p *Puente) aNostr(ms []*Msg) {
	m := ms[0]
	u := p.union(m)
	id, nom, txt := autor(m)
	for _, x := range ms[1:] {
		if _, _, t := autor(x); txt == "" && t != "" {
			txt = t
		}
	}
	if p.ignorado(nom, txt) || !p.c.B("ALLOW_LINKS_TO_NOSTR") && hayEnlace(txt) {
		return
	}
	if n := p.c.S("SINGLE_NICKNAME"); n != "" {
		id = "n:" + n
	}
	var arch []string
	var tags nostr.Tags
	k, pub := p.clave(id)
	hay := false
	for i, x := range ms {
		a, ico := x.archivo()
		if a == nil && x.Sticker == nil {
			continue
		}
		hay = true
		if a == nil {
			arch = append(arch, "🏷️ "+x.Sticker.Emoji)
			continue
		}
		if txt == limpiar(a.Name) {
			txt = ""
		}
		if i > 1 {
			arch = append(arch, fmt.Sprintf(p.c.T("(+%d more)", "(+%d más)"), len(ms)-2))
			break
		}
		s := ico
		if x.Sticker == nil {
			s += " " + nombreArch(a.Name)
		}
		if l, t := p.alojar(a, k); l != "" {
			s = ico + " " + l
			if len(ms) == 1 && txt == "" {
				tags = t
			}
		}
		arch = append(arch, s)
	}
	if txt == "" && !hay {
		return
	}
	if n := p.c.S("SINGLE_NICKNAME"); n != "" {
		if txt = nom + ": " + txt; hay {
			tags = nil
		}
		nom = nombre(n)
	}
	pie := strings.Join(arch, "\n")
	cn, cf, cr := p.citado(u, m)
	cab := citar(cn, dejarEnlaces(cf, 0, p.c.T("(link)", "(enlace)")), "")
	txt = dejarEnlaces(txt, 2-len(reEnlace.FindAllString(pie, -1)), p.c.T("(link)", "(enlace)"))
	txt = cortar(txt, max(p.c.maxTexto-len([]rune(cab))-len([]rune(pie)), 20))
	cuerpo := strings.TrimSpace(txt + "\n" + pie)
	r := &Reg{nombre: nom, texto: cuerpo, tg: m.ID, u: u, ev: map[string]string{}}
	r.pub = pub
	evs := map[string]nostr.Event{}
	for _, z := range u.zonas {
		t := slices.Clone(tags)
		if cr != nil && cr.ev[z] != "" {
			t = append(t, nostr.Tag{"e", cr.ev[z]})
		}
		ev := evento(k, z, nom, cab+cuerpo, t)
		r.ev[z], evs[z] = ev.ID.Hex(), ev
	}
	p.anotar(r)
	for z, ev := range evs {
		p.enviar.Go(func() { publicar(p.pool, p.rel[z], ev) })
	}
}

func evento(k nostr.SecretKey, z, nom, txt string, extra nostr.Tags) nostr.Event {
	ya := time.Now()
	ev := nostr.Event{Kind: 20000, CreatedAt: nostr.Timestamp(ya.Unix()), Content: txt,
		Tags: append(nostr.Tags{{"g", z}, {"n", nom}, {"t", "teleport"}, {"ms", strconv.Itoa(ya.Nanosecond() / 1e6)}}, extra...)}
	if err := ev.Sign(k); err != nil {
		log.Printf("Signing error: %v", err)
	}
	return ev
}

func nombreArch(s string) string {
	return cortar(strings.NewReplacer("/", "_", "\\", "_", "\n", " ").Replace(limpiar(s)), 60)
}

func (p *Puente) alojar(a *Arch, k nostr.SecretKey) (string, nostr.Tags) {
	if !p.c.B("SEND_FILES_TO_NOSTR") {
		return "", nil
	}
	b, err := p.t.bajar(a, p.c.maxMedia)
	if err != nil {
		log.Printf("Download error: %v", err)
		return "", nil
	}
	if a.anim {
		var w []byte
		err := errors.New("off")
		if p.c.B("ANIMATED_STICKERS") {
			w, err = animar(b)
		}
		if err != nil {
			if p.c.B("ANIMATED_STICKERS") {
				log.Printf("Animated sticker: %v", err)
			}
			if a.fija == nil || a.fija.ID == "" {
				return "", nil
			}
			if w, err = p.t.bajar(a.fija, p.c.maxMedia); err != nil {
				log.Printf("Download error: %v", err)
				return "", nil
			}
		}
		b = w
	}
	h := sha256.Sum256(b)
	x, ext := hex.EncodeToString(h[:]), path.Ext(nombreArch(a.Name))
	for _, s := range lista(p.c.S("UPLOAD_SERVERS")) {
		var u string
		if strings.HasSuffix(s, "/api/upload") {
			u, err = subirEvogb(p.t.h, s, x[:12]+ext, b, p.c.N("FILE_EXPIRE_DAYS"))
		} else {
			u, err = subirBlossom(p.t.h, s, x, ext, a.Mime, b, k)
		}
		if err == nil {
			log.Printf("File uploaded: %s, %d KB", a.Mime, len(b)>>10)
			return u, nostr.Tags{{"x", x}, {"file-type", a.Mime}, {"size", strconv.Itoa(len(b))}, {"name", nombreArch(a.Name)}}
		}
		log.Printf("Upload error %s: %v", s, err)
	}
	return "", nil
}

func (p *Puente) escuchar(u *Union, z string) {
	f := nostr.Filter{Kinds: []nostr.Kind{20000}, Tags: nostr.TagMap{"g": {z}}, Since: nostr.Now()}
	for {
		for e := range p.pool.SubscribeMany(context.Background(), slices.Clone(p.rel[z]), f, nostr.SubscriptionOptions{}) {
			p.aTG(u, z, e.Event)
		}
		time.Sleep(10 * time.Second)
		f.Since = nostr.Now()
	}
}

func etiqueta(ev nostr.Event, k string) string {
	if t := ev.Tags.Find(k); len(t) > 1 {
		return t[1]
	}
	return ""
}

func (p *Puente) admitir(chat int64, ev nostr.Event) bool {
	id, pub, ya := ev.ID.Hex(), ev.PubKey.Hex(), time.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.vistos[id] || p.mios[pub] {
		return false
	}
	p.vistos[id] = true
	if p.orden = append(p.orden, id); len(p.orden) > maxVistos {
		delete(p.vistos, p.orden[0])
		p.orden = p.orden[1:]
	}
	if len(p.cubos) > 2000 {
		clear(p.cubos)
	}
	if p.cubos[pub] == nil {
		p.cubos[pub] = &Cubo{}
	}
	if p.total[chat] == nil {
		p.total[chat] = &Cubo{}
	}
	n := float64(p.c.N("MAX_PER_MINUTE_TO_TELEGRAM"))
	return p.cubos[pub].pasa(6, 0.1, ya) && p.total[chat].pasa(n, n/60, ya)
}

func (p *Puente) aTG(u *Union, z string, ev nostr.Event) {
	d := time.Since(ev.CreatedAt.Time())
	txt := limpiar(ev.Content)
	nom := nombre(etiqueta(ev, "n"))
	if !p.c.B("ALLOW_LINKS_TO_TELEGRAM") && hayEnlace(nom) {
		nom = nombre(strings.NewReplacer("://", " ", ".", " ").Replace(nom))
	}
	link := p.c.media.FindString(txt)
	esArch := link != "" || etiqueta(ev, "x") != "" && etiqueta(ev, "file-type") != ""
	if ev.Kind != 20000 || etiqueta(ev, "g") != z || d > 10*time.Minute || d < -10*time.Minute || txt == "" ||
		reRaro.MatchString(txt) || p.ignorado(nom, txt) || !p.c.B("ALLOW_LINKS_TO_TELEGRAM") && !esArch && hayEnlace(txt) ||
		p.bloqueado(u.chat, ev.PubKey.Hex(), nom+"#"+ev.PubKey.Hex()[60:]) || !p.admitir(u.chat, ev) {
		return
	}
	id, pub := ev.ID.Hex(), ev.PubKey.Hex()
	cuerpo, cita := txt, ""
	var resp *Reg
	if m := reCita.FindStringSubmatch(txt); m != nil {
		cuerpo = m[3]
		if resp = p.original(u, m[1], m[2]); resp == nil || resp.tg == 0 {
			if !p.c.B("ALLOW_LINKS_TO_TELEGRAM") {
				m[1], m[2] = sinEnlaces(m[1]), sinEnlaces(m[2])
			}
			cita = "↪ " + cortar(reSufijo.ReplaceAllString(m[1], ""), 24) + ": " + cortar(m[2], 80) + "\n"
		}
	}
	if e := etiqueta(ev, "e"); e != "" {
		if r := p.buscar(func(r *Reg) bool { return r.u == u && slices.Contains(valores(r.ev), e) }); r != nil && r.tg != 0 {
			resp, cita = r, ""
		}
	}
	var datos []byte
	tipo, na, aviso := "", "", ""
	if esArch {
		tipo, na, datos = p.traer(ev, link)
		mt := etiqueta(ev, "file-type")
		if mt == "" {
			mt = mime.TypeByExtension(path.Ext(link))
		}
		mt, _, _ = strings.Cut(mt, "/")
		if aviso = map[string]string{"image": p.c.T("📎 sent an image", "📎 envió una imagen"), "video": p.c.T("📎 sent a video", "📎 envió un video"), "audio": p.c.T("📎 sent an audio", "📎 envió un audio")}[mt]; aviso == "" {
			aviso = p.c.T("📎 sent a file", "📎 envió un archivo")
		}
		if cuerpo = strings.TrimSpace(sinEnlaces(cuerpo)); !reLetra.MatchString(cuerpo) {
			cuerpo = ""
		}
	}
	cuerpo = cortar(cuerpo, min(p.c.maxTexto, 3000))
	if datos != nil {
		cuerpo = cortar(cuerpo, 800)
	}
	r := &Reg{nombre: nom, pub: pub, texto: strings.TrimSpace(aviso + " " + cuerpo), u: u, ev: map[string]string{z: id}}
	if p.c.B("LINK_GEOHASHES") {
		k, _ := p.clave("x:" + pub)
		for _, o := range u.zonas {
			if o == z {
				continue
			}
			var t nostr.Tags
			if resp != nil && resp.ev[o] != "" {
				t = nostr.Tags{{"e", resp.ev[o]}}
			}
			c := cortar(txt, p.c.maxTexto)
			if link != "" {
				for _, n := range []string{"x", "file-type", "size", "name"} {
					if v := etiqueta(ev, n); v != "" {
						t = append(t, nostr.Tag{n, cortar(limpiar(v), 100)})
					}
				}
			} else if esArch {
				c = r.texto
			}
			x := evento(k, o, nom, c, t)
			r.ev[o] = x.ID.Hex()
			p.enviar.Go(func() { publicar(p.pool, p.rel[o], x) })
		}
	}
	h := html.EscapeString
	pre := strings.TrimSpace(p.c.S("NOSTR_LABEL") + " <b>" + h(nom+"#"+pub[60:]) + "</b>: ")
	var a int64
	if resp != nil {
		a = resp.tg
	}
	var err error
	for range 3 {
		s := cuerpo
		if datos == nil {
			s = strings.TrimSpace(aviso + "\n" + cuerpo)
		}
		if r.tg, err = p.t.mandar(u, pre+" "+h(cita+s), a, tipo, na, datos); err == nil {
			break
		}
		e, ok := errors.AsType[*errTG](err)
		if datos != nil && (!ok || e.Espera == 0) {
			log.Printf("Could not send the file to Telegram: %v", err)
			datos = nil
			continue
		}
		if !ok || e.Espera == 0 || e.Espera > 60 {
			break
		}
		time.Sleep(time.Duration(e.Espera) * time.Second)
	}
	if err != nil {
		log.Printf("Could not send to Telegram: %v", err)
	}
	p.anotar(r)
}

func valores(m map[string]string) (r []string) {
	for _, v := range m {
		r = append(r, v)
	}
	return r
}

func (p *Puente) original(u *Union, quien, frag string) *Reg {
	frag = strings.ToLower(strings.TrimSuffix(unaLinea(frag), "…"))
	suf := ""
	if reSufijo.MatchString(quien) {
		suf, quien = strings.ToLower(quien[len(quien)-4:]), quien[:len(quien)-5]
	}
	return p.buscar(func(r *Reg) bool {
		return r.u == u && strings.EqualFold(r.nombre, unaLinea(quien)) && (suf == "" || strings.HasSuffix(r.pub, suf)) && strings.Contains(strings.ToLower(unaLinea(r.texto)), frag)
	})
}

func (p *Puente) traer(ev nostr.Event, u string) (tipo, nom string, b []byte) {
	if !p.c.B("SEND_FILES_TO_TELEGRAM") || u == "" {
		return "", "", nil
	}
	h := &http.Client{Transport: p.t.h.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect") }}
	b, err := bajar(h, u, p.c.maxMedia)
	if err != nil {
		log.Printf("Nostr download error: %v", err)
		return "", "", nil
	}
	x := etiqueta(ev, "x")
	if x == "" {
		x = reSha.FindString(u)
	}
	if s := sha256.Sum256(b); x != "" && hex.EncodeToString(s[:]) != x {
		log.Print("Nostr download error: not the announced file")
		return "", "", nil
	}
	switch http.DetectContentType(b) {
	case "image/jpeg", "image/png", "image/webp":
		if len(b) > 10<<20 {
			return "document", "imagen" + path.Ext(u), b
		}
		return "photo", "foto.jpg", b
	case "image/gif":
		return "animation", "gif.gif", b
	case "video/mp4":
		return "video", "video.mp4", b
	case "video/webm":
		return "document", "video.webm", b
	case "audio/mpeg":
		return "audio", "audio.mp3", b
	case "application/ogg":
		return "audio", "audio.ogg", b
	}
	return "", "", nil
}
