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
