package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fiatjaf.com/nostr"
)

type Arch struct {
	ID   string `json:"file_id"`
	Name string `json:"file_name"`
	Mime string `json:"mime_type"`
	Size int64  `json:"file_size"`
	anim bool
	fija *Arch
}

type Msg struct {
	ID   int64 `json:"message_id"`
	Tema int64 `json:"message_thread_id"`
	EnT  bool  `json:"is_topic_message"`
	Date int64 `json:"date"`
	Chat struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	} `json:"chat"`
	From *struct {
		ID    int64  `json:"id"`
		Bot   bool   `json:"is_bot"`
		First string `json:"first_name"`
	} `json:"from"`
	SChat *struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	} `json:"sender_chat"`
	Text    string `json:"text"`
	Ents    []Ent  `json:"entities"`
	Caption string `json:"caption"`
	CEnts   []Ent  `json:"caption_entities"`
	Reply   *Msg   `json:"reply_to_message"`
	Quote   *struct {
		Text string `json:"text"`
	} `json:"quote"`
	Grupo     string `json:"media_group_id"`
	Photo     []Arch `json:"photo"`
	Video     *Arch  `json:"video"`
	VideoNote *Arch  `json:"video_note"`
	Animation *Arch  `json:"animation"`
	Voice     *Arch  `json:"voice"`
	Audio     *Arch  `json:"audio"`
	Document  *Arch  `json:"document"`
	Sticker   *struct {
		Arch
		Emoji string `json:"emoji"`
		Anim  bool   `json:"is_animated"`
		Video bool   `json:"is_video"`
		Mini  *Arch  `json:"thumbnail"`
	} `json:"sticker"`
}

func (m *Msg) archivo() (*Arch, string) {
	def := func(a *Arch, n, t string) *Arch {
		b := *a
		if b.Name == "" {
			b.Name = n
		}
		if b.Mime == "" {
			b.Mime = t
		}
		return &b
	}
	if k := m.Sticker; k != nil {
		a, n, t := &k.Arch, "sticker.webp", "image/webp"
		if k.Anim {
			b := k.Arch
			b.Name, b.Mime, b.fija, b.anim = "sticker.webp", "image/webp", k.Mini, true
			return &b, strings.TrimSpace("🏷️ " + k.Emoji)
		} else if k.Video {
			n, t = "sticker.webm", "video/webm"
		}
		if a == nil || a.ID == "" {
			return nil, ""
		}
		return def(a, n, t), strings.TrimSpace("🏷️ " + k.Emoji)
	}
	switch {
	case len(m.Photo) > 0:
		return def(&m.Photo[len(m.Photo)-1], "foto.jpg", "image/jpeg"), "📷"
	case m.Animation != nil:
		return def(m.Animation, "gif.mp4", "video/mp4"), "🎞️"
	case m.Video != nil:
		return def(m.Video, "video.mp4", "video/mp4"), "🎬"
	case m.VideoNote != nil:
		return def(m.VideoNote, "video.mp4", "video/mp4"), "🎬"
	case m.Voice != nil:
		return def(m.Voice, "voz.ogg", "audio/ogg"), "🎤"
	case m.Audio != nil:
		return def(m.Audio, "audio.mp3", "audio/mpeg"), "🎵"
	case m.Document != nil:
		return def(m.Document, "archivo", "application/octet-stream"), "📎"
	}
	return nil, ""
}

type TG struct {
	url, token string
	h          *http.Client
}

type errTG struct {
	Code   int
	Desc   string
	Espera int
}

func (e *errTG) Error() string { return fmt.Sprintf("Telegram %d: %s", e.Code, e.Desc) }

func sinURL(err error) error {
	if u, ok := errors.AsType[*url.Error](err); ok {
		return u.Err
	}
	return err
}

func (t *TG) pedir(ctx context.Context, metodo, tipo string, cuerpo io.Reader, n int64, r any) error {
	q, err := http.NewRequestWithContext(ctx, "POST", t.url+"/bot"+t.token+"/"+metodo, cuerpo)
	if err != nil {
		return errors.New("invalid TELEGRAM_API_URL or TELEGRAM_BOT_TOKEN")
	}
	q.ContentLength = n
	q.Header.Set("Content-Type", tipo)
	p, err := t.h.Do(q)
	if err != nil {
		return sinURL(err)
	}
	defer p.Body.Close()
	var j struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Code   int             `json:"error_code"`
		Desc   string          `json:"description"`
		Par    struct {
			Espera int `json:"retry_after"`
		} `json:"parameters"`
	}
	if err = json.NewDecoder(p.Body).Decode(&j); err != nil {
		return fmt.Errorf("Telegram HTTP %d", p.StatusCode)
	}
	if !j.OK {
		return &errTG{j.Code, j.Desc, j.Par.Espera}
	}
	return json.Unmarshal(j.Result, r)
}

func (t *TG) llamar(metodo string, d any, r any, plazo time.Duration) error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	ctx, fin := context.WithTimeout(context.Background(), plazo)
	defer fin()
	return t.pedir(ctx, metodo, "application/json", bytes.NewReader(b), int64(len(b)), r)
}

type M map[string]any

func (t *TG) nuevos(desde int64, espera int) (ms []*Msg, sig int64, err error) {
	var us []struct {
		ID  int64 `json:"update_id"`
		Msg *Msg  `json:"message"`
	}
	err = t.llamar("getUpdates", M{"offset": desde, "timeout": espera, "allowed_updates": []string{"message"}}, &us, time.Duration(espera+15)*time.Second)
	for _, u := range us {
		desde = u.ID + 1
		if u.Msg != nil {
			ms = append(ms, u.Msg)
		}
	}
	return ms, desde, err
}

func (t *TG) bajar(a *Arch, tope int64) ([]byte, error) {
	if a.Size > tope {
		return nil, errors.New("file too big")
	}
	var f struct {
		Path string `json:"file_path"`
	}
	if err := t.llamar("getFile", M{"file_id": a.ID}, &f, 30*time.Second); err != nil {
		return nil, err
	}
	return bajar(t.h, t.url+"/file/bot"+t.token+"/"+f.Path, tope)
}

func bajar(h *http.Client, u string, tope int64) ([]byte, error) {
	ctx, fin := context.WithTimeout(context.Background(), time.Minute)
	defer fin()
	q, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.New("invalid address")
	}
	p, err := h.Do(q)
	if err != nil {
		return nil, sinURL(err)
	}
	defer p.Body.Close()
	if p.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", p.StatusCode)
	}
	if p.ContentLength > tope {
		return nil, errors.New("file too big")
	}
	var b bytes.Buffer
	if p.ContentLength > 0 {
		b.Grow(int(p.ContentLength) + bytes.MinRead)
	}
	if _, err = b.ReadFrom(io.LimitReader(p.Body, tope+1)); err == nil && int64(b.Len()) > tope {
		err = errors.New("file too big")
	}
	return b.Bytes(), err
}

func (t *TG) mandar(u *Union, html string, resp int64, tipo, arch string, datos []byte) (int64, error) {
	d := M{"chat_id": u.chat}
	if u.tema != 0 {
		d["message_thread_id"] = u.tema
	}
	if resp != 0 {
		d["reply_parameters"] = M{"message_id": resp, "allow_sending_without_reply": true}
	}
	d["parse_mode"] = "HTML"
	var r Msg
	if datos == nil {
		d["text"], d["link_preview_options"] = html, M{"is_disabled": true}
		err := t.llamar("sendMessage", d, &r, 30*time.Second)
		return r.ID, err
	}
	d["caption"] = html
	cs := map[string]string{}
	for k, v := range d {
		x, ok := v.(string)
		if !ok {
			j, err := json.Marshal(v)
			if err != nil {
				return 0, err
			}
			x = string(j)
		}
		cs[k] = x
	}
	b, n, ct, err := forma(cs, tipo, arch, datos)
	if err != nil {
		return 0, err
	}
	ctx, fin := context.WithTimeout(context.Background(), 2*time.Minute)
	defer fin()
	err = t.pedir(ctx, "send"+strings.ToUpper(tipo[:1])+tipo[1:], ct, b, n, &r)
	return r.ID, err
}

func forma(cs map[string]string, campo, arch string, datos []byte) (io.Reader, int64, string, error) {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for k, v := range cs {
		if err := w.WriteField(k, v); err != nil {
			return nil, 0, "", err
		}
	}
	if _, err := w.CreateFormFile(campo, arch); err != nil {
		return nil, 0, "", err
	}
	n := b.Len()
	if err := w.Close(); err != nil {
		return nil, 0, "", err
	}
	t := b.Bytes()
	return io.MultiReader(bytes.NewReader(t[:n]), bytes.NewReader(datos), bytes.NewReader(t[n:])), int64(len(t) + len(datos)), w.FormDataContentType(), nil
}

func subirEvogb(h *http.Client, base, arch string, datos []byte, dias int) (string, error) {
	b, n, ct, err := forma(map[string]string{"expireValue": strconv.Itoa(dias), "expireUnit": "day"}, "file", arch, datos)
	if err != nil {
		return "", err
	}
	var j struct {
		OK  bool   `json:"success"`
		URL string `json:"url"`
	}
	if err = poner(h, "POST", base, b, n, http.Header{"Content-Type": {ct}}, &j); err == nil && (!j.OK || !strings.HasPrefix(j.URL, "https://")) {
		err = errors.New("upload rejected")
	}
	return j.URL, err
}

func subirBlossom(h *http.Client, base, x, ext, mime string, datos []byte, k nostr.SecretKey) (string, error) {
	ev := nostr.Event{Kind: 24242, CreatedAt: nostr.Now(), Content: "Upload",
		Tags: nostr.Tags{{"t", "upload"}, {"x", x}, {"expiration", strconv.FormatInt(time.Now().Unix()+600, 10)}}}
	if err := ev.Sign(k); err != nil {
		return "", err
	}
	a, err := json.Marshal(ev)
	if err != nil {
		return "", err
	}
	base = strings.TrimRight(base, "/")
	var j struct {
		Sha string `json:"sha256"`
	}
	err = poner(h, "PUT", base+"/upload", bytes.NewReader(datos), int64(len(datos)), http.Header{
		"Content-Type": {mime}, "X-Sha-256": {x}, "Authorization": {"Nostr " + base64.StdEncoding.EncodeToString(a)}}, &j)
	if err == nil && j.Sha != x {
		err = errors.New("the server changed the file")
	}
	return base + "/" + x + ext, err
}

func poner(h *http.Client, metodo, u string, b io.Reader, n int64, cab http.Header, r any) error {
	ctx, fin := context.WithTimeout(context.Background(), 90*time.Second)
	defer fin()
	q, err := http.NewRequestWithContext(ctx, metodo, u, b)
	if err != nil {
		return err
	}
	q.ContentLength, q.Header = n, cab
	p, err := h.Do(q)
	if err != nil {
		return err
	}
	defer p.Body.Close()
	if p.StatusCode/100 != 2 {
		return fmt.Errorf("HTTP %d %s", p.StatusCode, p.Header.Get("X-Reason"))
	}
	return json.NewDecoder(io.LimitReader(p.Body, 1<<16)).Decode(r)
}
