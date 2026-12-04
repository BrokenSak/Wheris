<div align="center">

<img src="docs/logo.png" width="88" alt="Logo di Wheris"/>

# Wheris

**Trova qualunque macchina virtuale su tutti i tuoi VMware vCenter e Nutanix Prism Central, all'istante.**

[![Release](https://img.shields.io/github/v/release/BrokenSak/Wheris?color=7c3aed)](https://github.com/BrokenSak/Wheris/releases/latest)
[![Windows 10 · 11](https://img.shields.io/badge/Windows-10%20%C2%B7%2011-0078D4)](#requisiti)
[![Licenza](https://img.shields.io/badge/licenza-MIT%20%2B%20attribuzione-555)](LICENSE)

[![Scarica wheris.exe](https://img.shields.io/badge/Scarica-wheris.exe-7c3aed?style=for-the-badge)](https://github.com/BrokenSak/Wheris/releases/latest/download/wheris.exe)

<sub>Un solo <code>.exe</code> portable · nessuna installazione · italiano e inglese</sub>

[English](README.md) · **Italiano**

<img src="docs/search-it.png" alt="Ricerca di Wheris su due vCenter" width="100%"/>

<sub>Gli screenshot usano dati di esempio.</sub>

</div>

## Funzionalità

- **Ricerca istantanea** per nome VM, IP o host su tutti i vCenter e i Prism Central. L'inventario viene caricato all'avvio, tenuto in memoria e aggiornato in background (o con **Aggiorna ora**).
- **Una sola tabella** con cluster, host, stato, sistema operativo, vCPU, RAM, spazio allocato e datastore, con filtri e ordinamento stile Excel, esportabile in **CSV** così come la vedi.
- **Sorgenti cliccabili**: aprono la pagina di login del vCenter o di Prism nel browser predefinito; i vCenter 5.5 si aprono nel vSphere Client.
- **Easy Login**: tasti globali che scrivono il nome utente, la password o il login completo (utente ⇥ password ↵) in qualunque finestra, anche RDP e console delle VM.
- **Anche infrastrutture datate**: funziona con vCenter 5.5 e successivi (TLS 1.0–1.3, API negoziata con il server).
- **Credenziali al sicuro**: le password stanno nel Credential Manager di Windows. Se una password scade, Wheris prova una sola volta, sospende le scansioni per non bloccare l'account e ti chiede di aggiornarla.
- **Sempre pronto**: parte con Windows nella system tray (anche come amministratore) e **si aggiorna da solo** con un clic, verificando lo SHA-256 della release.

<table>
<tr>
<td width="50%"><img src="docs/easylogin-it.png" alt="Easy Login"/></td>
<td width="50%"><img src="docs/settings-it.png" alt="Configurazione"/></td>
</tr>
</table>

## Per iniziare

1. Scarica [`wheris.exe`](https://github.com/BrokenSak/Wheris/releases/latest/download/wheris.exe) in una cartella definitiva (es. `C:\Tools\Wheris`) e avvialo. Al primo avvio scegli la lingua (predefinita: italiano).
2. In **Configurazione** aggiungi un'utenza (`utente@dominio` + password), poi i vCenter e i Prism Central, oppure importali dai segnalibri di Chrome.
3. Cerca. Se vuoi, assegna i tasti di Easy Login e attiva **Avvia con Windows**.

Al primo avvio Windows SmartScreen può chiedere conferma (*Ulteriori informazioni → Esegui comunque*): l'eseguibile non è firmato.

## Requisiti

| | |
|---|---|
| **VMware vCenter** | 5.5 e successivi (vSphere API) |
| **Nutanix Prism Central** | API v3, porta 9440 |
| **Windows** | 10 / 11 x64, runtime WebView2 (incluso in Windows 11) |

## Privacy

Tutto resta sul tuo PC: configurazione in `%APPDATA%\Wheris`, password nel Credential Manager, inventario solo in memoria. Il traffico in uscita va solo ai tuoi vCenter/Prism Central e, se non lo disattivi, a un controllo anonimo dell'ultima release su GitHub.

## Build

Servono [Go](https://go.dev), [Node.js](https://nodejs.org) e la CLI di [Wails v2](https://wails.io).

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails build      # → build/bin/wheris.exe
go test ./...
```

## Licenza

[MIT con obbligo di attribuzione](LICENSE): puoi usare, modificare e ridistribuire Wheris, ma ogni copia o derivato con un'interfaccia deve mantenere visibili il credito *"Developed by Alessio Sacconi"* (o la sua traduzione) e il link al profilo LinkedIn dell'autore.

<div align="center">

Creato da **Alessio Sacconi** · [LinkedIn](https://www.linkedin.com/in/alessio-sacconi-472857234/)

</div>
