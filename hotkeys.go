package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Combinazioni di tasti globali con RegisterHotKey. Windows consegna
// WM_HOTKEY al thread che le ha registrate, quindi c'è un thread dedicato
// con il suo ciclo di messaggi: registrazioni e cancellazioni gli vengono
// passate come funzioni da eseguire lì.

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	procRegisterHotKey   = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey = user32.NewProc("UnregisterHotKey")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procPeekMessageW     = user32.NewProc("PeekMessageW")
	procPostThreadMsgW   = user32.NewProc("PostThreadMessageW")
	procSendInput        = user32.NewProc("SendInput")
	procGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

const (
	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000

	wmHotkey = 0x0312
	wmRun    = 0x8001 // WM_APP+1: "esegui le richieste in coda"
)

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      struct{ x, y int32 }
	private uint32
}

type Hotkey struct {
	Mods uint32 `json:"mods"`
	VK   uint32 `json:"vk"`
}

type hotkeyManager struct {
	threadID uint32
	reqs     chan func()
	onPress  func(index int)

	mu        sync.Mutex
	keys      []Hotkey // indice = id-1
	suspended bool
}

func newHotkeyManager(onPress func(index int)) *hotkeyManager {
	m := &hotkeyManager{reqs: make(chan func(), 16), onPress: onPress}
	ready := make(chan struct{})
	go m.loop(ready)
	<-ready
	return m
}

func (m *hotkeyManager) loop(ready chan struct{}) {
	runtime.LockOSThread()
	m.threadID = windows.GetCurrentThreadId()

	// crea la coda messaggi del thread prima che qualcuno ci scriva
	var msg winMsg
	procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
	close(ready)

	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		switch msg.message {
		case wmHotkey:
			if id := int(msg.wParam); id >= 1 {
				go m.onPress(id - 1)
			}
		case wmRun:
			for done := false; !done; {
				select {
				case f := <-m.reqs:
					f()
				default:
					done = true
				}
			}
		}
	}
}

// run esegue f sul thread delle hotkey e ne aspetta la fine.
func (m *hotkeyManager) run(f func()) {
	done := make(chan struct{})
	m.reqs <- func() { f(); close(done) }
	procPostThreadMsgW.Call(uintptr(m.threadID), wmRun, 0, 0)
	<-done
}

// Set sostituisce tutte le combinazioni. Restituisce, per ognuna, ""
// se è attiva o il motivo per cui Windows l'ha rifiutata.
func (m *hotkeyManager) Set(keys []Hotkey) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := m.keys
	m.keys = keys
	var errs []string
	m.run(func() {
		unregisterAll(len(old))
		if !m.suspended {
			errs = registerAll(keys)
		}
	})
	if errs == nil {
		errs = make([]string, len(keys))
	}
	return errs
}

// Suspend disattiva temporaneamente le combinazioni (mentre se ne registra
// una nuova nell'app, altrimenti Windows se la tiene e l'app non la vede).
func (m *hotkeyManager) Suspend(s bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.suspended == s {
		return
	}
	m.suspended = s
	m.run(func() {
		if s {
			unregisterAll(len(m.keys))
		} else {
			registerAll(m.keys)
		}
	})
}

func unregisterAll(n int) {
	for id := 1; id <= n; id++ {
		procUnregisterHotKey.Call(0, uintptr(id))
	}
}

func registerAll(keys []Hotkey) []string {
	errs := make([]string, len(keys))
	for i, k := range keys {
		if k.VK == 0 {
			errs[i] = tr("hk.missing")
			continue
		}
		r, _, err := procRegisterHotKey.Call(0, uintptr(i+1), uintptr(k.Mods|modNoRepeat), uintptr(k.VK))
		if r == 0 {
			if errors.Is(err, syscall.Errno(1409)) { // ERROR_HOTKEY_ALREADY_REGISTERED
				errs[i] = tr("hk.taken")
			} else {
				errs[i] = tr("hk.rejected", err)
			}
		}
	}
	return errs
}

// ── Digitazione ──

const (
	inputKeyboard   = 1
	keyEventKeyUp   = 0x0002
	keyEventUnicode = 0x0004

	vkTab    = 0x09
	vkReturn = 0x0D
)

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// INPUT di Windows: tipo + union, la cui dimensione è quella di MOUSEINPUT.
type input struct {
	typ uint32
	ki  keybdInput
	_   [8]byte
}

func sendInputs(in []input) {
	if len(in) == 0 {
		return
	}
	procSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

func vkPress(vk uint16) []input {
	return []input{
		{typ: inputKeyboard, ki: keybdInput{wVk: vk}},
		{typ: inputKeyboard, ki: keybdInput{wVk: vk, dwFlags: keyEventKeyUp}},
	}
}

var (
	procVkKeyScanExW             = user32.NewProc("VkKeyScanExW")
	procGetKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetKeyState              = user32.NewProc("GetKeyState")
	procMapVirtualKeyExW         = user32.NewProc("MapVirtualKeyExW")
)

// foregroundTarget: layout di tastiera e processo della finestra attiva.
func foregroundTarget() (hkl uintptr, pid uint32) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	tid, _, _ := procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	hkl, _, _ = procGetKeyboardLayout.Call(tid)
	return hkl, pid
}

func keyDown(vk uint16, hkl uintptr) input {
	sc, _, _ := procMapVirtualKeyExW.Call(uintptr(vk), 0 /*MAPVK_VK_TO_VSC*/, hkl)
	return input{typ: inputKeyboard, ki: keybdInput{wVk: vk, wScan: uint16(sc)}}
}

func keyUp(vk uint16, hkl uintptr) input {
	in := keyDown(vk, hkl)
	in.ki.dwFlags = keyEventKeyUp
	return in
}

// charInputs traduce un carattere nei tasti del layout della finestra di
// destinazione (Shift/AltGr compresi): funziona anche in RDP, console delle
// VM e client che ignorano l'input Unicode. Se il carattere non esiste sul
// layout si ripiega sull'Unicode.
func charInputs(r rune, hkl uintptr, capsLock bool) []input {
	switch r {
	case '\t':
		return []input{keyDown(vkTab, hkl), keyUp(vkTab, hkl)}
	case '\n':
		return []input{keyDown(vkReturn, hkl), keyUp(vkReturn, hkl)}
	}
	if r < 0x10000 {
		res, _, _ := procVkKeyScanExW.Call(uintptr(r), hkl)
		if int16(res) != -1 {
			vk := uint16(res & 0xFF)
			shift := res&0x100 != 0
			ctrl := res&0x200 != 0
			alt := res&0x400 != 0
			// VkKeyScan presume Bloc Maiusc spento: con Bloc Maiusc attivo le
			// lettere vanno invertite
			if capsLock && unicode.IsLetter(r) && !ctrl && !alt {
				shift = !shift
			}
			var mods []uint16
			if ctrl {
				mods = append(mods, 0x11)
			}
			if alt {
				mods = append(mods, 0x12)
			}
			if shift {
				mods = append(mods, 0x10)
			}
			var in []input
			for _, m := range mods {
				in = append(in, keyDown(m, hkl))
			}
			in = append(in, keyDown(vk, hkl), keyUp(vk, hkl))
			for i := len(mods) - 1; i >= 0; i-- {
				in = append(in, keyUp(mods[i], hkl))
			}
			return in
		}
	}
	var in []input
	for _, u := range utf16Units(r) {
		in = append(in,
			input{typ: inputKeyboard, ki: keybdInput{wScan: u, dwFlags: keyEventUnicode}},
			input{typ: inputKeyboard, ki: keybdInput{wScan: u, dwFlags: keyEventUnicode | keyEventKeyUp}},
		)
	}
	return in
}

// releaseHeldModifiers restituisce i rilasci dei modificatori che l'utente
// sta ancora tenendo premuti dopo la combinazione: così si può scrivere
// subito invece di aspettare che li lasci (con Ctrl premuto "a" diventerebbe
// Ctrl+A). Prima di rilasciare Alt o Win si preme un tasto senza effetto,
// altrimenti Windows aprirebbe il menu dell'applicazione o il menu Start.
func releaseHeldModifiers() []input {
	const keyEventExtended = 0x0001
	mods := []struct {
		vk       uint16
		extended bool
		menuLike bool
	}{
		{0xA0, false, false}, {0xA1, false, false}, // Shift sinistro/destro
		{0xA2, false, false}, {0xA3, true, false}, // Ctrl sinistro/destro
		{0xA4, false, true}, {0xA5, true, true}, // Alt sinistro/destro (AltGr)
		{0x5B, true, true}, {0x5C, true, true}, // Win sinistro/destro
	}
	var ups []input
	needDummy := false
	for _, m := range mods {
		if r, _, _ := procGetAsyncKeyState.Call(uintptr(m.vk)); r&0x8000 != 0 {
			in := input{typ: inputKeyboard, ki: keybdInput{wVk: m.vk, dwFlags: keyEventKeyUp}}
			if m.extended {
				in.ki.dwFlags |= keyEventExtended
			}
			ups = append(ups, in)
			needDummy = needDummy || m.menuLike
		}
	}
	if needDummy {
		const vkUnassigned = 0xE8
		ups = append([]input{
			{typ: inputKeyboard, ki: keybdInput{wVk: vkUnassigned}},
			{typ: inputKeyboard, ki: keybdInput{wVk: vkUnassigned, dwFlags: keyEventKeyUp}},
		}, ups...)
	}
	return ups
}

// typeText scrive il testo nella finestra attiva, subito. Di norma tutto in
// un solo invio; con slow (RDP, console di VM) un carattere ogni 4 ms,
// perché quei client perdono i tasti se arrivano tutti insieme.
// Restituisce gli eventi inseriti e attesi: meno del previsto vuol dire che
// Windows li ha bloccati (finestra aperta come amministratore).
func typeText(s string, slow bool) (sent, expected int) {
	hkl, _ := foregroundTarget()
	caps, _, _ := procGetKeyState.Call(0x14) // VK_CAPITAL
	send := func(in []input) {
		if len(in) == 0 {
			return
		}
		expected += len(in)
		n, _, _ := procSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
		sent += int(n)
	}

	send(releaseHeldModifiers())
	if !slow {
		var all []input
		for _, r := range s {
			all = append(all, charInputs(r, hkl, caps&1 != 0)...)
		}
		send(all)
		return
	}
	for _, r := range s {
		send(charInputs(r, hkl, caps&1 != 0))
		time.Sleep(4 * time.Millisecond)
	}
	return
}

// processName è il nome dell'eseguibile di un processo (per il log).
func processName(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return fmt.Sprintf("pid %d (non accessibile)", pid)
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_PATH)
	size := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &size) != nil {
		return fmt.Sprintf("pid %d", pid)
	}
	return filepath.Base(windows.UTF16ToString(buf[:size]))
}

func utf16Units(r rune) []uint16 {
	if r < 0x10000 {
		return []uint16{uint16(r)}
	}
	r -= 0x10000
	return []uint16{uint16(0xD800 + (r >> 10)), uint16(0xDC00 + (r & 0x3FF))}
}
