# SCAIVSQ

**Sandre Cryptograph Auto Ingress Validation and Secure Quit**

Ephemeral infrastructure access powered by Go, WireGuard, OpenSSH, systemd and one surprisingly competent cow.

SCAIVSQ is an experimental Go project for issuing short-lived WireGuard and SSH access, with a cow keeping count. The repository name is Moogate; the application name and terminal art remain SCAIVSQ.


![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![WireGuard](https://img.shields.io/badge/WireGuard-88171A?logo=wireguard&logoColor=white)
![Platform](https://img.shields.io/badge/Server-Linux-FCC624?logo=linux&logoColor=black)
![Status](https://img.shields.io/badge/Status-Experimental-orange)
![Cows](https://img.shields.io/badge/Cows-1-brightgreen)


## What is here

- `gerador/`: Linux server-side credential generator. It creates fresh WireGuard and Ed25519 SSH key pairs, adds a WireGuard peer, writes a temporary SSH authorization file, and publishes a JSON credential archive (called an OTA) under a random 12-character code.
- `client/`: Linux and Windows clients. They download an OTA over HTTPS, write temporary credentials, start a WireGuard tunnel, and connect with SSH. The terminal art and cow messages are part of the original client.

The OTA cleanup timer removes the archive after 60 seconds. Deleting the archive does **not** revoke credentials already retrieved. The generator calls a deployment-specific `scaivsq-watchdog.timer`, but the watchdog and revocation unit files are **not included** here. No complete server-side revocation workflow is provided by this repository.

## Requirements

- Go 1.27.4 or a compatible toolchain, as specified by both module files.
- Server: Linux, systemd, `wg`, `ssh-keygen`, and rights to modify the WireGuard interface, the target user's SSH authorized-keys file, and systemd timers.
- Client on Linux: `wg-quick`, `ip`, SSH, and passwordless sudo for the required tunnel commands. The client attempts to install missing packages with a supported package manager.
- Client on Windows: WireGuard, OpenSSH Client, and sufficient rights to install and remove a WireGuard tunnel service. The client attempts to install missing components through `winget` and PowerShell.
- An HTTPS service that exposes individual OTA files at a private endpoint. Protect archive access, disable caching and directory listings, and account for bearer codes in access logs.

## Configure and build

There are two separate Go modules. From the repository root, create local configuration files:

```sh
cp gerador/config.go.example gerador/config.go
cp client/config.go.example client/config.go
```

Edit **both** files for your own infrastructure. Set the server's WireGuard public key, endpoint, reserved client address and allowed networks in `gerador/config.go`. Set the OTA directory to match the HTTPS service. Set the client OTA URL, SSH destination, SSH port, and a **verified** SSH host public key in `client/config.go`. The examples use documentation addresses and placeholders; they are not usable deployment settings. Both `config.go` files are ignored by Git. Keep them and any generated credentials private.

Build each module independently:

```sh
(cd gerador && go build -o gerador .)
(cd client && go build -o scaivsq .)
```

For a Windows client cross-build from Linux:

```sh
(cd client && GOOS=windows GOARCH=amd64 go build -o scaivsq.exe .)
```

Do not run the generator against a real server until all paths, permissions, systemd units, SSH configuration, and revocation behavior have been reviewed. The temporary authorized-keys file must be recognized by `sshd` and be owned by the SSH user with mode `0600`. Validate SSH configuration with `sshd -t` before reloading it. A tmpfs archive directory must be recreated after reboot if used.

## Current limits

- The generator assumes one reserved client address and one temporary SSH authorization file. Concurrent issuance or reissuance can conflict and is not safe.
- The OTA is a short-lived downloadable JSON file, not a guaranteed consume-once secret. The client does not authenticate the code to the generator directly.
- The generator's error handling and rollback are incomplete. Some failures after provisioning may leave access active. A failed watchdog start does not currently roll back the WireGuard peer or SSH authorization.
- The checked-in source does not contain the watchdog or daily revocation systemd units. Deploying this code alone does not enforce a maximum credential lifetime.
- Removing an SSH key prevents new logins; it does not close existing SSH sessions. Removing the WireGuard peer is a separate operation.
- Client dependency installation, Windows tunnel service behavior, network delivery, and end-to-end access have not been tested in this repository. Compilation alone does not establish runtime compatibility.
- The Linux client requires `sudo -n` for tunnel changes. The Windows client uses a fixed tunnel profile filename, so simultaneous sessions can collide.

## The cow

```text
 _________________________________
< Temporary access. Eternal moo. >
 ---------------------------------
        \   ^__^
         \  (oo)\_______
            (__)\       )\/\
                ||----w |
                ||     ||
```

The cow reports the countdown; server-side cleanup must work without it.

## License

MIT. See [LICENSE](LICENSE).
