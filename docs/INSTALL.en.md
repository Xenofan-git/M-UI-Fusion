# M-UI Fusion 1.0.1 — complete SSH installation and upgrade guide

Project: [Xenofan-git/M-UI-Fusion](https://github.com/Xenofan-git/M-UI-Fusion), a modified fork of [RomanovCaesar/m-ui](https://github.com/RomanovCaesar/m-ui). These commands install the **Fusion fork**, not the original m-ui. [Русская инструкция](INSTALL.ru.md) · [Release notes](RELEASE-NOTES.md).

## 1. Requirements

- A Linux VPS, desktop, mini-PC, ARM board or other Linux device with **systemd or OpenRC** and a working SSH server; this guide does not require a particular hardware model.
- Supported installer architectures: amd64 (x86_64), arm64 (aarch64), 386, armv5, armv6, armv7 and s390x. The release also offers a separate Windows amd64 ZIP; Docker release images are Linux amd64.
- An authorized user who can run sudo or a root shell. If your user cannot use sudo, obtain authorized administrative access before installing.
- GitHub access for downloading the installer, official release and (when needed) Mihomo; supported package manager for missing dependencies.

Run the SSH examples **on your own laptop/PC/phone SSH client**. Run all installation and system commands **after you connect to the target Linux device**.

## 2. Connect via SSH

Replace placeholders with the actual login, host/IP and port of *your* device:

~~~bash
ssh USER@SERVER_IP
ssh -p SSH_PORT USER@SERVER_IP                # custom SSH port, if used
ssh -i ~/.ssh/YOUR_PRIVATE_KEY USER@SERVER_IP # key-based login, if configured
ssh -J JUMP_USER@JUMP_HOST USER@PRIVATE_LINUX_IP  # through an authorized jump host
~~~

The jump-host example assumes the jump host can reach your private Linux device and your SSH permissions allow it. Do not copy another system's SSH keys, and do not enable public SSH access solely for this installation.

On the target:

~~~bash
uname -s
uname -m
cat /etc/os-release
command -v systemctl || command -v rc-service
sudo -v
~~~

For OpenRC-based devices, use rc-service/rc-update instead of systemctl commands later in this guide.

## 3. Download and examine the installer

~~~bash
curl -fL --retry 3 \
  https://github.com/Xenofan-git/M-UI-Fusion/releases/download/v1.0.3/install.sh \
  -o /tmp/m-ui-fusion-install.sh
bash -n /tmp/m-ui-fusion-install.sh
less /tmp/m-ui-fusion-install.sh
~~~

Exit the viewer with q. For help:

~~~bash
bash /tmp/m-ui-fusion-install.sh --help
~~~

The installer recognizes the device architecture, fetches a corresponding M-UI Fusion release archive, checks its SHA-256 against the official release SHA256SUMS, installs the Mihomo core if absent, configures the panel and sets up the systemd/OpenRC service.

## 4. Fresh installation — private SSH access (recommended)

This example keeps the administration interface on device loopback; it will not become publicly accessible just because it was installed:

~~~bash
sudo bash /tmp/m-ui-fusion-install.sh \
  --version v1.0.3 --listen-ip 127.0.0.1 --port 34567 --no-ssl
~~~

Select another unused port if 34567 is taken. The installer also supports a random port (omit --port). It generates a unique panel path, username and password and prints them **at the end**. Save the full URL/path and credentials to a secure place. The program files are installed under /usr/local/m-ui and the state under /usr/local/m-ui/data.

From a **second terminal on your personal computer**, not from the device itself:

~~~bash
ssh -N -L 127.0.0.1:34567:127.0.0.1:34567 USER@SERVER_IP
~~~

If your SSH server uses a different port, add -p SSH_PORT to this command as well. Leave the tunnel running and navigate to **http://127.0.0.1:34567/YOUR_PANEL_PATH** in your local browser (use the exact panel path printed by the installer).

**Alternative: trusted LAN.** To allow LAN clients to open the panel directly, replace --listen-ip 127.0.0.1 with --listen-ip SERVER_LAN_IP (the actual local interface address). Restrict that port with firewall and network rules. Do not expose an HTTP-only admin panel publicly.

## 5. HTTPS and optional installation parameters

For externally accessible administration, use HTTPS and firewall/access controls before opening the panel port:

~~~bash
sudo m-ui ssl
~~~

The menu supports certificate setup, including a domain via Let's Encrypt or an existing certificate/key pair. For Let's Encrypt HTTP validation, domain DNS and external port-80 reachability must be configured; when these are unavailable, prefer a private tunnel or another supported certificate method.

Other installer options (use only as needed):

~~~bash
# Choose your own panel port and local IP during first install:
sudo bash /tmp/m-ui-fusion-install.sh --version v1.0.3 \
  --port 34567 --listen-ip SERVER_LAN_IP --no-ssl

# Install and request a domain certificate, where DNS/ACME are prepared:
sudo bash /tmp/m-ui-fusion-install.sh --version v1.0.3 \
  --ssl-domain panel.example.com
~~~

Do not put passwords directly in public shell history or shared installation logs. By default the script generates credentials.

## 6. Verify the installation

On a systemd device:

~~~bash
sudo /usr/local/m-ui/m-ui version
sudo m-ui status
sudo systemctl is-active m-ui
sudo systemctl is-enabled m-ui
sudo journalctl -u m-ui -n 40 --no-pager
~~~

On OpenRC:

~~~bash
sudo /usr/local/m-ui/m-ui version
sudo rc-service m-ui status
sudo rc-update show
~~~

Expected panel version: **v1.0.3**. The service should be running. The installed proxy inbounds are configured separately in Mihomo Settings; simply installing the panel does **not** create an open proxy port. Check the relevant firewall configuration before connecting client devices.

## 7. Updating an existing m-ui or M-UI Fusion installation

First plan a short downtime and make a **separate backup**. For a standard systemd installation, stop the service before copying state to avoid inconsistent snapshots:

~~~bash
sudo systemctl stop m-ui
sudo bash -c '
  set -e
  dir="/root/m-ui-backup-$(date +%Y%m%d-%H%M%S)"
  install -d -m 700 "$dir"
  cp -p /usr/local/m-ui/m-ui \
    /usr/local/m-ui/data/state.json \
    /usr/local/m-ui/data/config.yaml "$dir/"
  (cd "$dir" && sha256sum m-ui state.json config.yaml > SHA256SUMS)
  echo "Backup: $dir"
'
sudo systemctl start m-ui
~~~

For OpenRC substitute sudo rc-service m-ui stop/start. Store the printed backup directory path, and check that it contains the files before upgrading. These configuration files may contain credentials and subscription tokens; do not upload them to GitHub, share screenshots of them, or place them in public logs.

With the installer already downloaded (or download a fresh copy using step 3):

~~~bash
sudo bash /tmp/m-ui-fusion-install.sh --update --version v1.0.3
sudo /usr/local/m-ui/m-ui version
sudo m-ui status
~~~

The updater keeps the existing panel state and, by default, the installed Mihomo binary. Before replacing the panel, it creates a verified, timestamped snapshot under `/usr/local/m-ui/data/backups/` (three newest kept by default). If the snapshot cannot be created or verified, the update aborts and restarts the previous service if it was running. To update Mihomo too, explicitly opt in with --update-mihomo.

On a standard native systemd installation, check from the panel's **Panel update** button. If the official release has a different binary under the same version, **Replace build** installs it without resetting settings or Mihomo. The panel checks the running binary against its exact architecture entry in the small, verified `BINARY-SHA256SUMS`; it does not download the archive just to compare. If an older release has no binary digest, the panel says the result is unknown and offers a verified archive replacement only if the matching official installer is available. If verification fails or the binaries match, do not assume there is a new build. Docker, OpenRC, older managers and custom installations use the CLI/manual route.

If the current server version never implemented same-version replacement, install the first updater-aware build through the verified CLI once. Expect a short restart and possible new sign-in. Verify the panel login, proxy inbounds, configured outbounds, subscription sync, balancers and routing rules after upgrading.

## 8. Roll back if a new version has problems

Use the **real** backup directory printed in step 7, not a sample date. Restoring state and config reverts subsequent panel changes. Example for systemd, after replacing BACKUP_PATH with your actual directory:

~~~bash
sudo systemctl stop m-ui
sudo cp -p BACKUP_PATH/m-ui /usr/local/m-ui/m-ui
sudo cp -p BACKUP_PATH/state.json /usr/local/m-ui/data/state.json
sudo cp -p BACKUP_PATH/config.yaml /usr/local/m-ui/data/config.yaml
sudo systemctl start m-ui
sudo /usr/local/m-ui/m-ui version
sudo systemctl status m-ui --no-pager
~~~

For OpenRC use rc-service stop/start instead. Never restore a backup from a different host without checking compatibility and its secrets.

## 9. Troubleshooting and additional resources

- If SSH fails, verify address, port, credentials, key permissions and network routing. A failure of a particular SSH tunnel does not imply the Linux device is offline.
- If installation fails, check the SSH session output, GitHub availability and the active init system. Use **sudo m-ui logs** or **sudo journalctl -u m-ui -n 80 --no-pager**.
- If the panel does not open, verify the installed **listen IP**, actual port, generated URL path, browser URL, SSH port forwarding and firewall. Do not guess a port or publicly open the firewall as a first diagnostic step.
- For offline or protected-network deployment, review the installer help for local-binary options; do not bypass checksum verification of a downloaded release.
- [Official v1.0.3 release](https://github.com/Xenofan-git/M-UI-Fusion/releases/tag/v1.0.3) · [Russian guide](INSTALL.ru.md) · [Native Sniffer](sniffer.md) · [Balancer guide](BALANCERS.ru.md) · [Routing categories](ROUTING-LISTS.ru.md) · [Original m-ui](https://github.com/RomanovCaesar/m-ui).

## LXC / Proxmox and network access

Use an unprivileged Debian or Ubuntu LXC with a running systemd, its own network interface (bridge/veth), and access to package repositories and GitHub. Ordinary SOCKS5/HTTP/Mixed listeners do not require privileged containers or a passed-through TUN device. Configure extra permissions separately only when TUN or transparent routing is actually needed.

- On a fresh install, `--access lan` (default) binds the panel to `0.0.0.0`. Use the container/server IP shown in the final report. To change an existing installation to LAN mode, explicitly add `--update --access lan`.
- For access from another network, use a routed VPN (for example Tailscale on the server or a router advertising an authorized route to the LXC), or configured HTTPS with DNS and an allowed port. Installer checks are local; reachability from another device depends on routes, CGNAT and firewalls. HTTPS names/IPs must match the certificate.
- `--access local` binds to 127.0.0.1 for SSH forwarding. Public HTTP is not recommended. The installer never disables firewalls or changes Proxmox settings.

An existing installation without an explicit action offers 1 — update, 2 — clean reinstall retaining the old data directory, 3 — remove binaries and service while retaining data, 0 — cancel. For noninteractive use, pass `--update`, `--reinstall` or `--remove` explicitly. Other applications' services and configurations are not changed.


## Uninstall and restore after removal

Prefer re-running the official quick-install command from the [README](../README.md#quick-installation-with-one-command-linux) and selecting option 3, or run the downloaded installer with an explicit action:

```bash
sudo bash /tmp/m-ui-fusion-install.sh --version v1.0.3 --remove
```

Omit sudo when already root. This stops and removes the service and autostart, M-UI Fusion and bundled Mihomo binaries, manager and link. /usr/local/m-ui/data, configuration and backups remain. To restore after removal, use --update with the official installer. A clean reinstall (--reinstall) instead generates new settings and credentials and retains the old data directory separately. Save an independent backup before each operation; do not remove external certificates, unrelated services or packages.

For full removal including data, while the manager remains installed, use `sudo m-ui uninstall` (option 13 in `sudo m-ui`). Confirm removal, then separately choose whether to delete data. Answer N to retain it. Full removal of the standard /usr/local/m-ui directory also deletes its local backups; export them elsewhere first. Prefer --remove for data-preserving removal because it verifies service stop and removal. Verify the service and binaries are absent afterwards. This applies to native Linux installations, not Docker.

> For stable updates, download install.sh from the **release assets**, not the old source tree of the tag. The panel compares build SHA-256 values. Disable TProxy before downgrading to a version without TProxy support; see [guide](TPROXY.md).
