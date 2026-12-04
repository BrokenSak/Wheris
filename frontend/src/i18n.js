// Testi dell'interfaccia in italiano (predefinito) e inglese.
// Nell'HTML: data-i18n (testo), data-i18n-html, data-i18n-title, data-i18n-placeholder.

const dict = {
    it: {
        'lang.title': 'Scegli la lingua · Choose your language',
        'lang.help': 'Puoi cambiarla in qualsiasi momento in Configurazione.',
        'lang.label': 'Lingua',

        'tab.search': 'Ricerca', 'tab.easylogin': 'Easy Login', 'tab.settings': 'Configurazione',
        'search.placeholder': 'Nome VM, Host o indirizzo IP...',
        'search.button': 'Cerca',
        'search.warning': 'Inserisci un nome VM, un host o un IP per cercare.',
        'search.empty': 'Nessun risultato. Premi <b>Cerca</b> per interrogare le sorgenti.',
        'inv.preparing': 'Preparazione inventario...',
        'inv.refresh': 'Aggiorna ora',
        'inv.refreshTitle': "Riscarica subito l'inventario da tutte le sorgenti",
        'inv.refreshing': 'Aggiornamento inventario in corso...',
        'inv.progress': 'Aggiornamento inventario: {done}/{total} sorgenti...',
        'inv.searchProgress': '{done}/{total} sorgenti — {host}',
        'inv.updatedAt': 'Inventario aggiornato alle {time}',
        'inv.staleRefreshing': 'Dati delle {time} · aggiornamento in corso...',
        'inv.downloading': 'Scaricamento inventario dalle sorgenti...',
        'csv.export': 'Esporta CSV',
        'csv.title': 'Salva in un file CSV le righe visualizzate, con filtri e ordinamento',
        'csv.none': 'Nessun risultato da esportare: fai prima una ricerca.',
        'csv.doneTitle': 'Esportazione completata',
        'csv.done': 'Esportate {n} righe in:\n{file}',

        'col.name': 'Nome', 'col.ip': 'IP', 'col.source': 'Sorgente', 'col.cluster': 'Cluster',
        'col.host': 'Host', 'col.state': 'Stato', 'col.os': 'Sistema operativo', 'col.cpu': 'vCPU',
        'col.ram': 'RAM', 'col.space': 'Spazio allocato', 'col.datastore': 'Datastore',
        'src.openClient': 'Apri nel vSphere Client',
        'src.openBrowser': 'Apri la console nel browser: {url}',
        'src.openTitle': 'Apertura console',

        'filter.placeholder': 'Filtra...', 'filter.all': 'Seleziona/Deseleziona tutto',
        'filter.reset': 'Resetta', 'filter.apply': 'Applica',
        'modal.cancel': 'Annulla', 'modal.ok': 'OK', 'modal.save': 'Salva',
        'title.error': 'Errore', 'title.warning': 'Attenzione',

        'cap.help': 'Premi adesso la combinazione da usare: Ctrl, Alt o Win più un tasto (oppure F13–F24 da soli). Esc per annullare.',
        'cap.waiting': 'In attesa dei tasti...',
        'cap.warn': 'Evita Ctrl+Alt con E, è, +, ò, à: su tastiera italiana sono AltGr (€ [ ] @ #) e non li potresti più scrivere.',
        'cap.needMod': 'Serve almeno Ctrl, Alt o Win insieme al tasto',

        'cfg.saved': 'Configurazione salvata ✓', 'cfg.saveError': 'Errore nel salvataggio',
        'cfg.notSaved': 'Configurazione non salvata: {err}',
        'pwd.notSaved': 'Password non salvata nel Credential Manager: {err}',
        'set.users': 'Utenze', 'set.endpoints': 'vCenter / Prism Central',
        'btn.add': 'Aggiungi', 'btn.remove': 'Rimuovi', 'btn.edit': 'Modifica', 'btn.import': 'Importa da Chrome',
        'vc.userTag': '[Utenza: {user}]', 'vc.checking': 'Verifica in corso...', 'vc.loginOk': 'Login riuscito',
        'user.new': 'Nuova utenza', 'user.name': 'Nome utenza:', 'user.pwd': 'Password:',
        'user.placeholder': 'nomeutente@dominio',
        'user.needBoth': 'Servono sia il nome utenza sia la password.',
        'user.existsTitle': 'Utenza esistente', 'user.pwdUpdated': 'Password di {user} aggiornata.',
        'user.removedKeys': 'Rimossi anche {n} tasti Easy Login di {user}.',
        'user.edit': 'Modifica utenza', 'user.newPwd': 'Nuova password (vuota = invariata):',
        'user.exists': "L'utenza {user} esiste già.", 'user.addFirst': "Aggiungi prima un'utenza.",
        'vc.add': 'Aggiungi endpoint', 'vc.edit': 'Modifica endpoint', 'vc.type': 'Tipo:',
        'vc.user': 'Utenza:', 'vc.address': 'Indirizzo:', 'vc.addressPh': 'vcenter.dominio oppure prism.dominio',
        'imp.title': 'Importa da Chrome', 'imp.none': 'Nessun segnalibro trovato nei profili Chrome locali.',
        'imp.modalTitle': 'Importa dai segnalibri di Chrome', 'imp.filter': 'Filtra segnalibri...',
        'imp.noFolder': '(senza cartella)',
        'auto.start': 'Avvia con Windows', 'auto.admin': 'come amministratore',
        'auto.startTitle': "Parte all'accesso, nascosto nella system tray. Compare anche in Gestione attività → App di avvio.",
        'auto.adminTitle': 'Serve per usare Easy Login nelle finestre aperte come amministratore. Windows chiede il consenso una volta, quando attivi o disattivi l\'opzione.',
        'auto.err': "Impossibile modificare l'avvio automatico: {err}",
        'upd.check': 'Avvisa se esce una nuova versione',
        'upd.checkTitle': "All'avvio e ogni 12 ore chiede a GitHub se esiste una versione più recente",
        'set.trayHint': "La X nasconde la finestra nella tray; per chiudere davvero: tasto destro sull'icona → Esci.",

        'el.hint': "Per ogni utenza della Configurazione puoi assegnare tre tasti: uno scrive il nome utente, uno la password, uno fa il login completo (utente, Tab, password, Invio). Metti il cursore nel campo giusto di qualunque finestra e premi il tasto. Funziona anche con la finestra chiusa, finché Wheris è nella system tray.",
        'el.colUser': 'Utenza', 'el.colUserKey': "Tasto per l'utente", 'el.colPassKey': 'Tasto per la password',
        'el.colLogin': 'Login completo', 'el.colLoginTitle': 'Scrive utente, Tab, password e preme Invio',
        'el.empty': 'Nessuna utenza: aggiungila nel tab <b>Configurazione</b>.',
        'el.slotUser': "Tasto per l'utente", 'el.slotPass': 'Tasto per la password', 'el.slotLogin': 'Tasto per il login completo',
        'el.whatUser': "l'utente", 'el.whatPass': 'la password', 'el.whatLogin': 'il login completo',
        'el.noPwd': 'Nessuna password salvata per {user}', 'el.active': 'Attivo', 'el.none': 'Nessun tasto',
        'el.assign': 'Assegna', 'el.delete': 'Elimina',
        'el.clash': '{keys} è già usato per {what} di {user}.',

        'auth.text': "I vCenter rifiutano la password di {user}{others}: probabilmente è scaduta. Le scansioni con questa utenza sono sospese per non bloccare l'account.",
        'auth.others': ' (e altre {n} utenze)', 'auth.fix': 'Aggiorna password',
        'upd.available': 'È disponibile Wheris {latest} (hai la {current}).',
        'upd.now': 'Aggiorna ora', 'upd.notes': 'Novità', 'upd.hide': 'Nascondi',
        'upd.downloading': 'Download di Wheris {v}...', 'upd.progress': 'Download di Wheris {v}: {pct}%',
        'upd.installed': 'Wheris {v} installato: riavvio in corso...', 'upd.failed': 'Aggiornamento non riuscito',
        'credits.by': 'Sviluppato da',
    },
    en: {
        'lang.title': 'Scegli la lingua · Choose your language',
        'lang.help': 'You can change it at any time in Settings.',
        'lang.label': 'Language',

        'tab.search': 'Search', 'tab.easylogin': 'Easy Login', 'tab.settings': 'Settings',
        'search.placeholder': 'VM name, host or IP address...',
        'search.button': 'Search',
        'search.warning': 'Enter a VM name, a host or an IP to search.',
        'search.empty': 'No results. Press <b>Search</b> to query your sources.',
        'inv.preparing': 'Preparing inventory...',
        'inv.refresh': 'Refresh now',
        'inv.refreshTitle': 'Download the inventory from all sources right now',
        'inv.refreshing': 'Refreshing inventory...',
        'inv.progress': 'Refreshing inventory: {done}/{total} sources...',
        'inv.searchProgress': '{done}/{total} sources — {host}',
        'inv.updatedAt': 'Inventory updated at {time}',
        'inv.staleRefreshing': 'Data from {time} · refreshing...',
        'inv.downloading': 'Downloading inventory from sources...',
        'csv.export': 'Export CSV',
        'csv.title': 'Save the rows on screen, with filters and sorting, to a CSV file',
        'csv.none': 'No results to export: run a search first.',
        'csv.doneTitle': 'Export completed',
        'csv.done': '{n} rows exported to:\n{file}',

        'col.name': 'Name', 'col.ip': 'IP', 'col.source': 'Source', 'col.cluster': 'Cluster',
        'col.host': 'Host', 'col.state': 'State', 'col.os': 'Operating system', 'col.cpu': 'vCPU',
        'col.ram': 'RAM', 'col.space': 'Allocated space', 'col.datastore': 'Datastore',
        'src.openClient': 'Open in vSphere Client',
        'src.openBrowser': 'Open the console in the browser: {url}',
        'src.openTitle': 'Opening console',

        'filter.placeholder': 'Filter...', 'filter.all': 'Select/deselect all',
        'filter.reset': 'Reset', 'filter.apply': 'Apply',
        'modal.cancel': 'Cancel', 'modal.ok': 'OK', 'modal.save': 'Save',
        'title.error': 'Error', 'title.warning': 'Warning',

        'cap.help': 'Press the key combination now: Ctrl, Alt or Win plus a key (or F13–F24 on their own). Esc to cancel.',
        'cap.waiting': 'Waiting for keys...',
        'cap.warn': 'On Italian keyboards avoid Ctrl+Alt with E, è, +, ò, à: they act as AltGr (€ [ ] @ #) and you could no longer type those characters.',
        'cap.needMod': 'Use at least Ctrl, Alt or Win together with the key',

        'cfg.saved': 'Settings saved ✓', 'cfg.saveError': 'Save failed',
        'cfg.notSaved': 'Settings not saved: {err}',
        'pwd.notSaved': 'Password not saved in Credential Manager: {err}',
        'set.users': 'Users', 'set.endpoints': 'vCenter / Prism Central',
        'btn.add': 'Add', 'btn.remove': 'Remove', 'btn.edit': 'Edit', 'btn.import': 'Import from Chrome',
        'vc.userTag': '[User: {user}]', 'vc.checking': 'Checking...', 'vc.loginOk': 'Login successful',
        'user.new': 'New user', 'user.name': 'User name:', 'user.pwd': 'Password:',
        'user.placeholder': 'username@domain',
        'user.needBoth': 'Both user name and password are required.',
        'user.existsTitle': 'Existing user', 'user.pwdUpdated': 'Password of {user} updated.',
        'user.removedKeys': '{n} Easy Login keys of {user} were removed too.',
        'user.edit': 'Edit user', 'user.newPwd': 'New password (empty = unchanged):',
        'user.exists': 'User {user} already exists.', 'user.addFirst': 'Add a user first.',
        'vc.add': 'Add endpoint', 'vc.edit': 'Edit endpoint', 'vc.type': 'Type:',
        'vc.user': 'User:', 'vc.address': 'Address:', 'vc.addressPh': 'vcenter.domain or prism.domain',
        'imp.title': 'Import from Chrome', 'imp.none': 'No bookmarks found in the local Chrome profiles.',
        'imp.modalTitle': 'Import from Chrome bookmarks', 'imp.filter': 'Filter bookmarks...',
        'imp.noFolder': '(no folder)',
        'auto.start': 'Start with Windows', 'auto.admin': 'as administrator',
        'auto.startTitle': 'Starts at sign-in, hidden in the system tray. Also listed in Task Manager → Startup apps.',
        'auto.adminTitle': 'Needed to use Easy Login in windows running as administrator. Windows asks for consent once, when you turn the option on or off.',
        'auto.err': 'Could not change the startup setting: {err}',
        'upd.check': 'Notify me when a new version is out',
        'upd.checkTitle': 'At startup and every 12 hours asks GitHub whether a newer version exists',
        'set.trayHint': 'The X hides the window in the tray; to really quit: right-click the icon → Quit.',

        'el.hint': 'For each user in Settings you can assign three keys: one types the user name, one the password, one performs the full login (user, Tab, password, Enter). Put the cursor in the right field of any window and press the key. It also works with the window closed, as long as Wheris is in the system tray.',
        'el.colUser': 'User', 'el.colUserKey': 'Username key', 'el.colPassKey': 'Password key',
        'el.colLogin': 'Full login', 'el.colLoginTitle': 'Types user, Tab, password and presses Enter',
        'el.empty': 'No users yet: add one in the <b>Settings</b> tab.',
        'el.slotUser': 'Username key', 'el.slotPass': 'Password key', 'el.slotLogin': 'Full login key',
        'el.whatUser': 'the user name', 'el.whatPass': 'the password', 'el.whatLogin': 'the full login',
        'el.noPwd': 'No password saved for {user}', 'el.active': 'Active', 'el.none': 'No key',
        'el.assign': 'Assign', 'el.delete': 'Delete',
        'el.clash': '{keys} is already used for {what} of {user}.',

        'auth.text': 'Your vCenters reject the password of {user}{others}: it has probably expired. Scans with this user are paused to avoid locking the account.',
        'auth.others': ' (and {n} more users)', 'auth.fix': 'Update password',
        'upd.available': 'Wheris {latest} is available (you have {current}).',
        'upd.now': 'Update now', 'upd.notes': "What's new", 'upd.hide': 'Hide',
        'upd.downloading': 'Downloading Wheris {v}...', 'upd.progress': 'Downloading Wheris {v}: {pct}%',
        'upd.installed': 'Wheris {v} installed: restarting...', 'upd.failed': 'Update failed',
        'credits.by': 'Developed by',
    },
};

let current = 'it';

export function setLang(l) { current = l === 'en' ? 'en' : 'it'; document.documentElement.lang = current; }
export function getLang() { return current; }

// t('chiave', {var: valore}) → testo nella lingua in uso
export function t(key, vars = {}) {
    let s = dict[current][key] ?? dict.it[key] ?? key;
    for (const [k, v] of Object.entries(vars)) s = s.split('{' + k + '}').join(String(v));
    return s;
}

// applica le traduzioni agli elementi statici dell'HTML
export function applyStatic(root = document) {
    root.querySelectorAll('[data-i18n]').forEach(el => { el.textContent = t(el.dataset.i18n); });
    root.querySelectorAll('[data-i18n-html]').forEach(el => { el.innerHTML = t(el.dataset.i18nHtml); });
    root.querySelectorAll('[data-i18n-title]').forEach(el => { el.title = t(el.dataset.i18nTitle); });
    root.querySelectorAll('[data-i18n-placeholder]').forEach(el => { el.placeholder = t(el.dataset.i18nPlaceholder); });
}
