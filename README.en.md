# soppty

[简体中文](README.md) | **English**

Desktop SSH client: terminal, SFTP, tunnels and remote desktops in one window.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/readme-light.png">
  <img alt="soppty" src="assets/readme-light.png" width="276">
</picture>

soppty is a personal fork of [Motty](https://github.com/t8y2/motty). It is an
independent project, not affiliated with or endorsed by Motty, and it does not
use the Motty name or logo. It does today what Motty does; what this fork adds
is listed under [What this fork changes](#what-this-fork-changes).

## What it is

One window holds a session's whole surface:

- **Terminal** — SSH, telnet, serial and Mosh, with splits and tabs, and a
  scrollback that survives reconnects.
- **Files** — SFTP and SCP beside the shell, with a transfer queue and a preview.
- **Forwarding** — local, remote, SOCKS5 and HTTP CONNECT rules, saved per host.
- **Remote desktops** — VNC and RDP, optionally riding an SSH host when the
  server only listens on its own loopback.
- **Hosts** — groups, tags, colours and icons, imported from OpenSSH config,
  PuTTY, MobaXterm, Xterminal, Xshell, FinalShell, SecureCRT, Tabby, WinSCP and
  more; passwords in an AES-256-GCM vault whose key lives in the system's secret
  store.
- **Assistant** — an AI panel that reads the same terminal you do.

soppty, like the Motty it is forked from, is written in Go on
[Viva](https://github.com/vivaui/viva), which draws through Metal, Direct3D and
Vulkan: no Electron runtime, no embedded browser, no JavaScript layer, and a
window that is not being touched does not paint.

## Download

The [latest release](https://github.com/javasopp/soppty/releases/latest) ships
a one-click installer and a portable copy:

- **One-click installer (recommended)**: download
  `soppty-<version>-windows-amd64-setup.exe`. It uses the same NSIS/MUI2 flow
  as Motty: welcome → install directory → files → finish. **When a D: drive
  exists the default is `D:\soppty`**; otherwise it is
  `%LOCALAPPDATA%\Programs\Soppty`. The finish page offers "Run Soppty" and
  "Create a desktop shortcut"; the app starts after the installer window closes.
  No certificate and no MSIX.
- **Portable zip**: unpack it anywhere, run `soppty.exe`, no installer and no
  leftovers when the folder goes.

The installer is a normal Windows program and does not open a terminal. Because
the project does not have a commercial code-signing certificate yet, SmartScreen
may show "Unknown publisher"; choose More info → Run anyway. On macOS and Linux,
build it as described below.

## Updates

The app reads `latest.json` from the GitHub release, verifies every file's
minisign signature and SHA-256, and replaces its own executable after quitting.
Moving from 0.2.x or the 0.3.0 MSIX build to 0.4.5 needs one manual run of the
new setup; it installs into the directory you choose and keeps user data in
`%APPDATA%\soppty`. Later versions update in place.

## A look

![Monitoring: CPU, memory, network and disks for three hosts](assets/readme-dashboard.png)

![The transfer center: uploads, downloads, a pause and a failure](assets/readme-transfers.png)

## Import

**Import/Export** above the host list opens the import dialog. It reads OpenSSH
config, PuTTY, MobaXterm, Xterminal, Xshell, FinalShell, SecureCRT, Tabby and
WinSCP. For Xterminal, pick its JSON export directly: folder nesting, ports and
user names are kept, and a password stored in readable text is offered before it
reaches the vault. `local-store.db` works too; the file's contents, not its
extension, choose the reader.

## What this fork changes

- **Keyboard shortcuts answer to several keys.** A shortcut row holds a list of
  chords: Copy can be both `Ctrl+C` and `Alt+C`, which is what a Windows user
  needs to keep a Mac's hand. The capture dialog shows each chord as a pill, `+`
  adds one, the cross on a pill removes that one; the settings row names the
  first two and counts the rest (`Ctrl+C / Alt+C +3`). Bindings are saved,
  restored after a restart, and still refuse a chord another action owns.
- **A host group can carry its own colour.** The group menu offers ten hues and a
  picker; the folder beside the name takes that colour too, in the host list, the
  filter rail and the session manager alike. Its shade follows the current theme
  so it reads on the light and the dark look; the colour itself belongs to the
  group, is saved with the window and travels with an exported host catalog.
- **Xterminal's JSON export imports directly.** Pick Xterminal in the import
  dialog and then the `.json` file: its folder tree (`123/333`) becomes the same
  groups here, and a password the export keeps in readable text becomes a
  candidate the import asks about before putting it in the vault. Records of a
  protocol this program cannot carry are counted as skipped, and a private key is
  counted, never read.
- **The same NSIS/MUI2 installer flow as Motty, with no terminal window.** It
  defaults to `D:\soppty` when a D: drive exists; the finish page can create a
  desktop shortcut and start the app after the installer closes. The Windows
  executable is built for the GUI subsystem.
- **Copy Host copies in place.** Both the host toolbar's copy action and the
  right-click Copy make a copy in the current folder, without only filling an
  internal clipboard and without a destination picker; drag the copy later to
  move it.
- **Selected connections drag together.** Check several hosts in the host list,
  then drag any checked row onto a folder: every checked host moves with it.
- **Files auto-save, and normal saves never ask.** About 0.7 seconds after typing
  stops the open file is saved. It is on by default; turn it off under Settings →
  Files → Shared settings to save manually with Ctrl+S. Normal saves write
  directly without a confirmation dialog, and typing keeps working while a save
  is in flight. If the old encoding cannot represent the edit, auto-save stops
  with a prompt; a manual save can then be confirmed as UTF-8. Remote files are
  written to the server.
- **Ctrl+A selects the whole terminal.** It selects all retained output, ready
  for Ctrl+C or Ctrl+Shift+C and one paste into an AI. Ctrl+A is no longer sent
  to the shell as its beginning-of-line control character.
- **Ungrouped connections come last.** A new host without a group is listed after
  every folder in the host tree, and the group picker has an explicit "No group
  (root)" entry. Creating from a group context still prefills that group.
- **Alt+W closes a tab.** Ctrl+W / Command+W remains the primary shortcut, and
  Alt+W is added once when upgrading from a config saved before it existed. In a
  terminal Ctrl+W still belongs to the shell; use Alt+W to close the current tab.
- The name, icon, bundle identifier, data directory and update feed are
  soppty's own; see `viva.toml`.

Everything else is upstream Motty at the commit this fork was taken from
(`e67d5464`).

## Build

Requires Go 1.26 or newer. The UI framework is built from a sibling checkout:

```sh
# This fork builds against the Viva commit below; upstream main has dropped
# the ui.C API it still uses, so keep this commit pinned until ported.
git clone https://github.com/vivaui/viva.git ../viva
git -C ../viva checkout 5a1195377235b6dbcfc451bceb871c1998a21b4f

# Windows (GUI subsystem, no terminal)
go build -ldflags "-H=windowsgui" -o build/soppty.exe ./cmd/soppty

# macOS / Linux
go build -o build/soppty ./cmd/soppty
```

A development build adds the component gallery and uses a data directory of its
own:

```sh
go build -tags dev -o build/soppty-dev ./cmd/soppty
```

Data lives in `%APPDATA%\soppty` on Windows, `~/Library/Application Support/soppty`
on macOS and `~/.config/soppty` on Linux; `SOPPTY_DATA_DIR` overrides it. A
development build uses `soppty-dev` beside it.

The icon is one master, `assets/icon.png`: the lockups the sidebar and the About
page paint, and the resource the Windows executable carries, are derived from it
by `assets/make-lockups.py`.

## License

[Apache License 2.0](LICENSE). See [NOTICE](NOTICE) for the copyright, the fork
statement and the third-party notices.

The soppty name and icon belong to this project's author. Motty, its name and
its logo belong to the Motty project and are not used here.
