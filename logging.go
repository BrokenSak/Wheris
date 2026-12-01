package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Log per l'assistenza.
//
//   - wheris.log: cosa fa l'app (avvio, scansioni, ricerche, errori). Mai
//     password né nomi di VM; ci sono i nomi degli endpoint e delle utenze.
//   - crash.log: lo stack di un panic di Go che chiude l'app
//     (debug.SetCrashOutput), azzerato a ogni avvio.
//
// Una "sentinella" (lo stesso exe con --watchdog) aspetta che Wheris finisca:
// se finisce per un crash chiede se salvare i log sul Desktop.

const (
	logName      = "wheris.log"
	crashName    = "crash.log"
	logMaxBytes  = 2 << 20 // oltre si ruota in wheris.log.1
	watchdogFlag = "--watchdog"
)

var (
	logMu  sync.Mutex
	logger *log.Logger
)

func logDir() string {
	dir := filepath.Join(os.Getenv("APPDATA"), appName)
	os.MkdirAll(dir, 0o755)
	return dir
}

// initLogging apre i log; va chiamata solo dall'istanza che parte davvero.
func initLogging() {
	dir := logDir()
	path := filepath.Join(dir, logName)
	if fi, err := os.Stat(path); err == nil && fi.Size() > logMaxBytes {
		os.Rename(path, path+".1")
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		logger = log.New(f, "", log.Ldate|log.Ltime|log.Lmicroseconds)
	}
	if f, err := os.Create(filepath.Join(dir, crashName)); err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close() // SetCrashOutput tiene un suo duplicato del file
	}
}

func logf(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	if logger != nil {
		logger.Printf(format, args...)
	}
}

func windowsVersion() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE)
	if err != nil {
		return "?"
	}
	defer k.Close()
	name, _, _ := k.GetStringValue("ProductName")
	build, _, _ := k.GetStringValue("CurrentBuild")
	disp, _, _ := k.GetStringValue("DisplayVersion")
	return fmt.Sprintf("%s %s (build %s)", name, disp, build)
}

func logStartup() {
	cfg := LoadConfig()
	nv, np := 0, 0
	for _, h := range cfg.UsersVcenters {
		nv += len(h)
	}
	for _, h := range cfg.UsersPrisms {
		np += len(h)
	}
	logf("===== Wheris %s avviato · %s · %s · amministratore=%v · args=%q",
		appVersion(), windowsVersion(), runtime.Version(),
		windows.GetCurrentProcessToken().IsElevated(), os.Args[1:])
	logf("configurazione: %d vCenter, %d Prism Central, %d utenze, %d Easy Login, avvio automatico=%s",
		nv, np, len(allConfigUsers(cfg)), len(cfg.EasyLogins), autostartMode())
}

func allConfigUsers(cfg Config) map[string]bool {
	u := map[string]bool{}
	for k := range cfg.UsersVcenters {
		u[k] = true
	}
	for k := range cfg.UsersPrisms {
		u[k] = true
	}
	return u
}

// ── Pacchetto log da mandare ──

func readTail(path string, max int64) string {
	f, err := os.Open(path)
	if err != nil {
		return "(assente)\n"
	}
	defer f.Close()
	fi, _ := f.Stat()
	if fi.Size() > max {
		f.Seek(-max, 2)
	}
	b := make([]byte, max)
	n, _ := f.Read(b)
	return string(b[:n])
}

func desktopDir() string {
	if d, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0); err == nil {
		return d
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "Desktop")
}

// saveLogBundle scrive sul Desktop un unico file di testo con tutto quello
// che serve per l'analisi e restituisce il percorso.
func saveLogBundle(reason string, withGoroutines bool) (string, error) {
	path := filepath.Join(desktopDir(), "wheris-log-"+time.Now().Format("20060102-150405")+".txt")
	if err := os.WriteFile(path, []byte(buildLogBundle(reason, withGoroutines)), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func buildLogBundle(reason string, withGoroutines bool) string {
	dir := logDir()
	var b strings.Builder
	fmt.Fprintf(&b, "Wheris %s - log per l'assistenza\nCreato: %s\nMotivo: %s\nSistema: %s\n\n",
		appVersion(), time.Now().Format("2006-01-02 15:04:05"), reason, windowsVersion())
	b.WriteString("===== crash.log (panic dell'ultima esecuzione) =====\n")
	b.WriteString(readTail(filepath.Join(dir, crashName), 512<<10))
	b.WriteString("\n===== wheris.log.1 (parte precedente) =====\n")
	b.WriteString(readTail(filepath.Join(dir, logName+".1"), 256<<10))
	b.WriteString("\n===== wheris.log =====\n")
	b.WriteString(readTail(filepath.Join(dir, logName), 1<<20))
	if withGoroutines {
		buf := make([]byte, 4<<20)
		n := runtime.Stack(buf, true)
		b.WriteString("\n===== stato interno (goroutine) =====\n")
		b.Write(buf[:n])
	}
	return b.String()
}

func showInExplorer(path string) {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	cmd.Start()
}

// ── Sentinella ──

var procMessageBoxW = user32.NewProc("MessageBoxW")

func messageBox(text, title string, flags uint32) int {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString(title)
	r, _, _ := procMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), uintptr(flags))
	return int(r)
}

// startWatchdog lancia la sentinella per questo processo.
func startWatchdog() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, watchdogFlag, strconv.Itoa(os.Getpid()))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if cmd.Start() == nil {
		cmd.Process.Release()
	}
}

// crashed decide se l'uscita è un crash: panic di Go (crash.log non vuoto)
// o eccezione nativa (codice NTSTATUS 0xC...). Chiusura normale (0) o
// "Termina attività" (1) non lo sono.
func crashed(exitCode uint32, crashLog string) bool {
	if fi, err := os.Stat(crashLog); err == nil && fi.Size() > 0 {
		return true
	}
	return exitCode >= 0xC0000000
}

// runWatchdog è il corpo della sentinella (wheris.exe --watchdog <pid>).
func runWatchdog(pidArg string) {
	pid, err := strconv.Atoi(pidArg)
	if err != nil {
		return
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)
	windows.WaitForSingleObject(h, windows.INFINITE)
	var code uint32
	windows.GetExitCodeProcess(h, &code)

	if !crashed(code, filepath.Join(logDir(), crashName)) {
		return
	}
	const mbYesNo, mbIconWarning, mbTopmost, mbSetForeground, idYes = 0x4, 0x30, 0x40000, 0x10000, 6
	answer := messageBox(tr("msg.crash", code), tr("msg.crashTitle"),
		mbYesNo|mbIconWarning|mbTopmost|mbSetForeground)
	if answer != idYes {
		return
	}
	path, err := saveLogBundle(tr("msg.crashReason", code), false)
	if err != nil {
		messageBox(tr("msg.logSaveFail", err.Error()), "Wheris", mbIconWarning)
		return
	}
	showInExplorer(path)
}
