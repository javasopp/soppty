# soppty

Desktop SSH client: terminal, SFTP, tunnels and remote desktops in one window.

> 桌面 SSH 客户端：终端、SFTP、端口转发、远程桌面，一个窗口里全有。

soppty is a personal fork of [Motty](https://github.com/t8y2/motty). It is an
independent project, not affiliated with or endorsed by Motty, and it does not
use the Motty name or logo. What it does today is what Motty does; what it adds
is listed under [What this fork changes](#what-this-fork-changes).

![soppty](assets/lockup-dark.png)

## What it is

One window holds a session's whole surface:

- **Terminal** — SSH, telnet, serial and Mosh, with splits, tabs and a scrollback
  that survives reconnects.
- **Files** — SFTP and SCP beside the shell, with transfers, a queue and a
  preview.
- **Forwarding** — local, remote, SOCKS5 and HTTP CONNECT rules, saved per host.
- **Remote desktops** — VNC and RDP, optionally riding an SSH host when the
  server only listens on its own loopback.
- **Hosts** — groups, tags, colours and icons, imported from OpenSSH config,
  PuTTY, MobaXterm and more; passwords in an AES-256-GCM vault.
- **Assistant** — an AI panel that reads the same terminal you do.

Motty and soppty are written in Go on [Viva](https://github.com/vivaui/viva),
which draws through Metal, Direct3D and Vulkan: no Electron runtime, no embedded
browser, no JavaScript layer.

## What this fork changes

- **Keyboard shortcuts answer to several keys.** A shortcut row keeps a list of
  chords: Copy can be both `Ctrl+C` and `Alt+C`, which is what a Windows user
  needs to keep a Mac's hand. The capture dialog lists them as pills, `+` adds
  one, the cross on a pill removes it. The settings row names the first two and
  counts the rest (`Ctrl+C / Alt+C +3`).
- The name, icon, bundle identifier, data directory and update feed are
  soppty's own; see `viva.toml`.

Everything else is upstream Motty at the commit this fork was taken from.

## Build

Requires Go 1.26 or newer. The framework is built from a sibling checkout:

```sh
git clone https://github.com/vivaui/viva.git ../viva
go build -o build/soppty ./cmd/soppty
```

A development build adds the component gallery and a separate data directory:

```sh
go build -tags dev -o build/soppty-dev ./cmd/soppty
```

Data lives in `%APPDATA%\\soppty` on Windows, `~/Library/Application Support/soppty`
on macOS and `~/.config/soppty` on Linux; `SOPPTY_DATA_DIR` overrides it. A
development build uses `soppty-dev` beside it.

## License

[Apache License, Version 2.0](LICENSE). See [NOTICE](NOTICE) for the copyright,
the fork statement and the third-party notices.

The soppty name and icon belong to this project's author. Motty, its name and
its logo belong to the Motty project and are not used here.
