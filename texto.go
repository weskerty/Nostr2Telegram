package main

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"

	"golang.org/x/net/publicsuffix"
)

var (
	reEnlace  = regexp.MustCompile(`(?i)https?://[^\s<>]+|www\.[^\s<>]+|\b[a-z0-9\-]+(?:\.[a-z0-9\-]+)*\.(?:com|net|org|io|me|gg|app|xyz|info|top|site|online|shop|link|live|tv|co|ru|cn|py|ar|br|bo|es|ly)\b(?:/[^\s<>]*)?`)
	reDominio = regexp.MustCompile(`(?i)[a-z][a-z0-9+.\-]*://[^\s<>]+|[\pL\pN\-]+(?:\.[\pL\pN\-]+)+(?:[/:?#][^\s<>]*)?`)
	reCita    = regexp.MustCompile(`^> @([^\n]+?): ([^\n]*\S[^\n]*)\n\s*(\S[\s\S]*)$`)
	reRaro    = regexp.MustCompile(`(?i)^\s*(\[react:|\[(un)?favorited\]|verify:|bitchat1:|\[bitchat-media:|cashu[ab]|cashu:|lightning:|lnbc|creq|nostr:|v2:)|^\* .+ \*$`)
	reBot     = regexp.MustCompile(`^((?:\S{1,8} )?[^\n:]{1,40}): `)
	reSufijo  = regexp.MustCompile(`#[0-9a-fA-F]{4}$`)
)

func limpiar(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case r < 32, r >= 0x7f && r < 0xa0, r == 0x61c, r == 0x200b, r == 0x200e, r == 0x200f, r >= 0x202a && r <= 0x202e, r >= 0x2060 && r <= 0x206f, r == 0xfeff, r >= 0xe0000 && r < 0xe0100:
			return -1
		}
		return r
	}, s))
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:max(n-1, 0)])) + "…"
	}
	return s
}

func unaLinea(s string) string { return strings.Join(strings.Fields(s), " ") }

func nombre(s string) string {
	s = strings.ReplaceAll(unaLinea(limpiar(s)), ": ", " ")
	if s = cortar(strings.TrimSpace(s), 24); s == "" {
		return "anon"
	}
	return s
}

func citar(n, fragmento, s string) string {
	if fragmento = cortar(unaLinea(fragmento), 60); fragmento == "" {
		return s
	}
	return "> @" + n + ": " + fragmento + "\n" + s
}

func dejarEnlaces(s string, n int, otro string) string {
	return reEnlace.ReplaceAllStringFunc(s, func(e string) string {
		if n--; n >= 0 {
			return e
		}
		return otro
	})
}

func sinEnlaces(s string) string {
	return reDominio.ReplaceAllStringFunc(s, func(e string) string {
		if !strings.Contains(e, "://") {
			d, _, _ := strings.Cut(strings.ToLower(e), "/")
			if i := strings.IndexAny(d, ":?#"); i >= 0 {
				d = d[:i]
			}
			if _, real := publicsuffix.PublicSuffix(d); !real && !reEnlace.MatchString(e) {
				return e
			}
		}
		return ""
	})
}

func hayEnlace(s string) bool { return sinEnlaces(s) != s }

type Ent struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
	URL    string `json:"url"`
}

func conEnlaces(s string, es []Ent) string {
	u := utf16.Encode([]rune(s))
	for _, e := range slices.Backward(es) {
		f := e.Offset + e.Length
		if e.Type == "text_link" && strings.HasPrefix(e.URL, "http") && f <= len(u) && e.Offset >= 0 && string(utf16.Decode(u[e.Offset:f])) != e.URL {
			u = slices.Concat(u[:f], utf16.Encode([]rune(" ("+e.URL+")")), u[f:])
		}
	}
	return string(utf16.Decode(u))
}

func separarAutor(s string, es []Ent) (string, string, bool) {
	u := utf16.Encode([]rune(s))
	for _, e := range es {
		f := e.Offset + e.Length
		if e.Type != "bold" && e.Type != "code" || e.Offset < 0 || e.Offset > 8 || f >= len(u) || u[f] != ':' {
			continue
		}
		return string(utf16.Decode(u[:f])), strings.TrimSpace(conEnlaces(string(utf16.Decode(u[f+1:])), mover(es, f+1))), true
	}
	if m := reBot.FindStringSubmatch(s); m != nil {
		n := len(utf16.Encode([]rune(m[0])))
		return m[1], strings.TrimSpace(conEnlaces(s[len(m[0]):], mover(es, n))), true
	}
	return "", conEnlaces(s, es), false
}

func mover(es []Ent, n int) (r []Ent) {
	for _, e := range es {
		if e.Offset -= n; e.Offset >= 0 {
			r = append(r, e)
		}
	}
	return r
}
