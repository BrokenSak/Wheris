package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Avvio con Windows come le altre app: un valore nella chiave Run
// dell'utente, che compare in Gestione attività → App di avvio (dove si
// può anche disattivare).
//
//   - "normal": Run lancia `wheris.exe --tray`.
//   - "admin":  in più c'è l'operazione pianificata "Wheris" con privilegi
//     elevati e nessun trigger. Run lancia comunque `wheris.exe --tray`
//     (Windows non eleva i programmi di avvio), che fa partire
//     l'operazione ed esce: l'istanza vera parte elevata senza prompt UAC,
//     che compare solo quando si attiva o disattiva l'opzione.

const (
	trayArg     = "--tray"
	fromTaskArg = "--from-task" // istanza lanciata dall'operazione: non rilanciarla
	appRegName  = "Wheris"
	taskName    = "Wheris"
	// nomi usati dalle versioni precedenti (Dove), migrati o rimossi
	legacyRegName  = "Dove"
	legacyTaskName = "Dove"

	runKeyPath      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKeyPath = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

func runCommand(exe string) string {
	return fmt.Sprintf(`"%s" %s`, exe, trayArg)
}

func runValue() (string, bool) {
	return runValueNamed(appRegName)
}

func runValueNamed(name string) (string, bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	return v, err == nil
}

// deleteRunValueNamed toglie una voce di avvio e il suo stato in Gestione attività.
func deleteRunValueNamed(name string) error {
	if k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE); err == nil {
		err := k.DeleteValue(name)
		k.Close()
		if err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
	}
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKeyPath, registry.SET_VALUE); err == nil {
		a.DeleteValue(name)
		a.Close()
	}
	return nil
}

// disabledInTaskManager: Gestione attività segna le app disattivate in
// StartupApproved\Run con il primo byte dispari (02 attiva, 03 disattiva).
func disabledInTaskManager() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, approvedKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue(appRegName)
	return err == nil && len(b) > 0 && b[0]&1 == 1
}

// autostartMode restituisce "off", "normal" o "admin".
func autostartMode() string {
	if _, ok := runValue(); !ok || disabledInTaskManager() {
		return "off"
	}
	if taskExists() {
		return "admin"
	}
	return "normal"
}

func setAutostartMode(mode string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	switch mode {
	case "admin":
		if err := createElevatedTask(exe); err != nil {
			return err
		}
		return writeRunValue(exe)
	case "normal":
		if err := deleteTaskIfAny(); err != nil {
			return err
		}
		return writeRunValue(exe)
	case "off":
		if err := deleteTaskIfAny(); err != nil {
			return err
		}
		return removeRunValue()
	}
	return errors.New(tr("auto.unknownMode", mode))
}

func writeRunValue(exe string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue(appRegName, runCommand(exe)); err != nil {
		return err
	}
	// se era stata disattivata da Gestione attività, la si riattiva
	if a, _, err := registry.CreateKey(registry.CURRENT_USER, approvedKeyPath, registry.SET_VALUE); err == nil {
		a.SetBinaryValue(appRegName, []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
		a.Close()
	}
	removeOldShortcut()
	deleteRunValueNamed(legacyRegName) // la voce "Dove" delle versioni precedenti
	return nil
}

func removeRunValue() error {
	if err := deleteRunValueNamed(appRegName); err != nil {
		return err
	}
	deleteRunValueNamed(legacyRegName)
	removeOldShortcut()
	return nil
}

// ── Migrazione dalla 1.2/1.3 (collegamento in shell:startup) ──

func oldShortcutPath() string {
	return filepath.Join(os.Getenv("APPDATA"),
		`Microsoft\Windows\Start Menu\Programs\Startup`, "Dove.lnk")
}

func removeOldShortcut() {
	os.Remove(oldShortcutPath())
}

// migrateOldAutostart porta sulla voce di avvio "Wheris" l'avvio impostato
// dalle versioni di Dove: voce Run "Dove", collegamento in shell:startup o
// operazione pianificata senza voce Run.
func migrateOldAutostart() {
	if _, ok := runValue(); ok {
		return
	}
	_, legacyRun := runValueNamed(legacyRegName)
	_, lnkErr := os.Stat(oldShortcutPath())
	if !legacyRun && lnkErr != nil && !taskExists() {
		return
	}
	if exe, err := os.Executable(); err == nil {
		writeRunValue(exe) // rimuove anche il collegamento e la voce "Dove"
	}
}

// ── Avvio elevato tramite l'operazione pianificata ──

func hiddenCmd(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	return cmd
}

// relaunchElevatedViaTask va chiamata prima di wails.Run: se questo è
// l'avvio automatico non elevato e c'è l'operazione amministratore, la
// lancia e restituisce true (questo processo deve uscire).
func relaunchElevatedViaTask() bool {
	args := os.Args[1:]
	if !slices.Contains(args, trayArg) || slices.Contains(args, fromTaskArg) ||
		windows.GetCurrentProcessToken().IsElevated() {
		return false
	}
	name := existingTaskName()
	if name == "" {
		return false
	}
	return hiddenCmd("schtasks.exe", "/Run", "/TN", name).Run() == nil
}

// existingTaskName: l'operazione amministratore presente, "Wheris" o quella
// "Dove" delle versioni precedenti ("" se nessuna).
func existingTaskName() string {
	for _, n := range []string{taskName, legacyTaskName} {
		if taskExistsNamed(n) {
			return n
		}
	}
	return ""
}

func taskExists() bool { return existingTaskName() != "" }

func taskExistsNamed(name string) bool {
	if hiddenCmd("schtasks.exe", "/Query", "/TN", name).Run() == nil {
		return true
	}
	// se l'utente non può leggere l'operazione, il file c'è ma è protetto
	_, err := os.Stat(filepath.Join(os.Getenv("SystemRoot"), "System32", "Tasks", name))
	return err == nil || errors.Is(err, os.ErrPermission)
}

// Definizione XML: nessun trigger (la lancia la voce di avvio), e le
// impostazioni che schtasks da riga di comando non permette di cambiare:
// di default un'operazione non parte a batteria e viene uccisa dopo 3 giorni.
const taskXML = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Avvia Wheris da amministratore, nascosto nella system tray (lanciata dalla voce di avvio "Wheris")</Description>
  </RegistrationInfo>
  <Principals>
    <Principal id="Author">
      <UserId>%[1]s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>5</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%[2]s</Command>
      <Arguments>%[3]s</Arguments>
      <WorkingDirectory>%[4]s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

func taskDefinition(username, exe string) string {
	return fmt.Sprintf(taskXML, xmlEscape(username), xmlEscape(exe),
		trayArg+" "+fromTaskArg, xmlEscape(filepath.Dir(exe)))
}

func createElevatedTask(exe string) error {
	u, err := user.Current()
	if err != nil {
		return err
	}

	// schtasks legge in modo affidabile l'XML in UTF-16 con BOM
	tmp, err := os.CreateTemp("", "wheris-task-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	buf := []byte{0xFF, 0xFE}
	for _, c := range utf16.Encode([]rune(taskDefinition(u.Username, exe))) {
		buf = append(buf, byte(c), byte(c>>8))
	}
	if _, err := tmp.Write(buf); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()

	if err := runSchtasksElevated(fmt.Sprintf(`/Create /F /TN "%s" /XML "%s"`, taskName, tmp.Name())); err != nil {
		return err
	}
	// l'operazione "Dove" delle versioni precedenti non serve più
	if taskExistsNamed(legacyTaskName) {
		runSchtasksElevated(fmt.Sprintf(`/Delete /F /TN "%s"`, legacyTaskName))
	}
	return nil
}

func deleteTaskIfAny() error {
	for _, n := range []string{taskName, legacyTaskName} {
		if taskExistsNamed(n) {
			if err := runSchtasksElevated(fmt.Sprintf(`/Delete /F /TN "%s"`, n)); err != nil {
				return err
			}
		}
	}
	return nil
}

// runSchtasksElevated lancia schtasks da amministratore: direttamente se
// Wheris è già elevato, altrimenti chiedendo il consenso UAC.
func runSchtasksElevated(params string) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		cmd := hiddenCmd("schtasks.exe")
		cmd.SysProcAttr.CmdLine = "schtasks.exe " + params
		err := cmd.Run()
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return errors.New(tr("auto.exitCode", ee.ExitCode()))
		}
		return err
	}
	code, err := shellExecuteRunAs("schtasks.exe", params)
	if err != nil {
		return err
	}
	if code != 0 {
		return errors.New(tr("auto.exitCode", code))
	}
	return nil
}

var (
	shell32             = windows.NewLazySystemDLL("shell32.dll")
	procShellExecuteExW = shell32.NewProc("ShellExecuteExW")
)

type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    uintptr
	dwHotKey     uint32
	hIcon        uintptr
	hProcess     windows.Handle
}

// shellExecuteRunAs avvia file con il verbo "runas" (prompt UAC), aspetta
// che finisca e ne restituisce il codice di uscita.
func shellExecuteRunAs(file, params string) (uint32, error) {
	const seeMaskNoCloseProcess, seeMaskNoAsync = 0x40, 0x100
	verb, _ := windows.UTF16PtrFromString("runas")
	f, _ := windows.UTF16PtrFromString(file)
	p, _ := windows.UTF16PtrFromString(params)
	sei := shellExecuteInfo{
		fMask:  seeMaskNoCloseProcess | seeMaskNoAsync,
		lpVerb: verb, lpFile: f, lpParameters: p,
		nShow: windows.SW_HIDE,
	}
	sei.cbSize = uint32(unsafe.Sizeof(sei))
	if r, _, err := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&sei))); r == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return 0, errors.New(tr("auto.cancelled"))
		}
		return 0, err
	}
	if sei.hProcess == 0 {
		return 0, errors.New(tr("auto.noProcess"))
	}
	defer windows.CloseHandle(sei.hProcess)
	if ev, err := windows.WaitForSingleObject(sei.hProcess, 120_000); err != nil || ev != windows.WAIT_OBJECT_0 {
		return 0, errors.New(tr("auto.noAnswer"))
	}
	var code uint32
	if err := windows.GetExitCodeProcess(sei.hProcess, &code); err != nil {
		return 0, err
	}
	return code, nil
}
