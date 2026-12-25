package main

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Opt struct{ k, def, en, es string }

var opts = []Opt{
	{"", "", "REQUIRED", "OBLIGATORIO"},
	{"TELEGRAM_BOT_TOKEN", "", "Bot token given by @BotFather.", "Token del bot, lo da @BotFather."},
	{"BRIDGE_1", "", "What to join: geohashes (bitchat location channels) <> Telegram group. For one topic of the group add /topic: 6e,6g <> -1001234567890/45 . The arrow is the direction: <> both ways, > only Nostr to Telegram, < only Telegram to Nostr. For more bridges add lines BRIDGE_2=, BRIDGE_3=... Each geohash can be in only one.", "Que se une: zonas de bitchat (geohash) <> grupo de Telegram. Para un solo tema del grupo agregar /tema: 6e,6g <> -1001234567890/45 . La flecha es el sentido: <> ida y vuelta, > solo de Nostr a Telegram, < solo de Telegram a Nostr. Para mas puentes agregar lineas BRIDGE_2=, BRIDGE_3=... Cada zona puede estar en uno solo."},
	{"BRIDGE_LANGUAGE", "en", "Language of the notices written in the chats: en or es", "Idioma de los avisos que se escriben en los chats: en o es"},

	{"", "", "WHAT GOES THROUGH (1 = yes, 0 = no)", "QUE PASA POR EL PUENTE (1 = si, 0 = no)"},
	{"LINK_GEOHASHES", "1", "Also copy messages between the geohashes of the same bridge (not with <).", "Copiar tambien los mensajes entre las zonas de un mismo puente (no con <)."},
	{"ALLOW_LINKS_TO_NOSTR", "1", "Telegram messages containing links: 1 = send them to Nostr, 0 = drop them.", "Mensajes de Telegram con enlaces: 1 = enviarlos a Nostr, 0 = descartarlos."},
	{"ALLOW_LINKS_TO_TELEGRAM", "0", "Nostr messages containing links: 1 = send them to Telegram, 0 = drop them (less spam).", "Mensajes de Nostr con enlaces: 1 = enviarlos a Telegram, 0 = descartarlos (menos spam)."},

	{"", "", "PHOTOS, VIDEOS, AUDIO AND STICKERS", "FOTOS, VIDEOS, AUDIOS Y STICKERS"},
	{"SEND_FILES_TO_NOSTR", "1", "Telegram files: 1 = upload them and send the link, 0 = only say that a file was sent.", "Archivos de Telegram: 1 = subirlos y enviar el enlace, 0 = solo avisar que se envio un archivo."},
	{"SEND_FILES_TO_TELEGRAM", "0", "Nostr files: 1 = download them and send them to Telegram, 0 = only say that a file was sent. Anyone can post in a geohash, so with 1 strangers can put pictures in your group.", "Archivos de Nostr: 1 = bajarlos y enviarlos a Telegram, 0 = solo avisar que se envio un archivo. Cualquiera puede escribir en una zona: con 1 un desconocido puede poner fotos en tu grupo."},
	{"ANIMATED_STICKERS", "1", "Convert animated Telegram stickers (.tgs) to animated WebP. With 0, or if the converter is missing, a still image is sent.", "Convertir los stickers animados de Telegram (.tgs) a WebP animado. Con 0, o si falta el conversor, se envia una imagen fija."},
	{"MAX_FILE_MB", "20", "Biggest file allowed in both directions, in MB (1 to 20, the Telegram limit).", "Tamano maximo de un archivo en los dos sentidos, en MB (1 a 20, el limite de Telegram)."},
	{"UPLOAD_SERVERS", "https://evogb.win/api/upload,https://blossom.ditto.pub,https://blossom.yakihonne.com", "Where Telegram files are uploaded. If one fails the next is tried. evogb deletes them after FILE_EXPIRE_DAYS; Blossom servers may keep them forever.", "Donde se suben los archivos de Telegram. Si uno falla se prueba el siguiente. evogb los borra a los FILE_EXPIRE_DAYS; los servidores Blossom pueden guardarlos para siempre."},
	{"FILE_EXPIRE_DAYS", "7", "Days until evogb deletes an uploaded file.", "Dias hasta que evogb borra un archivo subido."},
	{"DOWNLOAD_HOSTS", "files.evogb.win,blossom.ditto.pub,blossom.yakihonne.com,nostr.download,blossom.data.haus", "Only files from these servers are downloaded from Nostr.", "De Nostr solo se bajan archivos de estos servidores."},

	{"", "", "NAMES", "NOMBRES"},
	{"SINGLE_NICKNAME", "", "Empty = every Telegram author has their own name on Nostr (recommended). With a name, everything is sent by that one user, which bitchat may hide as spam.", "Vacio = cada autor de Telegram tiene su propio nombre en Nostr (recomendado). Con un nombre, todo sale de ese unico usuario y bitchat puede ocultarlo como spam."},
	{"NOSTR_LABEL", "🅽", "Mark placed before the name of Nostr users in Telegram.", "Marca delante del nombre de los usuarios de Nostr en Telegram."},

	{"", "", "FILTERS AND LIMITS", "FILTROS Y LIMITES"},
	{"IGNORE_MESSAGES", `(?i)^\s*[/!]\pL`, "Messages to drop in both directions, as a regular expression. The default drops bot commands such as /start or !help.", "Mensajes a descartar en los dos sentidos, como expresion regular. La inicial descarta comandos de bots como /start o !help."},
	{"IGNORE_AUTHORS", "", "Authors to drop, as a regular expression: (?i)spammer|otherbot", "Autores a descartar, como expresion regular: (?i)spammer|otrobot"},
	{"MAX_MESSAGE_LENGTH", "1000", "Longer messages are cut. bitchat hides users who send more than 1200 characters per minute.", "Los mensajes mas largos se cortan. bitchat oculta a quien manda mas de 1200 letras por minuto."},
	{"MAX_PER_MINUTE_TO_TELEGRAM", "15", "Messages per minute from Nostr to Telegram, all users together. Telegram allows about 20 per group.", "Mensajes por minuto de Nostr a Telegram, sumando a todos. Telegram permite unos 20 por grupo."},
	{"SKIP_OLDER_THAN_MINUTES", "60", "After being turned off, skip Telegram messages older than this.", "Despues de estar apagado, saltear mensajes de Telegram mas viejos que esto."},

	{"", "", "ADVANCED, usually left as they are", "AVANZADO, normalmente se deja asi"},
	{"NOSTR_RELAYS", "", "Empty = the same relays the bitchat apps use for each geohash (recommended). Or your own list: wss://a.com,wss://b.com . With + in front it is added to the usual ones: +wss://a.com", "Vacio = los mismos relays que usan las apps de bitchat para cada zona (recomendado). O una lista propia: wss://a.com,wss://b.com . Con + adelante se suma a los de siempre: +wss://a.com"},
	{"NOSTR_KEY_SECRET", "", "Secret from which every author gets a fixed Nostr identity. Empty = created and saved in secret.key. If it changes, everyone shows up as a new user.", "Secreto del que sale la identidad fija de cada autor en Nostr. Vacio = se crea y se guarda en secret.key. Si cambia, todos aparecen como usuarios nuevos."},
	{"AUTO_UPDATE", "1", "start.sh looks for a new version every time it starts and installs it. 0 = never update.", "start.sh busca una version nueva cada vez que arranca y la instala. 0 = no actualizar nunca."},
	{"DATA_DIR", ".", "Folder for secret.key, blocked.txt and the relay lists.", "Carpeta de secret.key, blocked.txt y de las listas de relays."},
	{"TELEGRAM_API_URL", "https://api.telegram.org", "Telegram API server.", "Servidor de la API de Telegram."},
}

func plantilla(es bool, v map[string]string) string {
	var b strings.Builder
	for _, o := range opts {
		d := o.en
		if es {
			d = o.es
		}
		if o.k == "" {
			fmt.Fprintf(&b, "### %s\n\n", d)
			continue
		}
		x, ok := v[o.k]
		if !ok {
			x = o.def
		}
		fmt.Fprintf(&b, "# %s\n%s=%s\n", d, o.k, x)
		if o.k == "BRIDGE_1" {
			for _, k := range clavesUnion(v) {
				if k != o.k {
					fmt.Fprintf(&b, "%s=%s\n", k, v[k])
				}
			}
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n")
}

type Conf struct {
	v                     map[string]string
	uniones               []*Union
	zonas, relays, sumar  []string
	ignorar, ignorarNombs *regexp.Regexp
	maxTexto              int
	maxMedia              int64
	media                 *regexp.Regexp
}

func (c *Conf) S(k string) string { return c.v[k] }
func (c *Conf) B(k string) bool   { return c.v[k] == "1" }
func (c *Conf) es() bool          { return c.v["BRIDGE_LANGUAGE"] == "es" }
func (c *Conf) T(en, es string) string {
	if c.es() {
		return es
	}
	return en
}
func (c *Conf) N(k string) int { n, _ := strconv.Atoi(c.v[k]); return n }

func leerEnv(ruta string) (map[string]string, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for l := range strings.Lines(string(b)) {
		k, v, ok := strings.Cut(strings.TrimSpace(l), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) > 1 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		m[strings.TrimSpace(k)] = v
	}
	return m, nil
}

func lista(s string) (r []string) {
	for x := range strings.SplitSeq(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			r = append(r, x)
		}
	}
	return r
}

func leerConf(args []string) (*Conf, error) {
	fs := flag.NewFlagSet("nostr2telegram", flag.ContinueOnError)
	env := fs.String("env", ".env", "settings file")
	setup := fs.Bool("setup", false, "ask for the settings if there is no settings file")
	fl := map[string]*string{}
	for _, o := range opts {
		if o.k != "" && o.k != "TELEGRAM_BOT_TOKEN" && o.k != "NOSTR_KEY_SECRET" && o.k != "AUTO_UPDATE" {
			fl[o.k] = fs.String(strings.ReplaceAll(strings.ToLower(o.k), "_", "-"), o.def, o.en)
		}
	}
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	puestas := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { puestas[strings.ReplaceAll(strings.ToUpper(f.Name), "-", "_")] = true })
	if _, err := os.Stat(*env); os.IsNotExist(err) && os.Getenv("TELEGRAM_BOT_TOKEN") == "" && (*setup || hayTerminal()) {
		if err := configurar(*env, os.Stdin, os.Stdout); err != nil {
			return nil, err
		}
	}
	arch, err := leerEnv(*env)
	if err != nil && (!os.IsNotExist(err) || puestas["ENV"]) {
		return nil, err
	}
	c := &Conf{v: map[string]string{}}
	for k, v := range arch {
		if reClave.MatchString(k) {
			c.v[k] = v
		}
	}
	for _, x := range os.Environ() {
		if k, v, _ := strings.Cut(x, "="); reClave.MatchString(k) {
			c.v[k] = v
		}
	}
	for _, o := range opts {
		k := o.k
		if k == "" {
			continue
		}
		c.v[k] = o.def
		if v, ok := arch[k]; ok {
			c.v[k] = v
		}
		if v, ok := os.LookupEnv(k); ok {
			c.v[k] = v
		}
		if puestas[k] {
			c.v[k] = *fl[k]
		}
	}
	return c, c.validar()
}

func (c *Conf) validar() (err error) {
	if c.uniones, err = uniones(c.v); err != nil {
		return err
	}
	if c.v["TELEGRAM_BOT_TOKEN"] == "" || len(c.uniones) == 0 {
		return fmt.Errorf("missing TELEGRAM_BOT_TOKEN or BRIDGE_1")
	}
	for _, u := range c.uniones {
		c.zonas = append(c.zonas, u.zonas...)
	}
	for _, x := range lista(c.v["NOSTR_RELAYS"]) {
		if m, ok := strings.CutPrefix(x, "+"); ok {
			c.sumar = append(c.sumar, m)
		} else {
			c.relays = append(c.relays, x)
		}
	}
	for k, d := range map[string]**regexp.Regexp{"IGNORE_MESSAGES": &c.ignorar, "IGNORE_AUTHORS": &c.ignorarNombs} {
		if c.v[k] != "" {
			if *d, err = regexp.Compile(c.v[k]); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
	}
	for _, k := range []string{"MAX_FILE_MB", "FILE_EXPIRE_DAYS", "MAX_MESSAGE_LENGTH", "MAX_PER_MINUTE_TO_TELEGRAM", "SKIP_OLDER_THAN_MINUTES"} {
		if c.N(k) <= 0 {
			return fmt.Errorf("%s must be a number greater than 0", k)
		}
	}
	c.maxTexto = c.N("MAX_MESSAGE_LENGTH")
	if c.N("MAX_FILE_MB") > 20 {
		return fmt.Errorf("MAX_FILE_MB: 20 is the Telegram limit")
	}
	c.maxMedia = int64(c.N("MAX_FILE_MB")) << 20
	hs := lista(c.v["DOWNLOAD_HOSTS"])
	for i, h := range hs {
		hs[i] = regexp.QuoteMeta(h)
	}
	c.media = regexp.MustCompile(`https://(?:` + strings.Join(hs, "|") + `)/[\w.\-]+`)
	return nil
}
