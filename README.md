# TgMusicBot

TgMusicBot is a Telegram music bot that streams audio and video into group voice chats. It uses a Telegram bot account for commands and one or more Telegram user sessions (assistants) for voice chat calls. Playback queues and voice call state are keyed by group, so groups have separate queues.

This repository is based on [AshokShau/TgMusicBot](https://github.com/AshokShau/TgMusicBot), customized for @xdprinceraj. The upstream features and GPL-3.0 license are retained. The welcome screen uses the single bundled Rascal Crew image at `assets/rascal-crew.png`; the container includes it and the bot uploads it directly to Telegram. This deployment guide targets an Azure Ubuntu VM and one assistant session serving three groups. The application accepts up to ten sessions (`STRING1` through `STRING10`) when more assistants are needed.

The Go module path is set to `github.com/xdprinceraj/tgmusic`. If your GitHub account or repository uses a different path, update the module path and internal imports before publishing.

## What you need

- A Telegram bot token from [@BotFather](https://t.me/BotFather).
- Telegram API ID and API hash from [my.telegram.org](https://my.telegram.org).
- A Pyrogram-format user session string for the assistant account. Keep it private like a password; never paste it into chat or commit it to Git.
- A MongoDB connection URI. MongoDB Atlas or a MongoDB server you control can be used.
- An Azure subscription. Azure for Students or other credits can cover eligible VM use while the credit and eligibility last. This is not permanent free hosting; set a spending limit or budget alert in Azure and stop the VM when the credit is exhausted.
- An Ubuntu 24.04 Azure VM. Start with at least 2 vCPUs and 4 GiB RAM for three groups; increase resources if downloads or simultaneous streams run short of memory or CPU.

The bot needs outbound network access to Telegram, MongoDB, and media sources. It does not need an inbound public port for playback. Restrict inbound SSH in the Azure Network Security Group to your own IP.
If MongoDB Atlas is used, add the VM's public IP to the Atlas network access list and use a database user limited to the bot's database.

## Configure Telegram groups

1. Add the bot account and the assistant user account to each of the three groups.
2. Promote the bot to administrator and allow it to manage the group voice chat.
3. Start a group voice chat before requesting playback.
4. Configure only `STRING1` initially. Leave `STRING2`–`STRING10` blank. The program registers each non-empty session; with one session, every group is assigned that session. Additional sessions can be added later without removing this support.

The code maintains queues by chat ID and passes each group chat ID into NTgCalls. That confirms the intended per-group architecture; this has not been tested against your Telegram account or all three live groups. Validate simultaneous playback in the actual groups after deployment.

## Azure VM and sudo user

Create an Ubuntu 24.04 VM in Azure with a public IP and SSH key. Use a region available to your subscription. A student credit does not guarantee a particular VM size or continuous availability. Keep the VM within your remaining credit and configure an Azure budget alert.

Connect with the initial Azure admin account, then add a dedicated operator account with sudo access:

```bash
sudo adduser tgmusic
sudo usermod -aG sudo tgmusic
```

Install Docker Engine and the Compose plugin using Docker's current [Ubuntu installation instructions](https://docs.docker.com/engine/install/ubuntu/). Then allow the operator to run Docker:

```bash
sudo usermod -aG docker tgmusic
```

Sign out and sign back in as `tgmusic` for the group membership to apply. The Docker group grants root-equivalent control of the VM, so only add trusted operators. The commands below use `sudo` and work even before a new login:

```bash
sudo apt-get update
sudo apt-get install -y git
```

The Docker service should start on VM boot. Check it with `sudo systemctl is-enabled docker`; if needed, enable it with `sudo systemctl enable --now docker`.

## Deploy with Docker Compose

Transfer this customized repository to the VM (for example, push the branch to your own private GitHub repository, or copy the repository over SSH). Then on the VM:

```bash
git clone <your-repository-url> TgMusicBot
cd TgMusicBot
cp sample.env .env
chmod 600 .env
nano .env
```

Set these required values in `.env`:

```dotenv
API_ID=your_telegram_api_id
API_HASH=your_telegram_api_hash
TOKEN=your_bot_token
STRING1=your_pyrogram_session_string
MONGO_URI=mongodb+srv://...
OWNER_ID=your_telegram_numeric_user_id
CONTACT_USERNAME=xdprinceraj
```

Leave `STRING2` through `STRING10` empty for the one-assistant setup. `OWNER_ID` is your numeric Telegram user ID. Set `LOGGER_ID` to a private log chat ID if desired; it is optional. Do not put quotes around values unless the value itself requires them. Keep `.env` private and out of source control.
`CONTACT_USERNAME` controls the contact link shown in bot buttons. `SUPPORT_GROUP` and `SUPPORT_CHANNEL` are optional; leave them empty until you have your own group or channel links.
`START_IMG` defaults to the bundled image path. Keep that file in the image unless you intentionally set another local image path.

Build and start the bot:

```bash
sudo docker compose up -d --build
sudo docker compose ps
sudo docker compose logs -f --tail=100 tgmusic
```

Compose restarts the container after a process failure or VM reboot, unless you explicitly stop it. Download files live in a named Docker volume and survive container replacement. Stop or update it with:

```bash
sudo docker compose down
sudo docker compose up -d --build
```

`docker compose down` retains the named download volume. To remove downloaded media and the volume deliberately, use `sudo docker compose down --volumes`.

## First-run check

1. Confirm logs show `Bot started` and the assistant account has started.
2. In each group, start a voice chat and use `/play <song>`.
3. Test `/queue`, `/pause`, `/resume`, and `/stop` in each group. Verify that queue operations in one group do not change the other groups.
4. Test playback in all three groups at the same time. Source inspection alone cannot establish Telegram-side concurrency, account restrictions, or media availability.
5. Reboot the VM and check `sudo docker compose ps` and the logs to confirm automatic restart.

Useful operations:

```bash
sudo docker compose logs -f tgmusic
sudo docker compose restart tgmusic
git pull
sudo docker compose up -d --build
sudo docker stats
```

## Local build and tests

The project requires the Go version declared in `go.mod` and a C toolchain for NTgCalls. Docker is the recommended build environment because the image installs the native runtime dependencies. From the repository root:

```bash
go generate .
go run setup_ntgcalls.go
go test ./...
go build -o /tmp/tgmusic .
```

## License

This project is licensed under the GNU General Public License v3. See [LICENSE](LICENSE). Preserve the upstream copyright and license notices in derivative distributions.
