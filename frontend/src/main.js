import './style.css';
import {
    Search, GetConfig, SaveConfigData, SaveUserPassword,
    RemoveUserPassword, RenameUser, CheckEndpoint, GetChromeBookmarks,
    ApplyEasyLogins, SuspendHotkeys, HasPassword, GetAutostart, SetAutostart,
    CheckForUpdates, GetUpdateInfo, GetVersion, OpenURL, OpenSourceURL, RefreshInventory,
    LogFrontendError, InstallUpdate, GetStartupNotice, GetPasswordProblems
    , SetLanguage, ExportCSV
} from '../wailsjs/go/main/App';
import { EventsOn } from '../wailsjs/runtime/runtime';
import { t, setLang, getLang, applyStatic } from './i18n.js';

const $ = sel => document.querySelector(sel);

// errori dell'interfaccia nel log di Wheris (per l'assistenza)
window.addEventListener('error', e =>
    LogFrontendError(`${e.message} (${e.filename}:${e.lineno}:${e.colno})`));
window.addEventListener('unhandledrejection', e =>
    LogFrontendError('promessa rifiutata: ' + (e.reason && e.reason.stack || e.reason)));

const COLUMNS = [
    { key: 'name',            label: 'col.name' },
    { key: 'ip',              label: 'col.ip' },
    { key: 'vcenter',         label: 'col.source' },
    { key: 'cluster',         label: 'col.cluster' },
    { key: 'host',            label: 'col.host' },
    { key: 'state',           label: 'col.state' },
    { key: 'type',            label: 'col.os' },
    { key: 'cpu',             label: 'col.cpu' },
    { key: 'ram',             label: 'col.ram' },
    { key: 'allocated_space', label: 'col.space' },
    { key: 'datastore',       label: 'col.datastore' },
];
const GB_KEYS = new Set(['ram', 'allocated_space']);
// valori multipli (es. più IP o più datastore): uno per riga nella cella
const MULTI_KEYS = new Set(['ip', 'datastore']);

let rawResults = [];
let activeFilters = {};   // key -> { text, checked: Set|null }
let sortKey = null, sortAsc = true;

/* ═══ Tab switching ═══ */
document.querySelectorAll('.tab').forEach(tab => {
    tab.addEventListener('click', () => {
        document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
        document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
        tab.classList.add('active');
        $('#view-' + tab.dataset.view).classList.add('active');
        if (tab.dataset.view === 'easylogin') renderEasy();   // utenze sempre aggiornate
    });
});

/* ═══ Ricerca ═══ */
// L'inventario sta in memoria nel backend: la ricerca è istantanea quando è
// pronto; al primo avvio (o con un endpoint nuovo) si aspetta lo scaricamento.
let lastQuery = '';
let searching = false;

const timeLabel = ms => new Date(ms).toLocaleTimeString(getLang() === 'en' ? 'en-GB' : 'it-IT', { hour: '2-digit', minute: '2-digit' });

function setInventoryStatus(text) { $('#inventory-status').textContent = text; }

function setRefreshing(on) {
    $('#refresh-btn').disabled = on;
    $('#refresh-btn').classList.toggle('spinning', on);
}

$('#refresh-btn').addEventListener('click', () => {
    setRefreshing(true);
    setInventoryStatus(t('inv.refreshing'));
    RefreshInventory();   // a fine giro arriva "inventoryUpdated"
});

EventsOn('inventoryProgress', ({ done, total, vcenter }) => {
    if (searching) {   // la ricerca sta aspettando: barra di avanzamento
        const pct = total ? Math.round(done / total * 100) : 100;
        $('#progress-bar').style.width = pct + '%';
        $('#progress-label').textContent = t('inv.searchProgress', { done, total, host: vcenter });
    } else {
        setRefreshing(true);
        setInventoryStatus(t('inv.progress', { done, total }));
    }
});

// inventario aggiornato in background: se c'è una ricerca a video, si
// rifà sui dati nuovi mantenendo filtri e ordinamento
EventsOn('inventoryUpdated', async ms => {
    setRefreshing(false);
    setInventoryStatus(t('inv.updatedAt', { time: timeLabel(ms) }));
    if (lastQuery && !searching) {
        const res = await Search(lastQuery);
        rawResults = res.rows || [];
        renderTable();
    }
});

async function doSearch() {
    const query = $('#search-input').value.trim();
    if (!query) {
        $('#search-warning').classList.remove('hidden');
        return;
    }
    $('#search-warning').classList.add('hidden');

    const btn = $('#search-btn');
    btn.disabled = true;
    searching = true;
    // la barra compare solo se la risposta non è immediata (inventario non pronto)
    const slow = setTimeout(() => {
        $('#progress-bar').style.width = '0%';
        $('#progress-label').textContent = t('inv.downloading');
        $('#progress-wrap').classList.remove('hidden');
    }, 300);

    let res;
    try {
        res = await Search(query);
    } finally {
        clearTimeout(slow);
        $('#progress-wrap').classList.add('hidden');
        btn.disabled = false;
        searching = false;
    }
    lastQuery = query;
    rawResults = res.rows || [];
    activeFilters = {};
    renderTable();
    if (res.updatedAt) {
        setInventoryStatus(res.refreshing
            ? t('inv.staleRefreshing', { time: timeLabel(res.updatedAt) })
            : t('inv.updatedAt', { time: timeLabel(res.updatedAt) }));
    }
}
$('#search-btn').addEventListener('click', doSearch);
$('#search-input').addEventListener('keydown', e => { if (e.key === 'Enter') doSearch(); });
$('#search-input').addEventListener('input', () => $('#search-warning').classList.add('hidden'));

/* ═══ Tabella ═══ */
function displayValue(row, key) {
    let v = row[key] ?? '-';
    if (GB_KEYS.has(key) && v !== '-') v += ' GB';
    return v;
}

// per le colonne multi-valore ogni voce conta da sola (es. "a, b, c" → a, b, c)
function cellParts(row, key) {
    const v = String(row[key] ?? '-');
    return MULTI_KEYS.has(key) ? v.split(', ') : [v];
}

function filteredRows() {
    return rawResults.filter(row =>
        Object.entries(activeFilters).every(([key, f]) => {
            const v = String(row[key] ?? '-');
            if (f.text && !v.toLowerCase().includes(f.text.toLowerCase())) return false;
            if (f.checked && !cellParts(row, key).some(p => f.checked.has(p))) return false;
            return true;
        })
    );
}

function sortedRows(rows) {
    if (!sortKey) return rows;
    const numeric = rows.every(r => r[sortKey] === '-' || !isNaN(parseFloat(r[sortKey])));
    return [...rows].sort((a, b) => {
        let x = a[sortKey] ?? '-', y = b[sortKey] ?? '-';
        if (numeric) { x = parseFloat(x) || 0; y = parseFloat(y) || 0; }
        else { x = String(x).toLowerCase(); y = String(y).toLowerCase(); }
        return (x < y ? -1 : x > y ? 1 : 0) * (sortAsc ? 1 : -1);
    });
}

function renderHead() {
    const tr = $('#results-head');
    tr.innerHTML = '';
    COLUMNS.forEach(col => {
        const th = document.createElement('th');
        const inner = document.createElement('div');
        inner.className = 'th-inner';

        const label = document.createElement('span');
        label.textContent = t(col.label);
        if (sortKey === col.key) {
            const arrow = document.createElement('span');
            arrow.className = 'sort-arrow';
            arrow.textContent = sortAsc ? '▲' : '▼';
            label.append(' ', arrow);
        }
        label.addEventListener('click', () => {
            sortAsc = sortKey === col.key ? !sortAsc : true;
            sortKey = col.key;
            renderTable();
        });

        const fbtn = document.createElement('button');
        fbtn.className = 'filter-btn' + (activeFilters[col.key] ? ' active' : '');
        fbtn.textContent = '☰';
        fbtn.addEventListener('click', e => {
            e.stopPropagation();
            openFilterMenu(col.key, fbtn);
        });

        inner.append(label, fbtn);
        th.appendChild(inner);
        tr.appendChild(th);
    });
}

function renderTable() {
    renderHead();
    const rows = sortedRows(filteredRows());
    const tbody = $('#results-body');
    tbody.innerHTML = '';
    $('#empty-state').style.display = rows.length ? 'none' : 'block';

    const frag = document.createDocumentFragment();
    rows.forEach(row => {
        const tr = document.createElement('tr');
        if (row.is_error) tr.className = 'error-row';
        COLUMNS.forEach(col => {
            const td = document.createElement('td');
            const val = displayValue(row, col.key);
            if (col.key === 'vcenter' && row.ui_url) {
                // nome della sorgente com'è configurato, cliccabile verso la console
                const a = document.createElement('a');
                a.href = '#';
                a.className = 'src-link';
                a.textContent = val;
                a.title = row.ui_url.startsWith('vpxclient://')
                    ? t('src.openClient')
                    : t('src.openBrowser', { url: row.ui_url });
                a.addEventListener('click', async e => {
                    e.preventDefault();
                    const err = await OpenSourceURL(row.ui_url);
                    if (err) notify(t('src.openTitle'), err);
                });
                td.appendChild(a);
            } else if (MULTI_KEYS.has(col.key) && val.includes(', ')) {
                val.split(', ').forEach((part, idx) => {
                    if (idx) td.appendChild(document.createElement('br'));
                    td.appendChild(document.createTextNode(part));
                });
            } else {
                td.textContent = val;
            }
            tr.appendChild(td);
        });
        frag.appendChild(tr);
    });
    tbody.appendChild(frag);
}

/* ═══ Esportazione CSV ═══ */
// esporta le righe come sono a video (filtri e ordinamento compresi); i
// valori in GB vanno senza unità, che passa nell'intestazione
$('#export-btn').addEventListener('click', async () => {
    const rows = sortedRows(filteredRows());
    if (!rows.length) { await notify('CSV', t('csv.none')); return; }
    const headers = COLUMNS.map(c => t(c.label) + (GB_KEYS.has(c.key) ? ' (GB)' : ''));
    const values = rows.map(r => COLUMNS.map(c => String(r[c.key] ?? '-')));
    try {
        const path = await ExportCSV(headers, values);
        if (path) await notify(t('csv.doneTitle'), t('csv.done', { n: rows.length, file: path }));
    } catch (e) {
        await notify(t('title.error'), String(e));
    }
});

/* ═══ Filtro colonna ═══ */
let filterKey = null;

function openFilterMenu(key, anchor) {
    filterKey = key;
    const menu = $('#filter-menu');
    const current = activeFilters[key] || { text: '', checked: null };

    $('#filter-text').value = current.text;
    $('#filter-all').checked = true;

    const values = [...new Set(rawResults.flatMap(r => cellParts(r, key)))].sort();
    const box = $('#filter-options');
    box.innerHTML = '';
    values.forEach(v => {
        const label = document.createElement('label');
        label.className = 'check-row';
        const cb = document.createElement('input');
        cb.type = 'checkbox';
        cb.value = v;
        cb.checked = !current.checked || current.checked.has(v);
        label.append(cb, document.createTextNode(' ' + v));
        box.appendChild(label);
    });

    menu.classList.remove('hidden');
    const r = anchor.getBoundingClientRect();
    const w = 260;
    menu.style.left = Math.max(8, Math.min(r.right - w, window.innerWidth - w - 8)) + 'px';
    menu.style.top = (r.bottom + 4) + 'px';
    $('#filter-text').focus();
}

$('#filter-text').addEventListener('input', e => {
    const q = e.target.value.toLowerCase();
    $('#filter-options').querySelectorAll('.check-row').forEach(row => {
        row.style.display = row.textContent.toLowerCase().includes(q) ? '' : 'none';
    });
});

$('#filter-all').addEventListener('change', e => {
    $('#filter-options').querySelectorAll('input').forEach(cb => cb.checked = e.target.checked);
});

$('#filter-apply').addEventListener('click', () => {
    const checked = new Set(
        [...$('#filter-options').querySelectorAll('input:checked')].map(cb => cb.value)
    );
    const total = $('#filter-options').querySelectorAll('input').length;
    activeFilters[filterKey] = {
        text: $('#filter-text').value,
        checked: checked.size === total ? null : checked,
    };
    if (!activeFilters[filterKey].text && !activeFilters[filterKey].checked)
        delete activeFilters[filterKey];
    closeFilterMenu();
    renderTable();
});

$('#filter-reset').addEventListener('click', () => {
    delete activeFilters[filterKey];
    closeFilterMenu();
    renderTable();
});

function closeFilterMenu() { $('#filter-menu').classList.add('hidden'); }

document.addEventListener('mousedown', e => {
    if (!$('#filter-menu').classList.contains('hidden') &&
        !$('#filter-menu').contains(e.target)) closeFilterMenu();
});

/* ═══ Cattura combinazione di tasti ═══ */
// codici dei tasti (KeyboardEvent.code) → virtual key di Windows
function codeToVK(code) {
    let m;
    if ((m = code.match(/^Key([A-Z])$/))) return m[1].charCodeAt(0);
    if ((m = code.match(/^Digit(\d)$/))) return 0x30 + +m[1];
    if ((m = code.match(/^Numpad(\d)$/))) return 0x60 + +m[1];
    if ((m = code.match(/^F(\d{1,2})$/)) && +m[1] >= 1 && +m[1] <= 24) return 0x6F + +m[1];
    return {
        Space: 0x20, PageUp: 0x21, PageDown: 0x22, End: 0x23, Home: 0x24,
        ArrowLeft: 0x25, ArrowUp: 0x26, ArrowRight: 0x27, ArrowDown: 0x28,
        Insert: 0x2D, Delete: 0x2E, Pause: 0x13, ScrollLock: 0x91,
        Semicolon: 0xBA, Equal: 0xBB, Comma: 0xBC, Minus: 0xBD, Period: 0xBE,
        Slash: 0xBF, Backquote: 0xC0, BracketLeft: 0xDB, Backslash: 0xDC,
        BracketRight: 0xDD, Quote: 0xDE, IntlBackslash: 0xE2,
        NumpadMultiply: 0x6A, NumpadAdd: 0x6B, NumpadSubtract: 0x6D,
        NumpadDecimal: 0x6E, NumpadDivide: 0x6F,
    }[code] || 0;
}

const MOD = { alt: 1, ctrl: 2, shift: 4, win: 8 };

function modsLabel(mods) {
    return [[MOD.ctrl, 'Ctrl'], [MOD.alt, 'Alt'], [MOD.shift, 'Shift'], [MOD.win, 'Win']]
        .filter(([b]) => mods & b).map(([, n]) => n);
}

function keyLabel(e) {
    if (/^Key[A-Z]$/.test(e.code)) return e.code.slice(3);
    if (/^Digit\d$/.test(e.code)) return e.code.slice(5);
    if (/^Numpad\d$/.test(e.code)) return 'Num' + e.code.slice(6);
    return e.key.length === 1 ? e.key.toUpperCase() : e.code;
}

// captureHotkey apre una finestra che aspetta la combinazione premuta (niente
// campi di testo) e restituisce {mods, vk, label}, o null se annullata.
function captureHotkey(title, current) {
    return new Promise(async resolve => {
        // le combinazioni globali vanno spente, altrimenti Windows intercetta
        // quella già registrata e la finestra non la vede
        await SuspendHotkeys(true);

        $('#modal-title').textContent = title;
        const body = $('#modal-body');
        body.innerHTML = '';
        const help = document.createElement('div');
        help.className = 'hint';
        help.textContent = t('cap.help');
        const display = document.createElement('div');
        display.className = 'capture-display';
        display.textContent = current ? current.label : t('cap.waiting');
        const warn = document.createElement('div');
        warn.className = 'hint';
        warn.textContent = t('cap.warn');
        body.append(help, display, warn);

        let hk = null;
        const ok = $('#modal-ok');
        ok.textContent = t('modal.save');
        ok.disabled = true;
        $('#modal-backdrop').classList.remove('hidden');

        const onKey = e => {
            e.preventDefault();
            e.stopPropagation();
            const mods = (e.altKey ? MOD.alt : 0) | (e.ctrlKey ? MOD.ctrl : 0) |
                         (e.shiftKey ? MOD.shift : 0) | (e.metaKey ? MOD.win : 0);
            if (e.key === 'Escape' && !mods) { finish(null); return; }
            // keyCode in WebView2 è il virtual key di Windows del layout in uso
            // (ù sulla tastiera italiana = VK_OEM_2); la tabella per e.code
            // segue il layout americano e resta solo come riserva
            const MODIFIER_CODES = [16, 17, 18, 91, 92, 93, 225];
            const vk = e.keyCode && e.keyCode !== 229 && !MODIFIER_CODES.includes(e.keyCode)
                ? e.keyCode
                : (MODIFIER_CODES.includes(e.keyCode) ? 0 : codeToVK(e.code));
            display.classList.remove('invalid');
            if (!vk) {   // solo modificatori, per ora
                display.textContent = modsLabel(mods).map(s => s + ' + ').join('') + '...';
                return;
            }
            const isHighF = vk >= 0x7C && vk <= 0x87;
            if (!(mods & (MOD.ctrl | MOD.alt | MOD.win)) && !isHighF) {
                display.textContent = t('cap.needMod');
                display.classList.add('invalid');
                return;
            }
            hk = { mods, vk, label: [...modsLabel(mods), keyLabel(e)].join('+') };
            display.textContent = hk.label;
            ok.disabled = false;
        };
        window.addEventListener('keydown', onKey, true);

        const finish = async result => {
            window.removeEventListener('keydown', onKey, true);
            $('#modal-backdrop').classList.add('hidden');
            ok.textContent = t('modal.ok');
            ok.disabled = false;
            ok.onclick = $('#modal-cancel').onclick = null;
            await SuspendHotkeys(false);   // prima di salvare e riregistrare
            resolve(result);
        };
        ok.onclick = () => finish(hk);
        $('#modal-cancel').onclick = () => finish(null);
    });
}

/* ═══ Modale generica ═══ */
function promptModal(title, fields) {
    return new Promise(resolve => {
        $('#modal-title').textContent = title;
        const body = $('#modal-body');
        body.innerHTML = '';
        const inputs = {};

        fields.forEach(f => {
            if (f.type === 'checkbox') {
                const row = document.createElement('label');
                row.className = 'check-row';
                const cb = document.createElement('input');
                cb.type = 'checkbox';
                cb.checked = !!f.value;
                row.append(cb, document.createTextNode(' ' + f.label));
                body.appendChild(row);
                inputs[f.name] = cb;
                return;
            }
            const label = document.createElement('label');
            label.textContent = f.label;
            body.appendChild(label);
            if (f.type === 'info') return;   // solo testo, nessun campo
            let input;
            if (f.type === 'select') {
                input = document.createElement('select');
                f.options.forEach(o => {
                    const opt = document.createElement('option');
                    opt.value = opt.textContent = o;
                    input.appendChild(opt);
                });
                if (f.value) input.value = f.value;
            } else {
                input = document.createElement('input');
                input.type = f.type || 'text';
                input.value = f.value || '';
                input.placeholder = f.placeholder || '';
            }
            input.name = f.name;
            body.appendChild(input);
            if (f.hint) {
                const h = document.createElement('div');
                h.className = 'hint';
                h.textContent = f.hint;
                body.appendChild(h);
            }
            inputs[f.name] = input;
        });

        $('#modal-backdrop').classList.remove('hidden');
        const first = body.querySelector('input, select');
        if (first) first.focus();

        const valueOf = el => el.type === 'checkbox' ? el.checked : el.value;
        const done = result => {
            $('#modal-backdrop').classList.add('hidden');
            $('#modal-ok').onclick = $('#modal-cancel').onclick = null;
            body.onkeydown = null;
            resolve(result);
        };
        $('#modal-ok').onclick = () =>
            done(Object.fromEntries(Object.entries(inputs).map(([k, el]) => [k, valueOf(el)])));
        $('#modal-cancel').onclick = () => done(null);
        body.onkeydown = e => { if (e.key === 'Enter') $('#modal-ok').click(); };
    });
}

const notify = (title, msg) => promptModal(title, [{ name: '_', label: msg, type: 'info' }]);

/* ═══ Configurazione ═══ */
let cfg = { users_vcenters: {}, users_prisms: {}, easy_logins: [], disable_update_check: false, language: '' };

// Ogni modifica viene salvata subito: prima utenze e vCenter restavano solo
// in memoria finché non si premeva "Salva Configurazione", e chiudendo l'app
// l'utenza spariva (mentre la password restava orfana nel Credential Manager).
let saveTimer = null;
async function persist(statusSel = '#save-status') {
    const status = $(statusSel);
    let ok = true;
    try {
        await SaveConfigData(cfg);
        status.textContent = t('cfg.saved');
        status.className = 'save-status ok';
    } catch (e) {
        ok = false;
        status.textContent = t('cfg.saveError');
        status.className = 'save-status err';
        await notify(t('title.error'), t('cfg.notSaved', { err: e }));
    }
    clearTimeout(saveTimer);
    saveTimer = setTimeout(() => { status.textContent = ''; }, 2500);
    return ok;
}

async function savePassword(user, pwd) {
    try {
        await SaveUserPassword(user, pwd);
        refreshPasswordBanner();   // password nuova: avviso tolto, scansioni riattivate
        return true;
    } catch (e) {
        await notify(t('title.error'), t('pwd.notSaved', { err: e }));
        return false;
    }
}
let selectedUser = null;
let selectedVc = null;   // { user, host, kind }

const KIND_LABELS = { vcenter: 'vCenter', prism: 'Prism Central' };
const kindFromLabel = label => label === 'Prism Central' ? 'prism' : 'vcenter';
const mapFor = kind => kind === 'prism' ? cfg.users_prisms : cfg.users_vcenters;
const allUsers = () =>
    [...new Set([...Object.keys(cfg.users_vcenters), ...Object.keys(cfg.users_prisms)])];

function renderUsers() {
    const ul = $('#user-list');
    ul.innerHTML = '';
    allUsers().forEach(user => {
        const li = document.createElement('li');
        li.textContent = user;
        if (user === selectedUser) li.classList.add('selected');
        li.addEventListener('click', () => { selectedUser = user; renderUsers(); });
        ul.appendChild(li);
    });
}

function renderVcenters(checkStatus = true) {
    const ul = $('#vc-list');
    ul.innerHTML = '';
    for (const kind of ['vcenter', 'prism']) {
        Object.entries(mapFor(kind)).forEach(([user, hosts]) => {
            hosts.forEach(host => {
                const li = document.createElement('li');
                const dot = document.createElement('span');
                dot.className = 'status-dot';
                dot.dataset.host = host;
                dot.dataset.kind = kind;
                const name = document.createElement('span');
                name.textContent = host;
                const badge = document.createElement('span');
                badge.className = 'vc-kind ' + kind;
                badge.textContent = KIND_LABELS[kind];
                const u = document.createElement('span');
                u.className = 'vc-user';
                u.textContent = t('vc.userTag', { user });
                li.append(dot, name, badge, u);
                if (selectedVc && selectedVc.user === user &&
                    selectedVc.host === host && selectedVc.kind === kind)
                    li.classList.add('selected');
                li.addEventListener('click', () => {
                    selectedVc = { user, host, kind };
                    renderVcenters(false);
                });
                ul.appendChild(li);

                if (checkStatus) {
                    dot.title = t('vc.checking');
                    CheckEndpoint(host, user, kind).then(err => {
                        ul.querySelectorAll(
                            `.status-dot[data-host="${CSS.escape(host)}"][data-kind="${kind}"]`
                        ).forEach(d => {
                            d.classList.add(err ? 'err' : 'ok');
                            d.title = err || t('vc.loginOk');
                        });
                    });
                }
            });
        });
    }
}

/* Utenze */
$('#user-add').addEventListener('click', async () => {
    const res = await promptModal(t('user.new'), [
        { name: 'user', label: t('user.name'), placeholder: t('user.placeholder') },
        { name: 'pwd', label: t('user.pwd'), type: 'password' },
    ]);
    if (!res) return;
    const user = res.user.trim();
    if (!user || !res.pwd) {
        await notify(t('title.warning'), t('user.needBoth'));
        return;
    }
    const exists = allUsers().includes(user);
    if (!await savePassword(user, res.pwd)) return;
    if (exists) {
        // prima veniva ignorato in silenzio: ora aggiorna la password
        await notify(t('user.existsTitle'), t('user.pwdUpdated', { user }));
    } else {
        cfg.users_vcenters[user] = [];
        cfg.users_prisms[user] = [];
        await persist();
        renderEasy();   // la nuova utenza compare anche in Easy Login
    }
    selectedUser = user;
    renderUsers();
    renderVcenters();
});

$('#user-remove').addEventListener('click', async () => {
    if (!selectedUser) return;
    const removed = selectedUser;
    const easyCount = cfg.easy_logins.filter(e => e.user === removed).length;
    RemoveUserPassword(removed);
    delete cfg.users_vcenters[removed];
    delete cfg.users_prisms[removed];
    // senza utenza le sue combinazioni Easy Login non hanno più senso
    cfg.easy_logins = cfg.easy_logins.filter(e => e.user !== removed);
    selectedUser = null;
    await persist();
    await applyEasy();
    if (easyCount) {
        await notify('Easy Login', t('user.removedKeys', { n: easyCount, user: removed }));
    }
    renderUsers();
    renderVcenters();
});

$('#user-edit').addEventListener('click', async () => {
    if (!selectedUser) return;
    const res = await promptModal(t('user.edit'), [
        { name: 'user', label: t('user.name'), value: selectedUser },
        { name: 'pwd', label: t('user.newPwd'), type: 'password' },
    ]);
    if (!res) return;
    const newUser = res.user.trim();
    if (newUser && newUser !== selectedUser) {
        if (allUsers().includes(newUser)) {
            await notify(t('title.warning'), t('user.exists', { user: newUser }));
            return;
        }
        for (const m of [cfg.users_vcenters, cfg.users_prisms]) {
            m[newUser] = m[selectedUser] || [];
            delete m[selectedUser];
        }
        cfg.easy_logins.forEach(e => { if (e.user === selectedUser) e.user = newUser; });
        await RenameUser(selectedUser, newUser);
        selectedUser = newUser;
        await persist();
        await applyEasy();
    }
    if (res.pwd) await savePassword(selectedUser, res.pwd);
    renderUsers();
    renderVcenters();
});

/* vCenter / Prism Central */
function addEndpoint(kind, user, host) {
    const m = mapFor(kind);
    if (!m[user]) m[user] = [];
    if (!m[user].includes(host)) m[user].push(host);
}

$('#vc-add').addEventListener('click', async () => {
    const users = allUsers();
    if (!users.length) { await notify(t('title.warning'), t('user.addFirst')); return; }
    const res = await promptModal(t('vc.add'), [
        { name: 'kind', label: t('vc.type'), type: 'select', options: Object.values(KIND_LABELS) },
        { name: 'user', label: t('vc.user'), type: 'select', options: users },
        { name: 'host', label: t('vc.address'), placeholder: t('vc.addressPh') },
    ]);
    if (res && res.host.trim()) {
        addEndpoint(kindFromLabel(res.kind), res.user, res.host.trim());
        await persist();
        renderVcenters();
    }
});

$('#vc-remove').addEventListener('click', async () => {
    if (!selectedVc) return;
    const { user, host, kind } = selectedVc;
    const m = mapFor(kind);
    m[user] = (m[user] || []).filter(h => h !== host);
    selectedVc = null;
    await persist();
    renderVcenters();
});

$('#vc-edit').addEventListener('click', async () => {
    if (!selectedVc) return;
    const { user, host, kind } = selectedVc;
    const res = await promptModal(t('vc.edit'), [
        { name: 'host', label: t('vc.address'), value: host },
        { name: 'kind', label: t('vc.type'), type: 'select', options: Object.values(KIND_LABELS), value: KIND_LABELS[kind] },
        { name: 'user', label: t('vc.user'), type: 'select', options: allUsers(), value: user },
    ]);
    if (!res || !res.host.trim()) return;
    const m = mapFor(kind);
    m[user] = (m[user] || []).filter(h => h !== host);
    const newKind = kindFromLabel(res.kind);
    addEndpoint(newKind, res.user, res.host.trim());
    selectedVc = { user: res.user, host: res.host.trim(), kind: newKind };
    await persist();
    renderVcenters();
});

/* Import da segnalibri Chrome */
$('#vc-import').addEventListener('click', async () => {
    const users = allUsers();
    if (!users.length) { await notify(t('title.warning'), t('user.addFirst')); return; }

    const bookmarks = await GetChromeBookmarks() || [];
    if (!bookmarks.length) {
        await notify(t('imp.title'), t('imp.none'));
        return;
    }

    $('#modal-title').textContent = t('imp.modalTitle');
    const body = $('#modal-body');
    body.innerHTML = '';

    const mkLabel = txt => { const l = document.createElement('label'); l.textContent = txt; return l; };
    const kindSel = document.createElement('select');
    Object.values(KIND_LABELS).forEach(o => kindSel.add(new Option(o, o)));
    const userSel = document.createElement('select');
    users.forEach(o => userSel.add(new Option(o, o)));

    const filter = document.createElement('input');
    filter.type = 'text';
    filter.placeholder = t('imp.filter');

    const list = document.createElement('div');
    list.className = 'import-list';

    // raggruppa per cartella di Chrome
    const groups = new Map();
    bookmarks.forEach(b => {
        const key = b.folder || t('imp.noFolder');
        if (!groups.has(key)) groups.set(key, []);
        groups.get(key).push(b);
    });

    groups.forEach((items, folder) => {
        const folderRow = document.createElement('label');
        folderRow.className = 'check-row import-folder';
        const folderCb = document.createElement('input');
        folderCb.type = 'checkbox';
        const folderName = document.createElement('span');
        folderName.textContent = `📁 ${folder}`;
        folderRow.append(folderCb, folderName);
        list.appendChild(folderRow);

        const childCbs = [];
        items.forEach(b => {
            const row = document.createElement('label');
            row.className = 'check-row import-item';
            const cb = document.createElement('input');
            cb.type = 'checkbox';
            cb.value = b.host;
            const txt = document.createElement('span');
            txt.append(b.name + ' ');
            const hostSpan = document.createElement('span');
            hostSpan.className = 'import-host';
            hostSpan.textContent = `(${b.host})`;
            txt.appendChild(hostSpan);
            row.append(cb, txt);
            list.appendChild(row);
            childCbs.push(cb);

            cb.addEventListener('change', () => {
                folderCb.checked = childCbs.every(c => c.checked);
            });
        });

        // la checkbox della cartella seleziona/deseleziona tutto il gruppo
        folderCb.addEventListener('change', () => {
            childCbs.forEach(c => { c.checked = folderCb.checked; });
        });
    });

    filter.addEventListener('input', () => {
        const q = filter.value.toLowerCase();
        let currentFolderMatches = false;
        list.querySelectorAll('.check-row').forEach(row => {
            if (row.classList.contains('import-folder')) {
                currentFolderMatches = row.textContent.toLowerCase().includes(q);
                row.style.display = '';
            } else {
                row.style.display =
                    (currentFolderMatches || row.textContent.toLowerCase().includes(q)) ? '' : 'none';
            }
        });
        // nasconde le cartelle rimaste senza figli visibili
        list.querySelectorAll('.import-folder').forEach(fr => {
            let el = fr.nextElementSibling, any = false;
            while (el && !el.classList.contains('import-folder')) {
                if (el.style.display !== 'none') { any = true; break; }
                el = el.nextElementSibling;
            }
            fr.style.display = any ? '' : 'none';
        });
    });

    body.append(mkLabel(t('vc.type')), kindSel, mkLabel(t('vc.user')), userSel, filter, list);
    $('#modal-backdrop').classList.remove('hidden');
    filter.focus();

    const done = () => {
        $('#modal-backdrop').classList.add('hidden');
        $('#modal-ok').onclick = $('#modal-cancel').onclick = null;
    };
    $('#modal-ok').onclick = async () => {
        const kind = kindFromLabel(kindSel.value);
        list.querySelectorAll('.import-item input:checked').forEach(cb =>
            addEndpoint(kind, userSel.value, cb.value));
        done();
        await persist();
        renderVcenters();
    };
    $('#modal-cancel').onclick = done;
});

/* Avvio con Windows: "off" | "normal" (shell:startup) | "admin" (operazione pianificata) */
function showAutostart(mode) {
    $('#autostart').checked = mode !== 'off';
    $('#autostart-admin').checked = mode === 'admin';
    $('#autostart-admin').disabled = mode === 'off';
    $('#autostart-admin-row').classList.toggle('disabled', mode === 'off');
}

async function changeAutostart() {
    const mode = !$('#autostart').checked ? 'off'
        : $('#autostart-admin').checked ? 'admin' : 'normal';
    $('#autostart').disabled = $('#autostart-admin').disabled = true;   // durante il prompt UAC
    try {
        await SetAutostart(mode);
    } catch (err) {
        await notify(t('title.error'), t('auto.err', { err }));
    } finally {
        $('#autostart').disabled = false;
        showAutostart(await GetAutostart());   // lo stato vero, anche dopo un errore
    }
}
$('#autostart').addEventListener('change', changeAutostart);
$('#autostart-admin').addEventListener('change', changeAutostart);

/* ═══ Easy Login ═══ */
// Per ogni utenza della Configurazione due tasti: uno scrive l'utenza,
// l'altro la password. Ogni tasto si assegna premendolo (Assegna/Modifica)
// e si toglie con Elimina.
const SLOTS = [
    { mode: 'user', title: 'el.slotUser', what: 'el.whatUser' },
    { mode: 'pass', title: 'el.slotPass', what: 'el.whatPass' },
    { mode: 'login', title: 'el.slotLogin', what: 'el.whatLogin' },
];
const slotOf = mode => SLOTS.find(s => s.mode === mode) || SLOTS[0];
let easyErrors = [];   // per indice in cfg.easy_logins: "" = attiva, altrimenti il motivo

// Voci delle versioni precedenti: "Utente + Tab + Password" diventa il tasto
// per l'utente; via le voci doppie e quelle di utenze non più configurate.
function normalizeEasyLogins() {
    const users = new Set(allUsers());
    const seen = new Set();
    const out = [];
    for (const e of cfg.easy_logins) {
        const mode = e.mode === 'pass' || e.mode === 'login' ? e.mode : 'user';
        const key = e.user + '|' + mode;
        if (!users.has(e.user) || seen.has(key)) continue;
        seen.add(key);
        out.push({ ...e, mode, enter: mode === e.mode ? !!e.enter : false });
    }
    const changed = JSON.stringify(out) !== JSON.stringify(cfg.easy_logins);
    cfg.easy_logins = out;
    return changed;
}

async function applyEasy() {
    easyErrors = await ApplyEasyLogins() || [];
    await renderEasy();
}

const findSlot = (user, mode) => cfg.easy_logins.findIndex(e => e.user === user && e.mode === mode);

async function renderEasy() {
    const users = allUsers();
    const hasPwd = Object.fromEntries(await Promise.all(users.map(async u => [u, await HasPassword(u)])));
    const tbody = $('#el-body');
    tbody.innerHTML = '';
    $('#el-empty').style.display = users.length ? 'none' : 'block';
    $('#el-table').style.display = users.length ? '' : 'none';

    for (const user of users) {
        const tr = document.createElement('tr');
        const tdUser = document.createElement('td');
        tdUser.className = 'el-user';
        tdUser.textContent = user;
        tr.appendChild(tdUser);

        for (const slot of SLOTS) {
            const td = document.createElement('td');
            const cell = document.createElement('div');
            cell.className = 'el-slot';
            const i = findSlot(user, slot.mode);
            const entry = i >= 0 ? cfg.easy_logins[i] : null;

            if (entry) {
                const dot = document.createElement('span');
                dot.className = 'status-dot';
                let err = easyErrors[i] || '';
                if (!err && slot.mode !== 'user' && !hasPwd[user]) err = t('el.noPwd', { user });
                dot.classList.add(err ? 'err' : 'ok');
                dot.title = err || t('el.active');
                const kbd = document.createElement('span');
                kbd.className = 'kbd';
                kbd.textContent = entry.keys;
                cell.append(dot, kbd);
            } else {
                const none = document.createElement('span');
                none.className = 'el-none';
                none.textContent = t('el.none');
                cell.appendChild(none);
            }

            const assign = document.createElement('button');
            assign.className = entry ? 'btn-secondary btn-small' : 'btn-primary btn-small';
            assign.textContent = entry ? t('btn.edit') : t('el.assign');
            assign.addEventListener('click', () => assignSlot(user, slot));
            cell.appendChild(assign);

            if (entry) {
                const del = document.createElement('button');
                del.className = 'btn-secondary btn-small';
                del.textContent = t('el.delete');
                del.addEventListener('click', () => deleteSlot(user, slot));
                cell.appendChild(del);
            }
            td.appendChild(cell);
            tr.appendChild(td);
        }
        tbody.appendChild(tr);
    }
}

async function assignSlot(user, slot) {
    const i = findSlot(user, slot.mode);
    const current = i >= 0 ? { label: cfg.easy_logins[i].keys } : null;
    const hk = await captureHotkey(`${t(slot.title)} · ${user}`, current);
    if (!hk) return;
    const clash = cfg.easy_logins.find((e, j) => j !== i && e.mods === hk.mods && e.vk === hk.vk);
    if (clash) {
        await notify(t('title.warning'), t('el.clash', { keys: hk.label, what: t(slotOf(clash.mode).what), user: clash.user }));
        return;
    }
    const entry = { user, mode: slot.mode, mods: hk.mods, vk: hk.vk, keys: hk.label, enter: false };
    if (i >= 0) cfg.easy_logins[i] = entry; else cfg.easy_logins.push(entry);
    await persist('#el-status');
    await applyEasy();
}

async function deleteSlot(user, slot) {
    const i = findSlot(user, slot.mode);
    if (i < 0) return;
    cfg.easy_logins.splice(i, 1);
    await persist('#el-status');
    await applyEasy();
}

/* ═══ Password rifiutata ═══ */
// Se i vCenter rifiutano la password di un'utenza (di solito perché è
// scaduta) il backend sospende le scansioni con quell'utenza e avvisa qui.
let authUser = null;

async function refreshPasswordBanner() {
    const problems = await GetPasswordProblems() || [];
    if (!problems.length) {
        authUser = null;
        $('#auth-banner').classList.add('hidden');
        return;
    }
    authUser = problems[0].user;
    const others = problems.length > 1 ? t('auth.others', { n: problems.length - 1 }) : '';
    $('#auth-text').textContent = t('auth.text', { user: authUser, others });
    $('#auth-banner').classList.remove('hidden');
}

// apre la modifica dell'utenza nel tab Configurazione
function openPasswordEdit(user) {
    document.querySelector('.tab[data-view="settings"]').click();
    selectedUser = user;
    renderUsers();
    $('#user-edit').click();
}

EventsOn('passwordRejected', () => refreshPasswordBanner());
EventsOn('editPassword', user => openPasswordEdit(user));
$('#auth-fix').addEventListener('click', () => authUser && openPasswordEdit(authUser));

/* ═══ Aggiornamenti ═══ */
let updateInfo = null;

function showUpdate(info) {
    if (!info || !info.available || cfg.disable_update_check) return;
    updateInfo = info;
    $('#update-text').textContent = t('upd.available', { latest: info.latest, current: info.current });
    $('#update-banner').classList.remove('hidden');
}
EventsOn('updateAvailable', showUpdate);

// "Aggiorna ora": il backend scarica, verifica, sostituisce l'exe e riavvia
let updating = false;
EventsOn('updateProgress', pct => {
    if (updating) $('#update-text').textContent = t('upd.progress', { v: updateInfo.latest, pct });
});
$('#update-download').addEventListener('click', async () => {
    if (!updateInfo || updating) return;
    updating = true;
    const btn = $('#update-download');
    btn.disabled = true;
    $('#update-text').textContent = t('upd.downloading', { v: updateInfo.latest });
    const err = await InstallUpdate();
    if (err) {
        updating = false;
        btn.disabled = false;
        showUpdate(updateInfo);
        await notify(t('upd.failed'), err);
        return;
    }
    $('#update-text').textContent = t('upd.installed', { v: updateInfo.latest });
});
$('#update-notes').addEventListener('click', () => updateInfo && OpenURL(updateInfo.pageUrl));
$('#update-close').addEventListener('click', () => $('#update-banner').classList.add('hidden'));

$('#check-updates').addEventListener('change', async e => {
    cfg.disable_update_check = !e.target.checked;
    await persist();
    if (cfg.disable_update_check) $('#update-banner').classList.add('hidden');
    else showUpdate(await CheckForUpdates());
});

/* ═══ Lingua ═══ */
// Al primo avvio si sceglie la lingua (italiano preselezionato); si cambia poi
// in Configurazione. Il cambio ricarica l'interfaccia.
function chooseLanguage() {
    return new Promise(resolve => {
        $('#modal-title').textContent = t('lang.title');
        const body = $('#modal-body');
        body.innerHTML = '';
        const sel = document.createElement('select');
        sel.add(new Option('Italiano', 'it'));
        sel.add(new Option('English', 'en'));
        sel.value = 'it';
        const help = document.createElement('div');
        help.className = 'hint';
        help.textContent = 'Puoi cambiarla in qualsiasi momento in Configurazione · You can change it at any time in Settings.';
        body.append(sel, help);
        $('#modal-cancel').classList.add('hidden');
        $('#modal-backdrop').classList.remove('hidden');
        sel.focus();
        $('#modal-ok').onclick = async () => {
            $('#modal-backdrop').classList.add('hidden');
            $('#modal-cancel').classList.remove('hidden');
            $('#modal-ok').onclick = null;
            await SetLanguage(sel.value);
            cfg.language = sel.value;
            setLang(sel.value);
            applyStatic();
            $('#lang-select').value = sel.value;
            resolve();
        };
    });
}

$('#lang-select').addEventListener('change', async e => {
    await SetLanguage(e.target.value);
    location.reload();
});

/* ═══ Crediti ═══ */
$('#linkedin-btn').addEventListener('click', () =>
    OpenURL('https://www.linkedin.com/in/alessio-sacconi-472857234/'));

/* ═══ Avvio ═══ */
(async () => {
    const loaded = await GetConfig();
    cfg = {
        users_vcenters: (loaded && loaded.users_vcenters) || {},
        users_prisms: (loaded && loaded.users_prisms) || {},
        easy_logins: (loaded && loaded.easy_logins) || [],
        disable_update_check: !!(loaded && loaded.disable_update_check),
        language: (loaded && loaded.language) || '',
    };
    setLang(cfg.language);
    applyStatic();
    $('#lang-select').value = getLang();
    if (!cfg.language) await chooseLanguage();   // primo avvio
    showAutostart(await GetAutostart());
    $('#check-updates').checked = !cfg.disable_update_check;
    $('#app-version').textContent = 'v' + await GetVersion();
    showUpdate(await GetUpdateInfo());   // se il controllo è già arrivato prima della pagina
    const notice = await GetStartupNotice();   // es. "aggiornato alla versione 1.7.0"
    if (notice) {
        $('#update-text').textContent = notice + ' ✓';
        $('#update-download').classList.add('hidden');
        $('#update-banner').classList.remove('hidden');
        setTimeout(() => {
            $('#update-banner').classList.add('hidden');
            $('#update-download').classList.remove('hidden');
        }, 8000);
    }
    renderUsers();
    renderVcenters();
    renderHead();
    refreshPasswordBanner();   // se la scansione ha già trovato una password rifiutata
    if (normalizeEasyLogins()) await persist('#el-status');   // voci delle versioni precedenti
    await applyEasy();
})();
