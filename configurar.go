package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func hayTerminal() bool {
	i, err := os.Stdin.Stat()
	return err == nil && i.Mode()&os.ModeCharDevice != 0
}

func configurar(ruta string, ent io.Reader, sal io.Writer) error {
	v, es := map[string]string{}, false
	l := bufio.NewReader(ent)
	T := func(en, e string) string {
		if es {
			return e
		}
		return en
	}
	di := func(en, e string, a ...any) { fmt.Fprintf(sal, T(en, e)+"\n", a...) }
	pide := func(en, e string) (string, error) {
		fmt.Fprint(sal, T(en, e)+" ")
		s, err := l.ReadString('\n')
		if s = strings.TrimSpace(s); err != nil && s == "" {
			return "", errors.New("setup cancelled, no settings saved")
		}
		return s, nil
	}
	s, err := pide("Language / Idioma: 1 = English, 2 = Español [1]:", "")
	if err != nil {
		return err
	}
	if es = s == "2" || strings.HasPrefix(strings.ToLower(s), "es"); es {
		v["BRIDGE_LANGUAGE"] = "es"
	}
	api, _ := os.LookupEnv("TELEGRAM_API_URL")
	if api == "" {
		api = "https://api.telegram.org"
	} else {
		v["TELEGRAM_API_URL"] = api
	}
	di("\n1/4  TELEGRAM BOT\n  In @BotFather: /newbot, then Bot Settings > Group Privacy > Turn off.\n  To read other bots (matterbridge), also turn on Bot-to-Bot Communication Mode.\n  AFTER that, add the bot to your group.",
		"\n1/4  BOT DE TELEGRAM\n  En @BotFather: /newbot, y despues Bot Settings > Group Privacy > Turn off.\n  Para leer a otros bots (matterbridge), activar tambien Bot-to-Bot Communication Mode.\n  DESPUES de eso, agregar el bot al grupo.")
	var t *TG
	for t == nil {
		if s, err = pide("  Bot token:", "  Token del bot:"); err != nil {
			return err
		}
		x := &TG{strings.TrimRight(api, "/"), s, &http.Client{}}
		var yo struct {
			User string `json:"username"`
			Lee  bool   `json:"can_read_all_group_messages"`
		}
		if err = x.llamar("getMe", M{}, &yo, 20*time.Second); err != nil {
			di("  It did not work: %v", "  No funciono: %v", err)
			continue
		}
		di("  OK: @%s", "  Listo: @%s", yo.User)
		if !yo.Lee {
			di("  Warning: Group Privacy is on. Turn it off and add the bot to the group again, or make it an admin.", "  Aviso: Group Privacy esta activado. Desactivarlo y volver a agregar el bot al grupo, o hacerlo admin.")
		}
		t, v["TELEGRAM_BOT_TOKEN"] = x, s
	}
	di("\n2/4  TELEGRAM GROUP", "\n2/4  GRUPO DE TELEGRAM")
	for v["TELEGRAM_CHAT"] == "" {
		if s, err = pide("  Press Enter and write any message in the group or topic (or paste its number here):", "  Apretar Enter y escribir cualquier mensaje en el grupo o tema (o pegar aca su numero):"); err != nil {
			return err
		}
		if s != "" {
			g, m, _ := strings.Cut(s, "/")
			_, e1 := strconv.ParseInt(g, 10, 64)
			_, e2 := strconv.ParseInt("0"+m, 10, 64)
			if e1 != nil || e2 != nil {
				di("  It must look like -1001234567890 or -1001234567890/45", "  Tiene que ser como -1001234567890 o -1001234567890/45")
				continue
			}
			v["TELEGRAM_CHAT"] = s
			break
		}
		di("  Waiting for the message (up to 2 minutes)...", "  Esperando el mensaje (hasta 2 minutos)...")
		c, n, err := esperarChat(t)
		if err != nil {
			di("  Nothing arrived: %v", "  No llego nada: %v", err)
			continue
		}
		if s, err = pide("  Use "+n+"? [Y/n]", "  Usar "+n+"? [S/n]"); err != nil {
			return err
		}
		if !strings.HasPrefix(strings.ToLower(s), "n") {
			v["TELEGRAM_CHAT"] = c
		}
	}
	di("\n3/4  BITCHAT CHANNELS\n  Geohashes separated by commas. Fewer letters = bigger area: 6e, 6g, dr5.\n  You can see them in bitchat, in the list of location channels.",
		"\n3/4  ZONAS DE BITCHAT\n  Geohashes separados por coma. Menos letras = zona mas grande: 6e, 6g, dr5.\n  Se ven en bitchat, en la lista de canales por ubicacion.")
	for v["NOSTR_GEOHASHES"] == "" {
		if s, err = pide("  Geohashes:", "  Geohashes:"); err != nil {
			return err
		}
		s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
		if s == "" || strings.Trim(s, geo32+",") != "" {
			di("  Only digits and letters, without a, i, l, o", "  Solo numeros y letras, sin a, i, l, o")
			continue
		}
		v["NOSTR_GEOHASHES"] = s
	}
	if s, err = pide("\n4/4  Send Nostr messages to Telegram too? [Y/n]", "\n4/4  Enviar tambien los mensajes de Nostr a Telegram? [S/n]"); err != nil {
		return err
	}
	if strings.HasPrefix(strings.ToLower(s), "n") {
		v["NOSTR_TO_TELEGRAM"] = "0"
	}
	if err = os.WriteFile(ruta, []byte(plantilla(es, v)), 0o600); err != nil {
		return err
	}
	di("\nSaved in %s, where everything else can be changed. Messages from the group become PUBLIC: tell its members.\n", "\nGuardado en %s, ahi se cambia todo lo demas. Los mensajes del grupo pasan a ser PUBLICOS: avisar a sus miembros.\n", ruta)
	return nil
}

func esperarChat(t *TG) (string, string, error) {
	fin := time.Now().Add(2 * time.Minute)
	desde := int64(0)
	for time.Now().Before(fin) {
		ms, s, err := t.nuevos(desde, 25)
		if err != nil {
			return "", "", err
		}
		desde = s
		for i := len(ms) - 1; i >= 0; i-- {
			m := ms[i]
			if m.Chat.ID >= 0 || time.Since(time.Unix(m.Date, 0)) > 3*time.Minute {
				continue
			}
			c, n := strconv.FormatInt(m.Chat.ID, 10), `"`+limpiar(m.Chat.Title)+`"`
			if m.EnT {
				x := strconv.FormatInt(m.Tema, 10)
				return c + "/" + x, n + " (" + c + "/" + x + ")", nil
			}
			return c, n + " (" + c + ")", nil
		}
	}
	return "", "", errors.New("timeout")
}
