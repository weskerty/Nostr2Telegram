# Nostr2Telegram

Bridge between Telegram groups (or single topics of them) and [bitchat](https://github.com/permissionlesstech/bitchat) location channels, which live on Nostr. People in the group and people in bitchat talk to each other. One bot can run many bridges.

With [matterbridge](https://github.com/matterbridge-org/matterbridge) in the same Telegram group, WhatsApp, Discord, Matrix and others can join too.

*En español: el asistente y las opciones también están en español (`.env.example.es`).*

## Start

1. Download [Nostr2Telegram.zip](https://github.com/weskerty/Nostr2Telegram/releases/latest/download/Nostr2Telegram.zip) and unzip it.
2. Run it:

```sh
sh start.sh
```

The first time it asks for the bot token, the group and the bitchat channels, and saves them in `.env`. After that it starts directly.

Every time it starts it also installs the newest version, keeping your settings. To turn that off, set `AUTO_UPDATE=0` in `.env`.

Works on Linux (PC and ARM, such as Raspberry Pi) and on Windows with [Git Bash](https://git-scm.com/downloads). Without Git Bash, open `bin\windows-amd64\nostr2telegram.exe`; its `.env` is then saved in that folder.

## The Telegram bot

1. In [@BotFather](https://t.me/BotFather): `/newbot`.
2. **Bot Settings > Group Privacy > Turn off**, so it can read the group.
3. If the group has other bots to be read, such as matterbridge, turn on **Bot-to-Bot Communication Mode**.
4. Add the bot to the group **after** changing those settings.

For matterbridge to pass bitchat messages on, turn on Bot-to-Bot in its bot too. This setting in `matterbridge.toml` avoids showing two names:

```toml
ExtractNicks=[ ["^YourBotUsername$", '^(🅽 .+?#[0-9a-f]{4}): ?'] ]
```

## What it does

- Every Telegram author gets a fixed name and identity on Nostr, so bitchat does not hide them as spam.
- Replies work in both directions.
- Photos, videos, audio and stickers are uploaded and sent as a link, because bitchat channels only carry text. Animated stickers become animated WebP.
- Uses the same relays the bitchat apps use for each channel.
- Drops bot commands, and optionally links, words or authors.
- Group admins can reply `/block` to a message from Nostr to ignore that identity for good, and `/unblock` to undo it. `/unblock name#1a2b` also works.

## Several bridges

One line per bridge in `.env`. Geohashes on the left, Telegram group on the right, with `/topic` for a single topic:

```sh
BRIDGE_1=6e,6g <> -1001234567890/45
BRIDGE_2=6ex0 <> -1001234567890/46
BRIDGE_3=dr5 > -1009876543210
```

- `<>` both ways, `>` only Nostr to Telegram, `<` only Telegram to Nostr.
- Geohashes on the same line are also joined to each other (`LINK_GEOHASHES`).
- Each geohash can be in only one bridge.

## Settings

Everything is in `.env`, with an explanation next to each setting: see [.env.example](.env.example). Restart after changing it. Settings can also be passed as options, for example `sh start.sh --max-file-mb 5`, except `AUTO_UPDATE`, `BRIDGE_2` and above, and the two secrets, because other users of the computer could see those.

Keep `secret.key`: the identity of every author comes from it. Blocked identities are in `blocked.txt`.

## Good to know

- **Bridged messages become public.** Tell the group before turning it on.
- Files uploaded to evogb are deleted after 7 days. If evogb fails, a Blossom server is used, and those may keep files forever.
- `SEND_FILES_TO_TELEGRAM` is off because anyone can post in a bitchat channel.
- On Windows, animated stickers need the [Visual C++ runtime](https://aka.ms/vs/17/release/vc_redist.x64.exe). Without it a still image is sent.

## Run as a service

`nostr2telegram.service` is a locked-down systemd unit for Linux:

```sh
sudo useradd -r -s /usr/sbin/nologin nostr2telegram
sudo cp -r Nostr2Telegram /opt/nostr2telegram
cd /opt/nostr2telegram && sudo sh start.sh   # answer the questions, then Ctrl+C
sudo chown -R nostr2telegram: /opt/nostr2telegram
sudo cp nostr2telegram.service /etc/systemd/system/
sudo systemctl enable --now nostr2telegram
```

## Build

```sh
go build      # the program
./build.sh    # the zip, with the sticker converter for each system
go test .
```

## License and credits

Public domain ([Unlicense](LICENSE)). Do whatever you want with it.

The zip includes these programs, with their own licenses in `LICENSES/`:

- [lottie-converter](https://github.com/ed-asriyan/lottie-converter) by Ed Asriyan (MIT), which reads animated stickers. It uses [rlottie](https://github.com/gilzoide/rlottie).
- `img2webp` from [libwebp](https://chromium.googlesource.com/webm/libwebp) by Google (BSD).

The Nostr side uses [fiatjaf.com/nostr](https://fiatjaf.com/nostr) (public domain).

Written with the help of an AI assistant (Claude).
