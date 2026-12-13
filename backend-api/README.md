# RiftFit backend APIs

Two small Go (gin) services that run on the homeserver, reachable at
`https://api.riftfit.win` through a Cloudflare Tunnel (`cloudflared` on the
homeserver). The website, the Google/Discord sign-in and the desktop app all use it.

App versions released before this change still call the old Tailscale Funnel
address (`https://homeserver.tailc3477d.ts.net`), so keep Funnel running until
everyone has updated.


| Folder          | Binary / systemd service          | Port | Path        | What it does |
|-----------------|-----------------------------------|------|-------------|--------------|
| `database_api/` | `rift_fit_backend_database_api`   | 8000 | `/api`      | Postgres store for summoners, matches, participants, punishments, rank history; `/web/...` routes for riftfit.win (read-only profiles, Google/Discord login, workout ticks) |
| `riot_api/`     | `rift_fit_backend_riot_api`       | 3000 | `/api/riot` | Proxy that adds the Riot API key to requests for `*.riotgames.com`, so the key never ships in the app |

The tunnel routes by path but can't strip the prefix, so each service strips its
own (`prefix.go`): the app's `https://api.riftfit.win/api/matches` reaches the
database API as `/matches`. Unprefixed paths (what Funnel sent) still work too.

### Cloudflare Tunnel routes

In Cloudflare Zero Trust → Networks → Tunnels, the tunnel has two public hostnames
for `api.riftfit.win`, in this order (the more specific path first):

| Path          | Service                 |
|---------------|-------------------------|
| `^/api/riot`  | `http://localhost:3000` |
| `^/api`       | `http://localhost:8000` |

## Environment

| Service      | Variable                | Old names (still read)                                         |
|--------------|-------------------------|----------------------------------------------------------------|
| database_api | `RIFT_FIT_DATABASE_URL` | `RIFTFIT_DATABASE_URL`, `RIFT_FITNESS_TRACKER_DATABASE_URL`    |
| database_api | `PORT` (default 8000)   |                                                                |
| riot_api     | `RIFT_FIT_API_KEY`      | `RIFTFIT_RIOT_API_KEY`, `RIFT_FITNESS_TRACKER_API_KEY`         |
| riot_api     | `PORT` (default 3000)   |                                                                |

### Website login (optional)

People sign in to a RiftFit account with Google or Discord (one account can have
both linked). Each provider is on only when both of its values are set; with
neither, the site stays read-only for everyone and the login routes answer 503.

| Service      | Variable                          | Default |
|--------------|-----------------------------------|---------|
| database_api | `RIFT_FIT_GOOGLE_CLIENT_ID`       | (none, Google off) |
| database_api | `RIFT_FIT_GOOGLE_CLIENT_SECRET`   | (none, Google off) |
| database_api | `RIFT_FIT_DISCORD_CLIENT_ID`      | (none, Discord off) |
| database_api | `RIFT_FIT_DISCORD_CLIENT_SECRET`  | (none, Discord off) |
| database_api | `RIFT_FIT_API_PUBLIC_URL`         | `https://api.riftfit.win/api` |
| database_api | `RIFT_FIT_SITE_URL`               | `https://riftfit.win` |
| database_api | `RIFT_FIT_RIOT_PROXY_URL`         | `http://127.0.0.1:3000/` (the riot_api service) |
| database_api | `RIFT_FIT_RIOT_PLATFORM`          | `euw1` |

**Google:** in https://console.cloud.google.com, create a project, set up the
OAuth consent screen (External, app name RiftFit, scopes `openid` and `profile`
only), then **Credentials → Create credentials → OAuth client ID → Web application**
with the authorised redirect URI
`https://api.riftfit.win/api/web/auth/google/callback`. Copy the client ID and secret.

**Discord:** create an application at https://discord.com/developers/applications,
open **OAuth2**, add the redirect
`https://api.riftfit.win/api/web/auth/discord/callback`, and copy the
client ID and client secret.

On start the API creates its new tables (`users`, `user_identities`, `sessions`,
`user_summoners`, `workout_ticks`, ...) with `CREATE TABLE IF NOT EXISTS`;
existing tables aren't touched.

`go test ./...` in `database_api/` runs the login flow against a real database if
`RIFT_FIT_TEST_DATABASE_URL` points at a **throwaway** Postgres database (the test
drops its tables first).

Binaries built from the code before PR 23 only read the `RIFT_FITNESS_TRACKER_*` names,
so deploy a new build before renaming the variables in the unit files.

These are set in the systemd unit (or its `EnvironmentFile`) on the server. Never
commit them.

## Deploying

1. On the server, in `~/projects/rift_fit/backend/api`, start the watcher:
   `./new_service_file_db.sh` and/or `./new_service_file_riot.sh` (copies in `server/`).
2. On the PC, run `deploy_api.bat db`, `deploy_api.bat riot` or `deploy_api.bat` (both).

The .bat cross-compiles each API for Linux into `build/`, copies it over with
`scp`, waits, and prints `systemctl is-active` for each service. The watcher does
the `chmod +x` and `systemctl restart`.

Set up an SSH key (`ssh-keygen`, then add the `.pub` file to `~/.ssh/authorized_keys`
on the server) so you aren't asked for a password twice.

`new_service_file_db.sh --reset-db` drops every table except `rank_history`
(after you type RESET). A normal run keeps the data.

## Why the old publish_*.bat files looked like that

Each old `publish_database_api.bat` / `publish_riot_api.bat` did three things:

1. `set GOOS=linux` and `set GOARCH=amd64`: Go on Windows builds a Windows `.exe`
   by default. These two variables make it cross-compile a Linux binary for the
   server instead, so Go never had to be installed on the server.
2. `go build -o <name> main.go`: built the binary under the exact name the
   systemd service runs.
3. `scp <binary> justg@homeserver:...`: copied it over Tailscale to the folder the
   watcher script was watching, which then made it executable and restarted the
   service. `pause` kept the window open to read errors.

`deploy_api.bat` does the same for both services in one go, with the new names.

## Moving the server from rift_fitness_tracker to rift_fit names

The new .bat and watcher scripts use `~/projects/rift_fit/backend/api` and the
`rift_fit_backend_*` service names. If the server still uses the old names, run
this once over SSH (check your unit files first; these are the usual steps):

```bash
sudo systemctl stop rift_fitness_tracker_backend_database_api rift_fitness_tracker_backend_riot_api
sudo systemctl disable rift_fitness_tracker_backend_database_api rift_fitness_tracker_backend_riot_api

mv ~/projects/rift_fitness_tracker ~/projects/rift_fit
cd ~/projects/rift_fit/backend/api
mv rift_fitness_tracker_backend_database_api rift_fit_backend_database_api
mv rift_fitness_tracker_backend_riot_api     rift_fit_backend_riot_api

cd /etc/systemd/system
sudo mv rift_fitness_tracker_backend_database_api.service rift_fit_backend_database_api.service
sudo mv rift_fitness_tracker_backend_riot_api.service     rift_fit_backend_riot_api.service
# In both files: change ExecStart / WorkingDirectory paths to rift_fit, and
# rename the env vars to RIFT_FIT_DATABASE_URL / RIFT_FIT_API_KEY
# (only once the new builds are deployed; old builds only read the old names).
sudo nano rift_fit_backend_database_api.service rift_fit_backend_riot_api.service

# Optional: rename the database too, then update the database URL to match.
# sudo -u postgres psql -c 'ALTER DATABASE rift_fitness_tracker RENAME TO rift_fit;'

sudo systemctl daemon-reload
sudo systemctl enable --now rift_fit_backend_database_api rift_fit_backend_riot_api
systemctl status rift_fit_backend_database_api rift_fit_backend_riot_api
```

The ports don't change, so the Cloudflare Tunnel routes stay as they are. If the
watcher uses `sudo systemctl restart` without a password, update the service names
in that sudoers rule too.
