# Deploying the backend APIs

`deploy_api.bat` copies newly built API binaries from a Windows PC to the homeserver over Tailscale.

1. Build the binary for Linux (`GOOS=linux`, `GOARCH=amd64`) and put it next to `deploy_api.bat`
   (or change `BUILD_DIR` at the top of the script).
2. On the homeserver, in `~/projects/rift_fitness_tracker/backend/api`, start the watcher:
   `./new_service_file_db.sh` and/or `./new_service_file_riot.sh`.
3. On the PC, run `deploy_api.bat db`, `deploy_api.bat riot` or `deploy_api.bat` (both).

The watcher does the `chmod +x` and `systemctl restart`; the .bat copies the file(s) with `scp`,
waits a few seconds and prints each service's `systemctl is-active` status.

Tip: set up an SSH key (`ssh-keygen`, then append the `.pub` file to `~/.ssh/authorized_keys` on the
server) so you are not asked for a password twice.
