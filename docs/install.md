# Install OpenTodo Read

Read is one program with its database inside. Pick the row that is yours.

| You have | Use |
| --- | --- |
| A computer or server with Docker | [Docker](#docker), [Podman](#podman), [Portainer](#portainer) |
| A home server | [Umbrel](#umbrel), [CasaOS](#casaos), [Unraid](#unraid), [TrueNAS](#truenas), [Synology](#synology), [Runtipi](#runtipi), [Cosmos](#cosmos), [Home Assistant](#home-assistant) |
| A server panel | [Coolify](#coolify), [Dokploy](#dokploy), [CapRover](#caprover), [Easypanel](#easypanel) |
| No server | [InstaPods](#instapods), hosted for you, or a cloud account: [Render](#render), [Railway](#railway), [Fly.io](#flyio) |
| A Kubernetes cluster | [Kubernetes](#kubernetes) |
| No Docker | [Linux packages](#linux-packages), [Homebrew](#homebrew), [Uberspace](#uberspace), [Windows](#windows), [the program alone](#the-program-alone) |

These ways need **version 0.2.0 or later**. An app marked *not in the store yet* installs from the file named beside it.

## The first visit

Read asks for a **setup code**, then you make your account. A server is for one person.

- If you chose the code (`OTR_SETUP_CODE`, 12 characters or more) or your platform made one, use that.
- Otherwise it is in the log, after `code=`, and changes at every start until the account exists.

Two settings matter to most people; [the others](../README.md#run-it) can wait.

- `OTR_PUBLIC_URL`: the https address people open, such as `https://read.example.com`. Leave it empty at home. Set it on
  a server the internet reaches: changes from any other address are then refused.
- `OTR_ALLOW_PRIVATE`: `true` lets Read fetch feeds from your own network.

Everything Read knows is in `/data`, with [a backup a day](backups.md) in `/data/backups`. Copy that folder somewhere
else too, whole: the originals of your books and PDFs are in it, beside the archives.

**Https.** Put a reverse proxy with a certificate in front (Caddy, Traefik, Nginx Proxy Manager) and set
`OTR_PUBLIC_URL`. It must pass the `Host` header. Installing Read as an app on a phone and reading offline need https.
If the proxy asks each device for a certificate (mutual TLS), the Android app [can offer one](guide/phone.md); the iPhone app will with a later version.

### Sites that refuse your server

Some sites refuse the addresses of rented servers, or of a country: the source says `the server answered 403`, while the
same feed opens in your browser. If you have a proxy, name it in `OTR_PROXY`:

- `http://proxy:3128` or `https://proxy.example.com:8443`
- `socks5://proxy:1080`
- `http://name:password@proxy:3128` when it asks who you are; write special characters as in an address (`@` is `%40`)

Nothing changes for the sources you have. Open **Sources**, choose the ones that fail (**Not working** lists them) and set
**Connection** to **Through the proxy**. A source you add is tried directly, and through the proxy when it does not answer
or refuses.

A source's feed and its articles' pages come through the proxy, and so does any image that does not load directly. The AI,
the mailbox, OpenTodo and watchers' addresses never use it, nor do feeds on your own network (`OTR_ALLOW_PRIVATE`). An
episode plays from its own address, straight to your browser. Read looks up each name itself first and never asks the
proxy for a private address, so `.onion` names do not work. Whoever runs the proxy sees which of these sites you read: use
one you trust.

### Sign in with your own provider

Read can sign you in with Authentik, Keycloak, Authelia, Zitadel, Pocket ID or any other OpenID Connect provider, with its
second factor and passkeys.

1. At the provider, make a client (authorization code, PKCE S256) with this redirect URI:
   `https://read.example.com/api/v1/oidc/callback`, with your own address.
2. Give Read these variables and start it again:
   - `OTR_PUBLIC_URL`: Read's address, as in the redirect URI.
   - `OTR_OIDC_ISSUER`: the provider's https address, such as `https://auth.example.com/application/o/read/` (Authentik) or
     `https://sso.example.com/realms/home` (Keycloak).
   - `OTR_OIDC_CLIENT_ID` and `OTR_OIDC_CLIENT_SECRET`. A public client has no secret.
   - `OTR_OIDC_DISPLAY_NAME`: what the button calls it.
3. In Read, open **Settings › Account** and press **Connect**. Only the identity you connect there can come in, whoever else
   the provider knows.

To refuse the password from then on, set `OTR_OIDC_SSO_ONLY=true`. It counts only while your identity is connected, so you can
set it from the start. The `otr` command, agents and other RSS apps go on with their own tokens and passwords. The phone
apps open the provider in the phone's browser and come back signed in; connecting it is done in a browser. An app older than
the server says to update.

**The provider is gone, or no longer knows you?** Set `OTR_OIDC_SSO_ONLY=false` and start Read again, or run
[`reset-password`](#if-you-forgot-the-password): it disconnects the provider and gives you a new password.

Read calls the provider directly, never through `OTR_PROXY`, and follows no redirect. If the provider's certificate is from an
authority of your own, name its file in `SSL_CERT_FILE`, together with the public ones. When something fails, the sign-in page
says so and the log says why, on the line `signing in with the provider`.

### Books and documents in S3

The files you bring in (books, PDFs, pictures) stay in `/data/originals`. If you have more of them than your disk should hold, Read can
keep them in S3-compatible storage of yours: AWS, MinIO, Garage, Cloudflare R2, Backblaze B2. Their text, your highlights and the search stay on your server.

1. Make a bucket, closed to the public, with versions turned on, and a key that reads, writes, lists and deletes in it.
2. Give Read these variables and start it again:
   - `OTR_S3_URL`: the address of the service without the bucket, such as `https://s3.eu-central-1.amazonaws.com` or `http://minio:9000`.
   - `OTR_S3_BUCKET`: the bucket's name; `books/read` uses the folder `read` in it.
   - `OTR_S3_KEY_ID` and `OTR_S3_SECRET`.
   - `OTR_S3_REGION`: `us-east-1` unless you say otherwise; `auto` for R2.

Within the hour Read sends every original there, in a folder of its own (`read-…`), and the log says how many. The 512 MB opened last stay on your disk
too, and any other comes back when you open it. When the storage does not answer, everything still opens but the originals and the pictures
inside books.

**The storage then has the only copy of most originals.** [Backups](backups.md) name them and do not hold them. One whose article you removed is
deleted there after 30 days. The files are not encrypted by Read: whoever runs the storage can read them.
A second server started from a backup of this one uses the same folder there, and would delete what it does not know: start a copy without these variables.

To go back, stop Read, copy that folder of the bucket into `/data/originals` (the names are the same), remove the variables and start it.

## Docker

```sh
docker run -d --name read --restart unless-stopped -p 8082:8080 -v read:/data ghcr.io/opentodoapp/opentodoread
docker logs read 2>&1 | grep code=
```

Open `http://<the computer's address>:8082`. With Docker Compose, take [`compose.yaml`](../compose.yaml) and run
`docker compose up -d`; to update, `docker compose pull && docker compose up -d`.

The image runs as user 65532 and has no shell. If you mount a folder instead of a volume, give it to that user:
`chown 65532:65532 <folder>`.

## Podman

Podman 4.6 or later runs it as a systemd service of your user:

```sh
mkdir -p ~/.config/containers/systemd && cd ~/.config/containers/systemd
base=https://raw.githubusercontent.com/OpenTodoApp/OpenTodoRead/main/deploy/podman
curl -fO $base/opentodo-read.container -fO $base/opentodo-read.volume
systemctl --user daemon-reload && systemctl --user start opentodo-read
loginctl enable-linger
podman logs opentodo-read 2>&1 | grep code=
```

Open port 8082. `podman auto-update` installs new versions.

## Portainer

**Settings → App Templates**, set the URL to
`https://raw.githubusercontent.com/OpenTodoApp/OpenTodoRead/main/deploy/portainer/templates.json`, then **App
Templates → OpenTodo Read**. Write a setup code, deploy, open port 8082. To update: **Recreate** with **Re-pull image**.

## Umbrel

*Not in the store yet*, and umbrelOS installs only from stores: the package is ready in
[`deploy/umbrel`](../deploy/umbrel). Once listed, the setup code is the password Umbrel shows for the app.

## CasaOS

*Not in the store yet.* **App Store → Custom Install → Import**, and paste
[`docker-compose.yml`](../deploy/casaos/docker-compose.yml). Write a code of your own in `OTR_SETUP_CODE`, install, and
open port 8419. The same on ZimaOS.

## Unraid

In Unraid's terminal:

```sh
wget -O /boot/config/plugins/dockerMan/templates-user/my-OpenTodo-Read.xml \
  https://raw.githubusercontent.com/OpenTodoApp/OpenTodoRead/main/deploy/unraid/opentodo-read.xml
mkdir -p /mnt/user/appdata/opentodo-read && chown 65532:65532 /mnt/user/appdata/opentodo-read
```

Then **Docker → Add Container**, choose **OpenTodo-Read** under *User templates*, write a setup code and **Apply**. Leave
**Use Tailscale** off: it needs a shell the image does not have.

## TrueNAS

1. Make a dataset, such as `tank/apps/opentodo-read`, owned by `apps` (568).
2. **Apps → Discover Apps → ⋮ → Install via YAML**, name it `opentodo-read` and paste
   [`compose.yaml`](../deploy/truenas/compose.yaml) with the path of your dataset and a setup code.
3. Open port 30537. To update, change the version in the YAML.

## Synology

On DSM 7.2 or later, make the folders `docker/opentodo-read/data` in File Station. In **Container Manager → Project →
Create**, choose `/docker/opentodo-read` and paste [`compose.yaml`](../deploy/synology/compose.yaml), with a setup code and
the `uid:gid` of the account that owns the folder in `user`. Open port 8082. To update: **Stop**, then **Build**.

## Runtipi

In **Settings → App Stores → Add App Store**, add OpenTodo's own store,
`https://github.com/OpenTodoApp/opentodo-runtipi`, then install **OpenTodo Read** from it. It asks you to choose the
setup code.

## Cosmos

*Not in the market yet.* **ServApps → Import Compose File** with
[`cosmos-compose.json`](../deploy/cosmos/cosmos-compose.json). Cosmos makes the setup code, shows it at the end, and
keeps Read up to date.

## Home Assistant

On Home Assistant OS and Supervised, add OpenTodo's own add-on repository,
`https://github.com/OpenTodoApp/opentodo-homeassistant-addons`, in the add-on store (**⋮ → Repositories**), then install
**OpenTodo Read** from it. Write a setup code in **Configuration**, start it, open port 8082.

## Coolify

**+ New → Docker Compose Empty**, paste [`opentodo-read.yaml`](../deploy/coolify/opentodo-read.yaml), set the domain,
deploy. The setup code is `SERVICE_PASSWORD_SETUP` in **Environment Variables**. **Deploy** updates it. To build from the
repository instead: [coolify.md](coolify.md).

## Dokploy

*Not in the catalogue yet.* Make a **Compose** service, paste
[`docker-compose.yml`](../deploy/dokploy/opentodo-read/docker-compose.yml), set `OTR_SETUP_CODE` under **Environment**, add
a domain on port 8080, deploy. Once it has https, set `OTR_PUBLIC_URL` too.

## CapRover

**Apps → One-Click Apps → TEMPLATE**, paste [`opentodo-read.yml`](../deploy/caprover/opentodo-read.yml). The last screen
shows the setup code and how to turn on https.

## Easypanel

*Not in the templates yet.* Add an **App** with the image `ghcr.io/opentodoapp/opentodoread:latest`, a volume on `/data`,
a domain on port 8080, and `OTR_SETUP_CODE` and `OTR_PUBLIC_URL=https://$(PRIMARY_DOMAIN)` in **Environment**.

## InstaPods

[![Deploy on InstaPods](https://instapods.com/deploy-button.svg)](https://instapods.com/apps/opentodo-read/?r=opentodo)

Hosted for you, from $3 a month: a server with Read and https. Deploy, open your pod and enter the setup code InstaPods
emails you. To update, use your pod's page: it copies your data first, and goes back if the new version does not start.
InstaPods keeps the last daily backup, or the last five on the $7 plan. For an address of your own, add it under
**Domains**, then press **Use for OpenTodo Read**.

The button is a referral link: InstaPods gives the OpenTodo project a share of what you pay.

## Render

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/OpenTodoApp/OpenTodoRead&path=deploy/render/render.yaml)

It needs a paid instance, because the free ones cannot keep data. The setup code is `OTR_SETUP_CODE` under
**Environment**. To update: **Manual Deploy → Deploy latest reference**.

## Railway

**New Project → Docker Image** → `ghcr.io/opentodoapp/opentodoread:latest`. Attach a volume on `/data`, generate a domain on
port 8080, and set the variables in [`template.json`](../deploy/railway/template.json), with a setup code of your own.

## Fly.io

```sh
curl -fO https://raw.githubusercontent.com/OpenTodoApp/OpenTodoRead/main/deploy/fly/fly.toml
fly launch --copy-config --no-deploy --name <app> --region <region>
fly secrets set OTR_SETUP_CODE=<12 characters or more>
```

Set `OTR_PUBLIC_URL` in `fly.toml` to `https://<app>.fly.dev`, then `fly deploy`; the same command updates it. Never run
two machines: the database has one writer.

## Kubernetes

```sh
helm install opentodo-read oci://ghcr.io/opentodoapp/charts/opentodo-read --namespace opentodo-read --create-namespace
```

It prints how to read the setup code and open the app. [`values.yaml`](../deploy/helm/opentodo-read/values.yaml) has the
Ingress, the Gateway API route, the volume and the variables. `helm upgrade` updates it; `helm uninstall` leaves the data.
From a clone: `helm install opentodo-read deploy/helm/opentodo-read`.

## Linux packages

For Debian, Ubuntu, Fedora and their relatives with systemd 247 or later. Take the `.deb` or `.rpm` of your processor
from the [latest release](https://github.com/OpenTodoApp/OpenTodoRead/releases/latest):

```sh
sudo apt install ./opentodoread_*_amd64.deb   # or: sudo dnf install ./opentodoread_*_amd64.rpm
sudo systemctl enable --now opentodoread
sudo journalctl -u opentodoread | grep code=
```

Open port 8080. Settings are in `/etc/opentodoread.env` (then `sudo systemctl restart opentodoread`), data in
`/var/lib/opentodoread`. The service has a user of its own and can write nowhere else. `otr`, the command line, comes with
it. Installing a newer package updates and restarts it; removing it leaves the data.

To restore a backup, with the service's own user:

```sh
sudo systemctl stop opentodoread
sudo systemd-run --pipe --wait -p DynamicUser=yes -p User=opentodoread -p StateDirectory=opentodoread \
  -E OTR_DATA_DIR=/var/lib/opentodoread /usr/bin/opentodoread restore /var/lib/opentodoread/backups/<archive>
sudo systemctl start opentodoread
```

## Homebrew

On macOS and Linux:

```sh
brew install opentodoapp/tap/opentodo-read
brew services start opentodo-read
grep code= "$(brew --prefix)/var/log/opentodo-read.log"
```

Open `http://localhost:8082`. It answers only on this computer, and `otr` comes with it.

## Uberspace

On an Uberspace 8, over SSH:

```sh
mkdir -p ~/read/data && cd ~/read
curl -fL -o opentodoread https://github.com/OpenTodoApp/OpenTodoRead/releases/latest/download/opentodoread-linux-amd64
chmod +x opentodoread
uberspace service add read "$HOME/read/opentodoread" --workdir "$HOME/read" \
  --env OTR_DATA_DIR="$HOME/read/data" --env OTR_ADDR=:8082 --env OTR_PUBLIC_URL="https://$USER.uber.space"
uberspace web backend add / port 8082 --force
journalctl --user -u read | grep code=
```

`--force` replaces what your address serves now; for a domain of your own, see
[Uberspace's manual](https://u8manual.uberspace.de/web_backends/) and set `OTR_PUBLIC_URL` to it. To update, stop it
(`systemctl --user stop read`), run the `curl` and `chmod` lines again, and start it.

## Windows

With [Scoop](https://scoop.sh):

```powershell
scoop bucket add opentodo https://github.com/OpenTodoApp/scoop-bucket
scoop install opentodo-read
opentodoread
```

Open `http://localhost:8080`; the code is in the window. Read runs while that window is open.

## The program alone

Each [release](https://github.com/OpenTodoApp/OpenTodoRead/releases/latest) has it for Linux, macOS, Windows and FreeBSD,
with nothing else to install:

```sh
chmod +x opentodoread-linux-amd64
OTR_DATA_DIR=./data ./opentodoread-linux-amd64
```

To keep it running on a Linux with systemd, copy the program to `/usr/bin/opentodoread` and
[`opentodoread.service`](../deploy/systemd/opentodoread.service) to `/etc/systemd/system/`. Check a download with
`sha256sum -c SHA256SUMS --ignore-missing`.

It asks nothing more of the system: no root, no Docker, no `/proc`. So it also runs on shared web hosting that lets you keep a
program running, such as Plesk with SSH: start it with its whole path.

## If you forgot the password

Run `reset-password` on the server, while Read runs. It prints a new password, signs every device out and disconnects your
provider, if you sign in with one; your articles, settings, tokens and app passwords stay.

```sh
docker exec <container> /opentodoread reset-password
```

Sign in with it, then choose your own under **Settings**. If your platform hides passwords in what a command prints, put one
of 10 characters or more in the variable `OTR_NEW_PASSWORD` first: the command sets that and does not print it. The variable
does nothing by itself; remove it afterwards. From the binary: `OTR_DATA_DIR=/path/to/data opentodoread
reset-password`. From a Linux package:

```sh
sudo systemd-run --pipe --wait -p DynamicUser=yes -p User=opentodoread -p StateDirectory=opentodoread \
  -E OTR_DATA_DIR=/var/lib/opentodoread /usr/bin/opentodoread reset-password
```

## If something is wrong

- **`wrong_address`**: `OTR_PUBLIC_URL` names another address than the one you opened, or a proxy does not pass `Host`.
- **`permission denied`** in the log: the data folder belongs to somebody else. Give it to the user Read runs as (65532
  in the image).
- **You cannot stay signed in**: `OTR_PUBLIC_URL` says https and you open Read over http.
