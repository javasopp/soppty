# Soppty agent instructions

These rules apply to every user-visible change in this repository.

## README and release are part of the change

1. Update **both** [README.md](README.md) and [README.en.md](README.en.md) for any
   user-visible behavior, download, install, build or update change.
2. Bump the version in `internal/update/update.go` and `viva.toml`, and add
   `docs/releases/<version>.md` with Chinese and English notes.
3. Run the relevant tests and a Windows build. Then push a tag for the new
   version and publish the GitHub release through the release workflow. Do this
   as part of the task, not as an optional follow-up, unless the user explicitly
   says not to publish.
4. Keep release assets minimal: the setup executable, the portable zip, and
   `latest.json`. Do not add MSIX, certificate, standalone hash, or
   `SIGNATURES` files to the public release. Per-file signatures belong inside
   `latest.json`.

## Windows application and installer

- Build the application with `-H=windowsgui`; the app must never open a
  terminal window when started normally.
- The installer must let the user choose the install directory. If a D: drive
  exists, its default must be `D:\soppty`; otherwise use
  `%LOCALAPPDATA%\Programs\Soppty`. It must create shortcuts and an uninstall
  entry, and must not require a certificate import.
- Do not commit private signing keys or certificates. Release secrets stay in
  GitHub Actions or outside the repository.

## Verification

- Check that the built `soppty.exe` has PE subsystem 2 (GUI), not 3 (console).
- Test a silent install into a temporary directory, then uninstall it, before
  publishing. Test that the default path is `D:\soppty` when D: exists.


## Behaviour conventions added in 0.4.5

- Copy Host duplicates a connection in its current folder from both the toolbar
  and the right-click menu; do not put a destination picker or an internal
  clipboard step back into that action. A copy can be moved later by drag.
- A drag that starts on a checked host carries every checked host; keep that
  batch path when changing the hosts tree.
- Hosts without a group are listed after every folder, at the bottom of the
  root. The group picker still has the explicit root option.
- File auto-save lives under Settings → Files → Shared settings and defaults to
  on. Keep the setting in `savedState.FileAutoSave` (nil means on). Normal saves
  are direct: no save-confirmation dialog. A save must never lock the editor:
  it writes the current snapshot, and input received while it is in flight stays
  dirty and schedules the next save. If the document's encoding cannot represent
  the edit, auto-save stops and shows a notice; a manual save opens an encoding
  prompt and only writes UTF-8 after the user confirms. Never change encoding
  silently.
- Ctrl+A in a terminal is deliberately the app's select-all gesture, not the
  shell's beginning-of-line byte. Do not remove it without giving the user
  another one-step way to select the whole scrollback.
- The shortcut table is saved in full, so defaults are not filled for actions
  the file already mentions. A new default chord or extra binding for an
  existing action must be added through `migrateChangedDefaults` guarded by
  `shortcutDefaultsGeneration` (bump it), not left to `fillDefaultShortcuts`:
  otherwise upgraded users never receive it. Alt+W on Close Tab was the first
  case (generation 2). In the terminal Ctrl+W belongs to the shell, so Alt+W
  must always reach the close flow there.

## Installer implementation

- The Windows installer is **NSIS/MUI2** in [installer/soppty.nsi](installer/soppty.nsi), matching the flow Motty gets from Viva's `tools/winpkg`:
  Welcome → Directory → Install → Finish, plus the NSIS uninstaller.
- Do not reintroduce the old PowerShell/WinForms installer. The app and installer
  must be built for the GUI subsystem; the installer is per-user and writes HKCU.
- Build it with `makensis` and pass `APP_VERSION`, `STAGE`, `OUTPUT` and
  `ICON` as `/D` defines.
- The finish page owns "Run Soppty" and "Create a desktop shortcut"; do not add
  separate installer pages for those.

## Release procedure (repeat this exactly)

1. Bump `internal/update/update.go` and `viva.toml`; update both READMEs;
   write `docs/releases/<version>.md`.
2. `go build -trimpath -ldflags "-s -w -H=windowsgui" -o build/soppty.exe ./cmd/soppty`.
3. Make a staging directory with `soppty.exe`, `LICENSE`, `NOTICE` and
   `README.md`; zip it as `soppty-<version>-windows-amd64.zip`.
4. Run `makensis` on `installer/soppty.nsi` with that staging directory and
   `dist/soppty-<version>-windows-amd64-setup.exe`.
5. Run `go run ./tools/releasefeed` with the release key outside the repository,
   then `go run ./tools/updatesign verify`.
6. Put `latest.json`, `SIGNATURES`, the setup and the zip on the
   `release-assets` branch under `release-assets/<version>`; push it and tag
   `v<version>`. The workflow falls back to those assets when signing secrets
   are absent.
7. Verify the public release has exactly the setup, zip and `latest.json`, and
   that the setup SHA-256 matches the locally tested file.
8. Clean local build/release junk after publishing: `build/`, temporary
   `%TEMP%\soppty*` files, staging directories, and any old local installers.
   Do not delete `keys/`, source, or user documents.

