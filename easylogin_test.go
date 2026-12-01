package main

import (
	"testing"
	"time"
	"unsafe"
)

// La struttura INPUT deve avere la dimensione che Windows si aspetta,
// altrimenti SendInput rifiuta tutto (e nessun tasto viene scritto).
func TestSendInputAccepted(t *testing.T) {
	if s := unsafe.Sizeof(input{}); s != 40 {
		t.Fatalf("sizeof(INPUT) = %d, attesi 40", s)
	}
	const vkF24 = 0x87 // tasto che nessuna applicazione usa
	in := vkPress(vkF24)
	n, _, err := procSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	if n != uintptr(len(in)) {
		t.Fatalf("SendInput ha inserito %d eventi su %d: %v", n, len(in), err)
	}
}

// I caratteri diventano i tasti veri del layout (con Shift per le
// maiuscole); quelli che non esistono sulla tastiera ripiegano sull'Unicode.
func TestCharInputs(t *testing.T) {
	hkl, _, _ := procGetKeyboardLayout.Call(0)
	hasShift := func(in []input) bool {
		for _, i := range in {
			if i.ki.wVk == 0x10 {
				return true
			}
		}
		return false
	}

	a := charInputs('a', hkl, false)
	if len(a) != 2 || a[0].ki.wVk != 'A' || a[1].ki.dwFlags&keyEventKeyUp == 0 {
		t.Fatalf("'a' = %+v", a)
	}
	if A := charInputs('A', hkl, false); !hasShift(A) || len(A) != 4 {
		t.Fatalf("'A' deve usare Shift: %+v", A)
	}
	if A := charInputs('A', hkl, true); hasShift(A) {
		t.Fatalf("con Bloc Maiusc 'A' non deve usare Shift: %+v", A)
	}
	if tab := charInputs('\t', hkl, false); tab[0].ki.wVk != vkTab {
		t.Fatalf("Tab = %+v", tab)
	}
	if u := charInputs('漢', hkl, false); u[0].ki.dwFlags&keyEventUnicode == 0 || u[0].ki.wScan != '漢' {
		t.Fatalf("carattere non presente sul layout: %+v", u)
	}
	// ogni tasto premuto viene anche rilasciato
	for _, r := range "Pa$$w0rd!@#€àè" {
		in := charInputs(r, hkl, false)
		down, up := 0, 0
		for _, i := range in {
			if i.ki.dwFlags&keyEventKeyUp != 0 {
				up++
			} else {
				down++
			}
		}
		if down != up {
			t.Errorf("%q: %d pressioni e %d rilasci", r, down, up)
		}
	}
}

// Le combinazioni salvate con il codice del layout americano (es. Ctrl+Ù
// con 0xDC) vengono riportate al tasto vero del layout in uso; lettere,
// cifre e tasti con nome restano invariati.
func TestLayoutVK(t *testing.T) {
	hkl, _, _ := procGetKeyboardLayout.Call(0)
	res, _, _ := procVkKeyScanExW.Call(uintptr('ù'), hkl)
	wantU := uint32(0xDC) // se la ù non esiste sul layout, resta com'era
	if int16(res) != -1 {
		wantU = uint32(res & 0xFF)
	}
	cases := []struct {
		e    EasyLogin
		want uint32
	}{
		{EasyLogin{Keys: "Ctrl+Ù", VK: 0xDC}, wantU},
		{EasyLogin{Keys: "Ctrl+Alt+F9", VK: 0x78}, 0x78},
		{EasyLogin{Keys: "Ctrl+Shift+P", VK: 'P'}, 'P'},
		{EasyLogin{Keys: "Ctrl+7", VK: '7'}, '7'},
	}
	for _, c := range cases {
		if got := layoutVK(c.e); got != c.want {
			t.Errorf("layoutVK(%s) = 0x%X, atteso 0x%X", c.e.Keys, got, c.want)
		}
	}
}

func TestSlowTarget(t *testing.T) {
	for p, want := range map[string]bool{
		"mstsc.exe": true, "RemoteDesktopManager.exe": true, "vmconnect.exe": true,
		"chrome.exe": false, "notepad.exe": false, "msedge.exe": false,
	} {
		if got := slowTarget(p); got != want {
			t.Errorf("slowTarget(%s) = %v", p, got)
		}
	}
}

// Una combinazione registrata deve scattare anche quando la premono altri
// (qui la simula SendInput); sospesa non deve scattare.
func TestHotkeyFires(t *testing.T) {
	pressed := make(chan int, 4)
	m := newHotkeyManager(func(i int) { pressed <- i })

	const vkF23 = 0x86
	keys := []Hotkey{{Mods: modControl | modAlt | modShift, VK: vkF23}}
	if errs := m.Set(keys); errs[0] != "" {
		t.Skipf("combinazione di test non registrabile su questo PC: %s", errs[0])
	}
	defer m.Set(nil)

	press := func() {
		var in []input
		for _, vk := range []uint16{0x11, 0x12, 0x10, vkF23} { // Ctrl Alt Shift F23
			in = append(in, input{typ: inputKeyboard, ki: keybdInput{wVk: vk}})
		}
		for _, vk := range []uint16{vkF23, 0x10, 0x12, 0x11} {
			in = append(in, input{typ: inputKeyboard, ki: keybdInput{wVk: vk, dwFlags: keyEventKeyUp}})
		}
		sendInputs(in)
	}

	press()
	select {
	case i := <-pressed:
		if i != 0 {
			t.Fatalf("indice %d, atteso 0", i)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("la combinazione non è scattata")
	}

	m.Suspend(true)
	press()
	select {
	case <-pressed:
		t.Fatal("scattata mentre era sospesa")
	case <-time.After(500 * time.Millisecond):
	}
	m.Suspend(false)
}
