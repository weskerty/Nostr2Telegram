### OBLIGATORIO

# Token del bot, lo da @BotFather.
TELEGRAM_BOT_TOKEN=

# Grupo de Telegram a unir. Para un solo tema del grupo agregar /tema: -1001234567890/45
TELEGRAM_CHAT=

# Zonas de bitchat (geohash) a unir, separadas por coma: 6e,6g
NOSTR_GEOHASHES=

# Idioma de los avisos que se escriben en los chats: en o es
BRIDGE_LANGUAGE=es

### QUE PASA POR EL PUENTE (1 = si, 0 = no)

# Enviar los mensajes de Nostr a Telegram. Con 0 el puente solo va de Telegram a Nostr.
NOSTR_TO_TELEGRAM=1

# Copiar tambien los mensajes entre las zonas de arriba. Necesita NOSTR_TO_TELEGRAM=1.
LINK_GEOHASHES=1

# Mensajes de Telegram con enlaces: 1 = enviarlos a Nostr, 0 = descartarlos.
ALLOW_LINKS_TO_NOSTR=1

# Mensajes de Nostr con enlaces: 1 = enviarlos a Telegram, 0 = descartarlos (menos spam).
ALLOW_LINKS_TO_TELEGRAM=0

### FOTOS, VIDEOS, AUDIOS Y STICKERS

# Archivos de Telegram: 1 = subirlos y enviar el enlace, 0 = solo avisar que se envio un archivo.
SEND_FILES_TO_NOSTR=1

# Archivos de Nostr: 1 = bajarlos y enviarlos a Telegram, 0 = solo avisar que se envio un archivo. Cualquiera puede escribir en una zona: con 1 un desconocido puede poner fotos en tu grupo.
SEND_FILES_TO_TELEGRAM=0

# Convertir los stickers animados de Telegram (.tgs) a WebP animado. Con 0, o si falta el conversor, se envia una imagen fija.
ANIMATED_STICKERS=1

# Tamano maximo de un archivo en los dos sentidos, en MB (1 a 20, el limite de Telegram).
MAX_FILE_MB=20

# Donde se suben los archivos de Telegram. Si uno falla se prueba el siguiente. evogb los borra a los FILE_EXPIRE_DAYS; los servidores Blossom pueden guardarlos para siempre.
UPLOAD_SERVERS=https://evogb.win/api/upload,https://blossom.ditto.pub,https://blossom.yakihonne.com

# Dias hasta que evogb borra un archivo subido.
FILE_EXPIRE_DAYS=7

# De Nostr solo se bajan archivos de estos servidores.
DOWNLOAD_HOSTS=files.evogb.win,blossom.ditto.pub,blossom.yakihonne.com,nostr.download,blossom.data.haus

### NOMBRES

# Vacio = cada autor de Telegram tiene su propio nombre en Nostr (recomendado). Con un nombre, todo sale de ese unico usuario y bitchat puede ocultarlo como spam.
SINGLE_NICKNAME=

# Marca delante del nombre de los usuarios de Nostr en Telegram.
NOSTR_LABEL=🅽

### FILTROS Y LIMITES

# Mensajes a descartar en los dos sentidos, como expresion regular. La inicial descarta comandos de bots como /start o !help.
IGNORE_MESSAGES=(?i)^\s*[/!]\pL

# Autores a descartar, como expresion regular: (?i)spammer|otrobot
IGNORE_AUTHORS=

# Los mensajes mas largos se cortan. bitchat oculta a quien manda mas de 1200 letras por minuto.
MAX_MESSAGE_LENGTH=1000

# Mensajes por minuto de Nostr a Telegram, sumando a todos. Telegram permite unos 20 por grupo.
MAX_PER_MINUTE_TO_TELEGRAM=15

# Despues de estar apagado, saltear mensajes de Telegram mas viejos que esto.
SKIP_OLDER_THAN_MINUTES=60

### AVANZADO, normalmente se deja asi

# Vacio = los mismos relays que usan las apps de bitchat para cada zona (recomendado). O una lista propia: wss://a.com,wss://b.com
NOSTR_RELAYS=

# Secreto del que sale la identidad fija de cada autor en Nostr. Vacio = se crea y se guarda en secret.key. Si cambia, todos aparecen como usuarios nuevos.
NOSTR_KEY_SECRET=

# Carpeta de secret.key y de las listas de relays.
DATA_DIR=.

# Servidor de la API de Telegram.
TELEGRAM_API_URL=https://api.telegram.org
