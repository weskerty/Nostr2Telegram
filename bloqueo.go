package main

import (
	"errors"
	"fmt"
	"html"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Bloq struct {
	chat     int64
	pub, nom string
}

func (p *Puente) leerBloqueos() error {
	p.rutaB = filepath.Join(p.c.S("DATA_DIR"), "blocked.txt")
	b, err := os.ReadFile(p.rutaB)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for l := range strings.Lines(string(b)) {
		var x Bloq
		if n, _ := fmt.Sscan(l, &x.chat, &x.pub); n == 2 {
			x.nom = strings.Join(strings.Fields(l)[2:], " ")
			p.bloqs = append(p.bloqs, x)
		}
	}
	return nil
}

func (p *Puente) guardarBloqueos() error {
	var b strings.Builder
	for _, x := range p.bloqs {
		fmt.Fprintf(&b, "%d %s %s\n", x.chat, x.pub, x.nom)
	}
	if err := os.WriteFile(p.rutaB+".tmp", []byte(b.String()), 0o600); err != nil {
		return err
	}
	return os.Rename(p.rutaB+".tmp", p.rutaB)
}

func (p *Puente) bloqueado(chat int64, pub, nom string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, x := range p.bloqs {
		if x.chat != chat || x.pub != pub && (x.pub != "?" || !strings.EqualFold(x.nom, nom)) {
			continue
		}
		if x.pub == "?" {
			p.bloqs[i].pub = pub
			if err := p.guardarBloqueos(); err != nil {
				log.Printf("Could not save the block list: %v", err)
			}
		}
		return true
	}
	return false
}

func (p *Puente) esAdmin(m *Msg) bool {
	if m.SChat != nil {
		return m.SChat.ID == m.Chat.ID
	}
	if m.From == nil || m.From.Bot {
		return false
	}
	var r struct {
		Status string `json:"status"`
	}
	if err := p.t.llamar("getChatMember", M{"chat_id": m.Chat.ID, "user_id": m.From.ID}, &r, 20*time.Second); err != nil {
		log.Printf("Could not check the admin: %v", err)
	}
	return r.Status == "creator" || r.Status == "administrator"
}

func (p *Puente) aQuien(u *Union, m *Msg, arg string) (pub, nom string) {
	q := m.Reply
	if q != nil && q.From != nil && q.From.ID == p.yo {
		if r := p.buscar(func(r *Reg) bool { return r.u == u && r.tg == q.ID && !p.mios[r.pub] }); r != nil {
			return r.pub, r.nombre + "#" + r.pub[60:]
		}
		id, _, _ := autor(q)
		arg = strings.TrimPrefix(strings.TrimPrefix(id, "b:"), p.c.S("NOSTR_LABEL"))
	}
	nom = strings.TrimPrefix(unaLinea(limpiar(arg)), "@")
	if !reSufijo.MatchString(nom) {
		return "", ""
	}
	if r := p.buscar(func(r *Reg) bool {
		return r.u.chat == u.chat && !p.mios[r.pub] && strings.EqualFold(r.nombre+"#"+r.pub[60:], nom)
	}); r != nil {
		return r.pub, nom
	}
	return "?", nom
}

func (p *Puente) mandato(m *Msg) bool {
	c, arg, _ := strings.Cut(strings.TrimSpace(m.Text), " ")
	c, bot, _ := strings.Cut(strings.ToLower(c), "@")
	if c != "/block" && c != "/unblock" || bot != "" && !strings.EqualFold(bot, p.user) {
		return false
	}
	tema := int64(0)
	if m.EnT {
		tema = m.Tema
	}
	i := slices.IndexFunc(p.c.uniones, func(u *Union) bool { return u.aTG && u.chat == m.Chat.ID && u.tema == tema })
	if i < 0 {
		return false
	}
	if !p.esAdmin(m) {
		return true
	}
	u := p.c.uniones[i]
	pub, nom := p.aQuien(u, m, arg)
	s := p.c.T("Reply to a message from a Nostr user with ", "Cita un mensaje de un usuario de Nostr con ") + c
	if nom != "" {
		s = p.c.T("🚫 Blocked: ", "🚫 Bloqueado: ") + nom
		if c == "/unblock" {
			s = p.c.T("✅ Unblocked: ", "✅ Desbloqueado: ") + nom
		}
		if err := p.bloquear(u.chat, pub, nom, c == "/block"); err != nil {
			log.Printf("Block list: %v", err)
			s = "Error: " + err.Error()
		}
	}
	if _, err := p.t.mandar(u, html.EscapeString(s), m.ID, "", "", nil); err != nil {
		log.Printf("Could not send to Telegram: %v", err)
	}
	return true
}

func (p *Puente) bloquear(chat int64, pub, nom string, si bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	n, viejos := len(p.bloqs), slices.Clone(p.bloqs)
	p.bloqs = slices.DeleteFunc(p.bloqs, func(x Bloq) bool {
		return x.chat == chat && (pub != "?" && x.pub == pub || (pub == "?" || x.pub == "?") && strings.EqualFold(x.nom, nom))
	})
	if si {
		if pub == "?" && n > len(p.bloqs) {
			p.bloqs = viejos
			return nil
		}
		p.bloqs = append(p.bloqs, Bloq{chat, pub, nom})
	} else if n == len(p.bloqs) {
		return errors.New(nom + p.c.T(" was not blocked", " no estaba bloqueado"))
	}
	if err := p.guardarBloqueos(); err != nil {
		return errors.New(p.c.T("the list could not be saved", "no se pudo guardar la lista"))
	}
	return nil
}
