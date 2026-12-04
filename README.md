<div align="center">

<img src="docs/logo.png" width="88" alt="Wheris logo"/>

# Wheris

**Find any virtual machine across all your VMware vCenters and Nutanix Prism Centrals — instantly.**

[![Release](https://img.shields.io/github/v/release/BrokenSak/Wheris?color=7c3aed)](https://github.com/BrokenSak/Wheris/releases/latest)
[![Windows 10 · 11](https://img.shields.io/badge/Windows-10%20%C2%B7%2011-0078D4)](#requirements)
[![License](https://img.shields.io/badge/license-MIT%20%2B%20attribution-555)](LICENSE)

[![Download wheris.exe](https://img.shields.io/badge/Download-wheris.exe-7c3aed?style=for-the-badge)](https://github.com/BrokenSak/Wheris/releases/latest/download/wheris.exe)

<sub>Single portable <code>.exe</code> · no installation · English and Italian</sub>

**English** · [Italiano](README.it.md)

<img src="docs/search-en.png" alt="Wheris search across two vCenters" width="100%"/>

<sub>Screenshots use sample data.</sub>

</div>

## Features

- **Instant search** by VM name, IP or host across every vCenter and Prism Central. The inventory is loaded at startup, kept in memory and refreshed in the background (or with **Refresh now**).
- **One table** with cluster, host, state, OS, vCPU, RAM, allocated space and datastore, with Excel-style filters and sorting, exportable to **CSV** exactly as shown.
- **Clickable sources**: open the vCenter or Prism login page in your default browser; 5.5 vCenters open in the vSphere Client.
- **Easy Login**: global hotkeys that type the user name, the password, or the full login (user ⇥ password ↵) into any window, RDP and VM consoles included.
- **Legacy friendly**: works with vCenter 5.5 and later (TLS 1.0–1.3, API negotiated with the server).
- **Safe credentials**: passwords live in the Windows Credential Manager. If a password expires, Wheris tries only once, pauses scans to avoid locking the account and asks you to update it.
- **Always ready**: starts with Windows in the system tray (optionally as administrator) and **updates itself** with one click, verifying the SHA-256 of the release.

<table>
<tr>
<td width="50%"><img src="docs/easylogin-en.png" alt="Easy Login"/></td>
<td width="50%"><img src="docs/settings-en.png" alt="Settings"/></td>
</tr>
</table>

## Quick start

1. Download [`wheris.exe`](https://github.com/BrokenSak/Wheris/releases/latest/download/wheris.exe) into a permanent folder (e.g. `C:\Tools\Wheris`) and run it. Pick the language on first start (Italian is the default).
2. In **Settings** add a user (`user@domain` + password), then your vCenters and Prism Centrals — or import them from your Chrome bookmarks.
3. Search. Optionally assign Easy Login keys and enable **Start with Windows**.

Windows SmartScreen may ask for confirmation the first time (*More info → Run anyway*): the executable is not code-signed.

## Requirements

| | |
|---|---|
| **VMware vCenter** | 5.5 or later (vSphere API) |
| **Nutanix Prism Central** | API v3, port 9440 |
| **Windows** | 10 / 11 x64, WebView2 runtime (built into Windows 11) |

## Privacy

Everything stays on your PC: configuration in `%APPDATA%\Wheris`, passwords in the Credential Manager, the inventory only in memory. The only outbound traffic goes to your own vCenters/Prism Centrals and, unless disabled, an anonymous check of the latest GitHub release.

## Build

Requires [Go](https://go.dev), [Node.js](https://nodejs.org) and the [Wails v2](https://wails.io) CLI.

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails build      # → build/bin/wheris.exe
go test ./...
```

## License

[MIT with an attribution requirement](LICENSE): you are free to use, modify and redistribute Wheris, but every copy or derivative with a user interface must keep the visible credit *"Developed by Alessio Sacconi"* and the link to the author's LinkedIn profile.

<div align="center">

Made by **Alessio Sacconi** · [LinkedIn](https://www.linkedin.com/in/alessio-sacconi-472857234/)

</div>
