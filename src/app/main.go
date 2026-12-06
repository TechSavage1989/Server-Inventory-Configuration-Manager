//go:build windows

package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	// appName is the stable identity: the per-user settings folder, the Windows
	// ProductName that published updaters require, and older window titles.
	// displayName is the name people see.
	appName            = "Server Inventory Configuration Manager"
	displayName        = "Server Inventory and Migration Manager"
	appVersion         = "3.5.16"
	collectorVersion   = "3.5.16"
	applicationPageCSP = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-src 'self'"
	maximumCollectors  = 49

	// The application ends when its interface has made no request for this
	// long, and allows longer before the interface has painted for the first time.
	idleShutdownAfter = 30 * time.Second
	idleStartupGrace  = 3 * time.Minute

	mbOK              = 0x00000000
	mbIconError       = 0x00000010
	mbIconInformation = 0x00000040
	mbTopMost         = 0x00040000
	swShowNormal      = 1
	swRestore         = 9

	bifReturnOnlyFSDirs     = 0x00000001
	bifEditBox              = 0x00000010
	bifNewDialogStyle       = 0x00000040
	bifShareable            = 0x00008000
	coinitApartmentThreaded = 0x2

	createNoWindow = 0x08000000

	wmSetIcon      = 0x0080
	iconSmall      = 0
	iconBig        = 1
	imageIcon      = 1
	lrLoadFromFile = 0x0010
)

//go:embed Export-ServerInventory.ps1 Run-Inventory.ps1 Restore-ServerConfiguration.ps1 Export-MigrationBundle.ps1 Invoke-ServerMoveRemote.ps1 Invoke-RemoteDiscovery.ps1 Read-Directory.ps1 Set-Directory.ps1 Migrate-FileShares.ps1 Invoke-ShareMigrationRemote.ps1 Migrate-VmGuest.ps1 Build-ReceiverMedia.ps1 index.html favicon.ico app-icon.png assets/icons/server-inventory.svg
var embeddedPayloads embed.FS

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	shell32                  = syscall.NewLazyDLL("shell32.dll")
	ole32                    = syscall.NewLazyDLL("ole32.dll")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procEnumWindows          = user32.NewProc("EnumWindows")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procGetClassNameW        = user32.NewProc("GetClassNameW")
	procSendMessageW         = user32.NewProc("SendMessageW")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop     = user32.NewProc("BringWindowToTop")
	procGetForegroundWindow  = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadPID   = user32.NewProc("GetWindowThreadProcessId")
	procAttachThreadInput    = user32.NewProc("AttachThreadInput")
	procAllowSetForeground   = user32.NewProc("AllowSetForegroundWindow")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procPeekMessageW         = user32.NewProc("PeekMessageW")
	procGetCurrentThreadId   = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
	procShowWindow           = user32.NewProc("ShowWindow")
	procIsIconic             = user32.NewProc("IsIconic")
	procLoadImageW           = user32.NewProc("LoadImageW")
	procSHBrowseForFolderW   = shell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW = shell32.NewProc("SHGetPathFromIDListW")
	procShellExecuteW        = shell32.NewProc("ShellExecuteW")
	procIsUserAnAdmin        = shell32.NewProc("IsUserAnAdmin")
	procCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	procCoUninitialize       = ole32.NewProc("CoUninitialize")
	procCoTaskMemFree        = ole32.NewProc("CoTaskMemFree")
)

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

type collectionOptions struct {
	OutputRoot              string   `json:"outputRoot"`
	InventoryCategories     []string `json:"inventoryCategories"`
	ExportCategories        []string `json:"exportCategories"`
	EventLogDays            int      `json:"eventLogDays"`
	AclExportTimeoutSeconds int      `json:"aclExportTimeoutSeconds"`
	IncludeSensitive        bool     `json:"includeSensitive"`
	// The migration bundle (bundle.go). Its passphrase is a separate field of
	// the start request so it can never reach the saved choices.
	MigrationBundle      bool `json:"migrationBundle"`
	BundleWebContent     bool `json:"bundleWebContent"`
	BundleContentLimitGB int  `json:"bundleContentLimitGB"`
}

// collectionStartRequest is what /api/start receives: the choices, plus the
// bundle passphrase that lives only for this collection.
type collectionStartRequest struct {
	collectionOptions
	BundlePassphrase        string `json:"bundlePassphrase"`
	BundlePassphraseConfirm string `json:"bundlePassphraseConfirm"`
}

type logEntry struct {
	Index int    `json:"index"`
	Text  string `json:"text"`
}

type stateResponse struct {
	ACLExport               aclExportState         `json:"aclExport"`
	CollectionPreferences   *collectionPreferences `json:"collectionPreferences,omitempty"`
	UI                      uiSettings             `json:"ui"`
	RoleDetect              roleDetectState        `json:"roleDetect"`
	Production              pgView                 `json:"production"`
	RecoveryPoints          vmPointPolicy          `json:"recoveryPoints"`
	TargetCheckpoints       []tcRecord             `json:"targetCheckpoints"`
	TargetCheckpointScan    *tcScanView            `json:"targetCheckpointScan,omitempty"`
	AppVersion              string                 `json:"appVersion"`
	Closing                 bool                   `json:"closing"`
	CollectorVersion        string                 `json:"collectorVersion"`
	Update                  updateStateResponse    `json:"update"`
	BuildIdentity           string                 `json:"buildIdentity"`
	ComputerName            string                 `json:"computerName"`
	SignedInAccount         string                 `json:"signedInAccount"`
	IsAdministrator         bool                   `json:"isAdministrator"`
	PowerShellPath          string                 `json:"powerShellPath"`
	PowerShellVersion       string                 `json:"powerShellVersion"`
	DefaultOutputRoot       string                 `json:"defaultOutputRoot"`
	Status                  string                 `json:"status"`
	Phase                   string                 `json:"phase"`
	Message                 string                 `json:"message"`
	CurrentStep             string                 `json:"currentStep"`
	Progress                int                    `json:"progress"`
	CompletedSteps          int                    `json:"completedSteps"`
	TotalSteps              int                    `json:"totalSteps"`
	WarningCount            int                    `json:"warningCount"`
	ErrorCount              int                    `json:"errorCount"`
	StartedAtUnixMs         int64                  `json:"startedAtUnixMs"`
	EndedAtUnixMs           int64                  `json:"endedAtUnixMs"`
	Running                 bool                   `json:"running"`
	RunID                   string                 `json:"runId"`
	OutputRoot              string                 `json:"outputRoot"`
	PackagePath             string                 `json:"packagePath"`
	ZipPath                 string                 `json:"zipPath"`
	DocxReportPath          string                 `json:"docxReportPath"`
	HtmlReportPath          string                 `json:"htmlReportPath"`
	SummaryTextPath         string                 `json:"summaryTextPath"`
	Bundle                  string                 `json:"bundle"`
	BundleFailed            bool                   `json:"bundleFailed"`
	LauncherLogPath         string                 `json:"launcherLogPath"`
	DiagnosticPath          string                 `json:"diagnosticPath"`
	LoadedReportAvailable   bool                   `json:"loadedReportAvailable"`
	LoadedReportPath        string                 `json:"loadedReportPath"`
	LoadedReportPackage     string                 `json:"loadedReportPackage"`
	LoadedReportDocxPath    string                 `json:"loadedReportDocxPath"`
	LoadedReportSummaryPath string                 `json:"loadedReportSummaryPath"`
	LoadedReportName        string                 `json:"loadedReportName"`
	LoadedReportSerial      uint64                 `json:"loadedReportSerial"`
	Restore                 restoreStateResponse   `json:"restore"`
	ServerMove              smStateResponse        `json:"serverMove"`
	Migrate                 migrateStateResponse   `json:"migrate"`
	VMware                  vmwareStateResponse    `json:"vmware"`
	Convert                 convertStateResponse   `json:"convert"`
	Logs                    []logEntry             `json:"logs"`
	NextLogIndex            int                    `json:"nextLogIndex"`
}

type runResult struct {
	Status            string `json:"Status"`
	Message           string `json:"Message"`
	RunID             string `json:"RunId"`
	PowerShellVersion string `json:"PowerShellVersion"`
	OutputRoot        string `json:"OutputRoot"`
	PackageName       string `json:"PackageName"`
	PackagePath       string `json:"PackagePath"`
	ZipPath           string `json:"ZipPath"`
	DocxReportPath    string `json:"DocxReportPath"`
	HtmlReportPath    string `json:"HtmlReportPath"`
	SummaryTextPath   string `json:"SummaryTextPath"`
	CompletedAt       string `json:"CompletedAt"`
}

type completionMarker struct {
	Status          string `json:"Status"`
	ComputerName    string `json:"ComputerName"`
	ScriptVersion   string `json:"ScriptVersion"`
	RunID           string `json:"RunId"`
	PackagePath     string `json:"PackagePath"`
	ZipPath         string `json:"ZipPath"`
	DocxReportPath  string `json:"DocxReportPath"`
	HtmlReportPath  string `json:"HtmlReportPath"`
	SummaryTextPath string `json:"SummaryTextPath"`
}

type internalState struct {
	ACLExport       aclExportState
	Status          string
	Phase           string
	Message         string
	CurrentStep     string
	Progress        int
	CompletedSteps  int
	WarningCount    int
	ErrorCount      int
	StartedAt       time.Time
	EndedAt         time.Time
	Running         bool
	RunID           string
	OutputRoot      string
	PackagePath     string
	ZipPath         string
	DocxReportPath  string
	HtmlReportPath  string
	SummaryTextPath string
	LauncherLogPath string
	DiagnosticPath  string
	CancelRequested bool
	// Bundle is what the migration bundle step reported; BundleFailed marks
	// a bundle that was asked for and not written.
	Bundle       string
	BundleFailed bool
}

type application struct {
	// vmLogs keeps the VMware log and each VM's own log on disk (vmlog.go).
	vmLogs                *vmLogFiles
	collectionPreferences *collectionPreferences
	uiSettings            uiSettings
	// prodGuard keeps production's space and bandwidth during copies
	// (prodguard.go).
	prodGuard *pgGuard
	// pointPolicy is how many recovery points copies keep (vmpoints.go),
	// under mu.
	pointPolicy vmPointPolicy
	// targetCheckpoints records the checkpoints of new VMs (tcheckpoint.go).
	targetCheckpoints *tcStore
	// vcRemember holds the opt-in remembered vCenter sign-ins (vcremember.go).
	vcRemember    *vcRemember
	discoveryLast *discoveryLast
	// hostArchive keeps every host and cluster ever read (host_archive.go).
	hostArchive *hostArchive
	// remoteDiscovery reads other Windows servers (remotediscovery.go).
	remoteDiscovery      *rdRunner
	directory            *dxRunner
	remoteDiscoveryScope collectionOptions
	mu                   sync.Mutex
	update               updateRuntime
	windowGeometry       windowGeometryRuntime
	installing           bool
	criticalOperations   int
	uiReady              bool
	closing              bool
	token                string
	// cliToken lets the command line (cli.go) reach only cliPaths.
	cliToken                string
	computerName            string
	signedInAccount         string
	admin                   bool
	powerShellPath          string
	powerShellVersion       string
	defaultOutputRoot       string
	state                   internalState
	logs                    []logEntry
	nextLogIndex            int
	completedCollectors     map[string]bool
	cmd                     *exec.Cmd
	launcherLog             *os.File
	temporaryDirectory      string
	aclControlPath          string
	server                  *http.Server
	shutdown                chan struct{}
	shutdownOnce            sync.Once
	lastClientActivity      time.Time
	browserCmd              *exec.Cmd
	webView                 *webViewHost
	browserProfileDirectory string
	loadedReportPath        string
	loadedReportPackage     string
	loadedReportDocxPath    string
	loadedReportSummaryPath string
	loadedReportName        string
	loadedReportSerial      uint64
	restore                 restoreRuntime
	serverMove              smRuntime
	migrate                 migrateRuntime
	vmware                  vmwareRuntime
	convert                 convertRuntime
	convertSend             convertSendRuntime
	hvRemote                hvRemoteRuntime
	// hvAuto is what connecting plans' Hyper-V hosts again by themselves
	// did, per host (lower case); hvRemoteLast keeps each host's last
	// account name (hvremote_auto.go).
	hvAuto       map[string]hvAutoTry
	hvRemoteLast *hvRemoteLast
	// hvWaitHosts are the Hyper-V hosts waiting plans need, refreshed by
	// connectWaitingPlanHosts.
	hvWaitHosts []string
	// hvPerf is the live utilization watch of a Hyper-V host or cluster
	// (rule 92, hvperf.go).
	hvPerf *hvPerfWatch
	// vcPerf is the live utilization watch of a vCenter or ESXi host
	// (rule 93, vcperf.go).
	vcPerf *hvPerfWatch
	// consoles are the open VM consoles (console_windows.go, rule 68).
	consoles *consoleManager
	hvBuild  hvBuildRuntime
	// netconn is the read-only switch and array connectors (rule 97,
	// netconn.go); passwords live in Windows Credential Manager only.
	netconn *connManager
	// guestRemote is where Prepare and fix up runs (guest_remote_windows.go);
	// its password stays in memory until Forget or exit.
	guestRemote guestTarget
	// guestAuto is the guest administrator account for the automatic
	// fix-up after a cutover (guest_autofix_windows.go), typed once and kept
	// in memory only, until Forget or exit; fixups is each VM's result.
	guestAuto  guestAutoAccount
	fixups     guestFixBoard
	roleChecks rcBoard
	// kicks lets Check now end a waiting loop's sleep (waitkick.go).
	kicks waitKicks
	// linuxFix is the Linux guest fix-up over SSH (linux_fixup_windows.go);
	// its passwords stay in memory only.
	linuxFix linuxFixRuntime
	cutovers cxBoard
	// preflight is the optional domain controller and SQL Server checks
	// (preflight_windows.go); its password stays in memory only.
	preflight preflightRuntime
	// roleDetect is the automatic server role detection (vmroles_windows.go).
	roleDetect roleDetectRuntime
	// sqlmig is Move SQL databases (sqlmig_windows.go); its passwords stay
	// in memory only.
	sqlmig sqlRuntime
	// dcmig is Move a domain controller (dcmig_windows.go); its passwords
	// stay in memory only.
	dcmig     dcRuntime
	plans     mbRuntime
	vmReceive vmReceiverRuntime
	transfers *vmTransferBoard
	repl      replRuntime
	servers   asRuntime
	// customers are the customer and site labels (customers.go).
	customers *customerStore
	support   supportRuntime
	// rollback is Roll back after a cutover (rollback_windows.go).
	rollback rbRuntime
}

func utf16Ptr(value string) *uint16 {
	pointer, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		panic(err)
	}
	return pointer
}

func messageBox(text, caption string, flags uintptr) int {
	result, _, _ := procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(unsafe.Pointer(utf16Ptr(caption))),
		flags|mbTopMost,
	)
	return int(result)
}

func isAdministrator() bool {
	result, _, _ := procIsUserAnAdmin.Call()
	return result != 0
}

func relaunchElevated() error {
	executablePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("could not determine executable path: %w", err)
	}
	workingDirectory := filepath.Dir(executablePath)
	result, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("runas"))),
		uintptr(unsafe.Pointer(utf16Ptr(executablePath))),
		0,
		uintptr(unsafe.Pointer(utf16Ptr(workingDirectory))),
		swShowNormal,
	)
	if result <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("elevation request failed: %w", callErr)
		}
		return fmt.Errorf("elevation was canceled or failed with ShellExecute result %d", result)
	}
	return nil
}

func chooseFolder(title string) (string, bool, error) {
	return chooseFolderAt(title, "")
}

// chooseFolderAt opens the folder picker with initial selected when it is
// not empty (a local or UNC folder that exists).
func chooseFolderAt(title, initial string) (string, bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_, _, _ = procCoInitializeEx.Call(0, coinitApartmentThreaded)
	defer procCoUninitialize.Call()

	owner := findApplicationWindow()
	bringWindowToFront(owner)

	displayName := make([]uint16, 260)
	info := browseInfo{
		hwndOwner:      owner,
		pszDisplayName: &displayName[0],
		lpszTitle:      utf16Ptr(title),
		ulFlags:        bifReturnOnlyFSDirs | bifEditBox | bifNewDialogStyle | bifShareable,
	}
	var initialPtr *uint16
	if initial != "" {
		initialPtr = utf16Ptr(initial)
		info.lpfn = folderPickerCallback
		info.lParam = uintptr(unsafe.Pointer(initialPtr))
	}
	defer runtime.KeepAlive(initialPtr)

	pidl, _, callErr := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&info)))
	if pidl == 0 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return "", false, callErr
		}
		return "", false, nil
	}
	defer procCoTaskMemFree.Call(pidl)

	pathBuffer := make([]uint16, 32768)
	result, _, callErr := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&pathBuffer[0])))
	if result == 0 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return "", false, callErr
		}
		return "", false, errors.New("Windows could not resolve the selected folder")
	}
	selectedPath := strings.TrimSpace(syscall.UTF16ToString(pathBuffer))
	if selectedPath == "" {
		return "", false, errors.New("the selected folder path was empty")
	}
	return selectedPath, true, nil
}

func shellOpen(target string) error {
	allowForegroundHandoff()
	result, _, callErr := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr(target))),
		0,
		0,
		swShowNormal,
	)
	if result <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return callErr
		}
		return fmt.Errorf("Windows could not open the requested item, ShellExecute result %d", result)
	}
	return nil
}

func shellReveal(target string) error {
	target = filepath.Clean(strings.TrimSpace(target))
	owner := findApplicationWindow()
	bringWindowToFront(owner)
	existing := explorerWindows()
	allowForegroundHandoff()

	params := `/select,"` + target + `"`
	result, _, callErr := procShellExecuteW.Call(
		owner,
		uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr("explorer.exe"))),
		uintptr(unsafe.Pointer(utf16Ptr(params))),
		0,
		swShowNormal,
	)
	if result <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return callErr
		}
		return fmt.Errorf("Windows Explorer could not reveal the requested item, ShellExecute result %d", result)
	}
	go bringExplorerToFront(target, existing)
	return nil
}

func shellOpenFolder(target string) error {
	target = filepath.Clean(strings.TrimSpace(target))
	info, err := os.Stat(target)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("the requested path is not a folder: %s", target)
	}

	owner := findApplicationWindow()
	bringWindowToFront(owner)
	existing := explorerWindows()
	allowForegroundHandoff()
	params := `"` + target + `"`
	result, _, callErr := procShellExecuteW.Call(
		owner,
		uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr("explorer.exe"))),
		uintptr(unsafe.Pointer(utf16Ptr(params))),
		0,
		swShowNormal,
	)
	if result <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return callErr
		}
		return fmt.Errorf("Windows Explorer could not open the requested folder, ShellExecute result %d", result)
	}
	go bringExplorerToFront(target, existing)
	return nil
}

func terminateProcessTree(pid int) {
	if pid <= 0 {
		return
	}
	command := exec.Command("taskkill.exe", "/PID", strconv.Itoa(pid), "/T", "/F")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	_ = command.Run()
}

func windowText(hwnd uintptr) string {
	length, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if length == 0 {
		return ""
	}
	buffer := make([]uint16, int(length)+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return syscall.UTF16ToString(buffer)
}

func windowClass(hwnd uintptr) string {
	buffer := make([]uint16, 256)
	procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return syscall.UTF16ToString(buffer)
}

// isApplicationTitle matches this application's window titles under the
// current name and the name earlier versions used, so a rollback to an older
// version is still recognised.
func isApplicationTitle(title string) bool {
	title = strings.ToLower(title)
	return strings.Contains(title, strings.ToLower(displayName)) || strings.Contains(title, strings.ToLower(appName))
}

func findApplicationWindow() uintptr {
	var found uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		visible, _, _ := procIsWindowVisible.Call(hwnd)
		if visible == 0 {
			return 1
		}
		if !isApplicationTitle(windowText(hwnd)) {
			return 1
		}
		found = hwnd
		return 0
	})
	procEnumWindows.Call(callback, 0)
	return found
}

func bringWindowToFront(hwnd uintptr) {
	if hwnd == 0 {
		return
	}

	// Preserve the application's current window state. Calling SW_RESTORE on a
	// maximized window changes it back to its normal size, which made Open Folder
	// and Load Previous Report unexpectedly un-maximize the exporter. Only restore
	// a window when Windows reports that it is actually minimized.
	isMinimized, _, _ := procIsIconic.Call(hwnd)
	if isMinimized != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}

	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
}

// withForegroundInput runs action while this thread shares the input queue of
// the current foreground window. The backend is never the foreground process
// (the guest browser received the click), so Windows otherwise refuses its
// SetForegroundWindow requests and new windows open behind the application.
func withForegroundInput(action func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var message [48]byte
	procPeekMessageW.Call(uintptr(unsafe.Pointer(&message[0])), 0, 0, 0, 0) // ensure this thread has a message queue
	current, _, _ := procGetCurrentThreadId.Call()
	foreground, _, _ := procGetForegroundWindow.Call()
	var attached uintptr
	if foreground != 0 {
		thread, _, _ := procGetWindowThreadPID.Call(foreground, 0)
		if thread != 0 && thread != current {
			if ok, _, _ := procAttachThreadInput.Call(current, thread, 1); ok != 0 {
				attached = thread
			}
		}
	}
	action()
	if attached != 0 {
		procAttachThreadInput.Call(current, attached, 0)
	}
}

// allowForegroundHandoff lets the program about to be started through the
// shell (Explorer, Word, Notepad, the default browser) activate its own window.
func allowForegroundHandoff() {
	withForegroundInput(func() { procAllowSetForeground.Call(uintptr(0xFFFFFFFF)) }) // ASFW_ANY
}

// forceWindowToFront activates hwnd; if activation is still refused it raises
// the window above the others without leaving it always-on-top.
func forceWindowToFront(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	withForegroundInput(func() {
		if minimized, _, _ := procIsIconic.Call(hwnd); minimized != 0 {
			procShowWindow.Call(hwnd, swRestore)
		}
		procBringWindowToTop.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
	})
	if now, _, _ := procGetForegroundWindow.Call(); now == hwnd {
		return true
	}
	const noMoveNoSizeNoActivate = 0x0002 | 0x0001 | 0x0010
	procSetWindowPos.Call(hwnd, ^uintptr(0), 0, 0, 0, 0, noMoveNoSizeNoActivate) // HWND_TOPMOST
	procSetWindowPos.Call(hwnd, ^uintptr(1), 0, 0, 0, 0, noMoveNoSizeNoActivate) // HWND_NOTOPMOST
	return false
}

// explorerWindows lists visible File Explorer folder windows in Z order.
func explorerWindows() []uintptr {
	var windows []uintptr
	callback := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		if visible, _, _ := procIsWindowVisible.Call(hwnd); visible != 0 {
			className := strings.ToLower(windowClass(hwnd))
			if className == "cabinetwclass" || className == "explorewclass" {
				windows = append(windows, hwnd)
			}
		}
		return 1
	})
	procEnumWindows.Call(callback, 0)
	return windows
}

// chooseExplorerWindow prefers the window Explorer just created for the
// target. An older window already showing the folder, or a new window whose
// title is not the folder name (localized or special folders), is accepted
// only after a short wait so the new, titled window can appear first.
func chooseExplorerWindow(windows []uintptr, titles []string, known map[uintptr]bool, expectedTitle string, elapsed time.Duration) uintptr {
	var newMatch, newAny, oldMatch uintptr
	for i, hwnd := range windows {
		matches := expectedTitle != "" && strings.Contains(strings.ToLower(titles[i]), expectedTitle)
		switch {
		case !known[hwnd] && matches && newMatch == 0:
			newMatch = hwnd
		case !known[hwnd] && newAny == 0:
			newAny = hwnd
		case known[hwnd] && matches && oldMatch == 0:
			oldMatch = hwnd
		}
	}
	switch {
	case newMatch != 0:
		return newMatch
	case oldMatch != 0 && elapsed >= 700*time.Millisecond:
		return oldMatch
	case newAny != 0 && elapsed >= 1500*time.Millisecond:
		return newAny
	}
	return 0
}

func bringExplorerToFront(target string, existing []uintptr) {
	target = filepath.Clean(strings.TrimSpace(target))
	expectedTitle := strings.ToLower(filepath.Base(target))
	if info, err := os.Stat(target); err == nil && !info.IsDir() {
		expectedTitle = strings.ToLower(filepath.Base(filepath.Dir(target)))
	}
	known := make(map[uintptr]bool, len(existing))
	for _, hwnd := range existing {
		known[hwnd] = true
	}
	start := time.Now()
	for time.Since(start) < 6*time.Second {
		windows := explorerWindows()
		titles := make([]string, len(windows))
		for i, hwnd := range windows {
			titles[i] = windowText(hwnd)
		}
		if hwnd := chooseExplorerWindow(windows, titles, known, expectedTitle, time.Since(start)); hwnd != 0 {
			for attempt := 0; attempt < 3 && !forceWindowToFront(hwnd); attempt++ {
				time.Sleep(150 * time.Millisecond)
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func applyBrowserWindowIcon(iconPath string) {
	if strings.TrimSpace(iconPath) == "" {
		return
	}
	iconPtr, err := syscall.UTF16PtrFromString(iconPath)
	if err != nil {
		return
	}
	bigIcon, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(iconPtr)), imageIcon, 64, 64, lrLoadFromFile)
	smallIcon, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(iconPtr)), imageIcon, 32, 32, lrLoadFromFile)
	if bigIcon == 0 && smallIcon == 0 {
		return
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		matched := false
		callback := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
			visible, _, _ := procIsWindowVisible.Call(hwnd)
			if visible == 0 {
				return 1
			}
			if !isApplicationTitle(windowText(hwnd)) {
				return 1
			}
			className := strings.ToLower(windowClass(hwnd))
			if !strings.Contains(className, "chrome_widgetwin") {
				return 1
			}
			if bigIcon != 0 {
				procSendMessageW.Call(hwnd, wmSetIcon, iconBig, bigIcon)
			}
			if smallIcon != 0 {
				procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, smallIcon)
			}
			matched = true
			return 1
		})
		procEnumWindows.Call(callback, 0)
		if matched {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func openInterfaceURL(address, profile string) (*exec.Cmd, string, error) {
	if err := writeBrowserOwner(profile); err != nil {
		return nil, "", err
	}
	found := 0
	var blocked, failed []string
	for _, candidate := range browserCandidates() {
		if info, err := os.Stat(candidate); err != nil || info.IsDir() {
			continue
		}
		found++
		if policy := guestPolicyBlock(candidate); policy != "" {
			blocked = append(blocked, browserDisplayName(candidate)+" guest browsing is turned off by policy ("+policy+").")
			continue
		}
		command := exec.Command(candidate, browserArguments(address, profile)...)
		err := command.Start()
		if err == nil {
			return command, profile, nil
		}
		failed = append(failed, browserDisplayName(candidate)+" could not be started from "+candidate+": "+err.Error())
	}
	// No browser ever used this app-owned profile folder; do not leave it behind.
	_ = os.RemoveAll(profile)
	return nil, "", browserLaunchError(found, blocked, failed)
}

func powershellPath() string {
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		systemRoot = `C:\Windows`
	}
	candidate := filepath.Join(systemRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return "powershell.exe"
}

func queryPowerShellVersion(path string) string {
	command := exec.Command(path, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", "$PSVersionTable.PSVersion.ToString()")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	output, err := command.Output()
	if err != nil {
		return "Available"
	}
	value := strings.TrimSpace(string(output))
	if value == "" {
		return "Available"
	}
	return value
}

// defaultOutputRoot is the output folder until the operator chooses one:
// a folder of its own in Documents, so reports, reads, plans and packages
// never land loose on the Desktop (2026-12-02).
func defaultOutputRoot() string {
	documents := documentsFolder()
	if documents == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			documents = filepath.Join(home, "Documents")
		}
	}
	if documents != "" {
		if info, err := os.Stat(documents); err == nil && info.IsDir() {
			return filepath.Join(documents, displayName)
		}
	}
	return `C:\ServerInventory`
}

func randomHex(bytesCount int) (string, error) {
	data := make([]byte, bytesCount)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(data)), nil
}

func safeName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "SERVER"
	}
	invalid := `<>:"/\\|?*`
	var builder strings.Builder
	for _, character := range value {
		if character < 32 || strings.ContainsRune(invalid, character) {
			builder.WriteByte('_')
		} else {
			builder.WriteRune(character)
		}
	}
	result := strings.Trim(builder.String(), " .")
	if result == "" {
		return "SERVER"
	}
	return result
}

func testOutputWritable(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("select an output parent directory")
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("the output directory could not be created or accessed: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("the output directory could not be inspected: %w", err)
	}
	if !info.IsDir() {
		return errors.New("the selected output path is not a directory")
	}
	testFile, err := os.CreateTemp(path, ".server-inventory-write-test-*.tmp")
	if err != nil {
		return fmt.Errorf("the selected output directory is not writable: %w", err)
	}
	name := testFile.Name()
	if _, err := testFile.WriteString("write test"); err != nil {
		_ = testFile.Close()
		_ = os.Remove(name)
		return fmt.Errorf("the selected output directory failed a write test: %w", err)
	}
	if err := testFile.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("the selected output directory failed to close its write-test file: %w", err)
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("the selected output directory failed to remove its write-test file: %w", err)
	}
	return nil
}

func writeEmbeddedFile(name, destination string) (string, error) {
	data, err := embeddedPayloads.ReadFile(name)
	if err != nil {
		return "", fmt.Errorf("could not read embedded %s: %w", name, err)
	}
	expected := sha256.Sum256(data)
	if err := os.WriteFile(destination, data, 0600); err != nil {
		return "", fmt.Errorf("could not write temporary %s: %w", name, err)
	}
	written, err := os.ReadFile(destination)
	if err != nil {
		return "", fmt.Errorf("could not verify temporary %s: %w", name, err)
	}
	actual := sha256.Sum256(written)
	if actual != expected {
		return "", fmt.Errorf("temporary %s failed its SHA-256 integrity check", name)
	}
	return strings.ToUpper(hex.EncodeToString(expected[:])), nil
}

func writeRuntimeFiles(directory string) (collectorPath, wrapperPath, validatorPath, collectorHash, wrapperHash string, err error) {
	collectorPath = filepath.Join(directory, "Export-ServerInventory.ps1")
	wrapperPath = filepath.Join(directory, "Run-Inventory.ps1")
	validatorPath = filepath.Join(directory, "Validate-Payloads.ps1")

	collectorHash, err = writeEmbeddedFile("Export-ServerInventory.ps1", collectorPath)
	if err != nil {
		return "", "", "", "", "", err
	}
	wrapperHash, err = writeEmbeddedFile("Run-Inventory.ps1", wrapperPath)
	if err != nil {
		return "", "", "", "", "", err
	}

	validator := []byte("\xef\xbb\xbf" + `[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)][string]$CollectorPath,
    [Parameter(Mandatory = $true)][string]$WrapperPath
)
$ErrorActionPreference = 'Stop'
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }
if (-not $PSVersionTable -or $PSVersionTable.PSVersion.Major -lt 3) {
    Write-Error ('Windows PowerShell 3.0 or later is required. Detected: ' + $PSVersionTable.PSVersion.ToString())
    exit 10
}
foreach ($scriptPath in @($CollectorPath, $WrapperPath)) {
    $tokens = $null
    $parseErrors = $null
    [System.Management.Automation.Language.Parser]::ParseFile($scriptPath, [ref]$tokens, [ref]$parseErrors) | Out-Null
    if ($parseErrors -and $parseErrors.Count -gt 0) {
        foreach ($parseError in $parseErrors) {
            Write-Error ("{0}: line {1}, column {2}: {3}" -f $scriptPath, $parseError.Extent.StartLineNumber, $parseError.Extent.StartColumnNumber, $parseError.Message)
        }
        exit 2
    }
    Write-Output ("Parser validation passed: " + $scriptPath)
}
exit 0
`)
	if err := os.WriteFile(validatorPath, validator, 0600); err != nil {
		return "", "", "", "", "", fmt.Errorf("could not write parser validator: %w", err)
	}
	return collectorPath, wrapperPath, validatorPath, collectorHash, wrapperHash, nil
}

func stripUTF8BOM(data []byte) []byte {
	return bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
}

func readRunResult(path string) (runResult, error) {
	var result runResult
	data, err := os.ReadFile(path)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(stripUTF8BOM(data), &result); err != nil {
		return result, err
	}
	return result, nil
}

func readZipEntry(entry *zip.File) ([]byte, error) {
	reader, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func requireNonEmptyFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("expected a file but found a directory")
	}
	if info.Size() <= 0 {
		return errors.New("file is empty")
	}
	return nil
}

func validateCompletedOutput(packagePath, zipPath, runID string) error {
	docxReportPath := filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.docx")
	htmlReportPath := filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.html")
	summaryTextPath := filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Summary.txt")
	required := []string{
		filepath.Join(packagePath, "00-Summary", "READ-FIRST-Server-Summary.txt"),
		filepath.Join(packagePath, "00-Summary", "Collector-Results.csv"),
		filepath.Join(packagePath, "00-Summary", "COLLECTION-COMPLETED.json"),
		filepath.Join(packagePath, "00-Summary", "EXECUTABLE-VALIDATION-SUCCEEDED.txt"),
		filepath.Join(packagePath, "Logs", "Collection.log"),
		filepath.Join(packagePath, "SHA256-Manifest.csv"),
		docxReportPath,
		htmlReportPath,
		summaryTextPath,
		zipPath,
		zipPath + ".sha256.txt",
	}
	var problems []string
	for _, path := range required {
		if err := requireNonEmptyFile(path); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("required output validation failed:\n%s", strings.Join(problems, "\n"))
	}

	docxArchive, err := zip.OpenReader(docxReportPath)
	if err != nil {
		return fmt.Errorf("could not open the consolidated Word report as an Open XML package: %w", err)
	}
	docxParts := map[string]*zip.File{}
	for _, entry := range docxArchive.File {
		docxParts[filepath.ToSlash(entry.Name)] = entry
	}
	requiredDocxParts := []string{
		"[Content_Types].xml",
		"word/document.xml",
		"word/styles.xml",
		"word/settings.xml",
		"word/_rels/document.xml.rels",
	}
	for _, partName := range requiredDocxParts {
		if docxParts[partName] == nil {
			_ = docxArchive.Close()
			return fmt.Errorf("the consolidated Word report is missing required Open XML part %q", partName)
		}
	}
	documentData, err := readZipEntry(docxParts["word/document.xml"])
	if err != nil {
		_ = docxArchive.Close()
		return fmt.Errorf("could not read the Word report document body: %w", err)
	}
	if !bytes.Contains(documentData, []byte("Server Inventory and Configuration Report")) {
		_ = docxArchive.Close()
		return errors.New("the Word report document body did not contain the expected report title")
	}
	relationshipData, err := readZipEntry(docxParts["word/_rels/document.xml.rels"])
	if err != nil {
		_ = docxArchive.Close()
		return fmt.Errorf("could not read the Word report document relationships: %w", err)
	}
	if !bytes.Contains(relationshipData, []byte("/relationships/styles")) || !bytes.Contains(relationshipData, []byte("/relationships/settings")) {
		_ = docxArchive.Close()
		return errors.New("the Word report is missing required document relationships for styles or settings")
	}
	if err := docxArchive.Close(); err != nil {
		return fmt.Errorf("could not close the consolidated Word report package: %w", err)
	}

	markerPath := filepath.Join(packagePath, "00-Summary", "COLLECTION-COMPLETED.json")
	data, err := os.ReadFile(markerPath)
	if err != nil {
		return fmt.Errorf("could not read the completion marker: %w", err)
	}
	var marker completionMarker
	if err := json.Unmarshal(stripUTF8BOM(data), &marker); err != nil {
		return fmt.Errorf("could not parse the completion marker: %w", err)
	}
	if marker.Status != "Completed" {
		return fmt.Errorf("completion marker status was %q instead of %q", marker.Status, "Completed")
	}
	if !strings.EqualFold(marker.RunID, runID) {
		return fmt.Errorf("completion marker Run ID %q did not match expected Run ID %q", marker.RunID, runID)
	}
	if !strings.EqualFold(marker.DocxReportPath, docxReportPath) {
		return fmt.Errorf("completion marker Word report path %q did not match expected path %q", marker.DocxReportPath, docxReportPath)
	}
	if !strings.EqualFold(marker.HtmlReportPath, htmlReportPath) {
		return fmt.Errorf("completion marker HTML report path %q did not match expected path %q", marker.HtmlReportPath, htmlReportPath)
	}
	if !strings.EqualFold(marker.SummaryTextPath, summaryTextPath) {
		return fmt.Errorf("completion marker summary path %q did not match expected path %q", marker.SummaryTextPath, summaryTextPath)
	}
	return nil
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	output, err := os.Create(destination)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	if copyErr == nil {
		copyErr = output.Sync()
	}
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func existingFile(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() && info.Size() > 0 {
		return path
	}
	return ""
}

func locateInventoryReport(folder string) (htmlPath, docxPath, summaryPath, packagePath, reportName string, err error) {
	folder = filepath.Clean(strings.TrimSpace(folder))
	info, statErr := os.Stat(folder)
	if statErr != nil {
		err = fmt.Errorf("the selected report folder could not be accessed: %w", statErr)
		return
	}
	if !info.IsDir() {
		err = errors.New("the selected report location is not a folder")
		return
	}

	htmlCandidates := []string{
		filepath.Join(folder, "OPEN-FIRST - Server Inventory Report.html"),
		filepath.Join(folder, "OPEN-FIRST - Server Rebuild Report.html"),
	}
	for _, candidate := range htmlCandidates {
		if existingFile(candidate) != "" {
			htmlPath = candidate
			break
		}
	}
	if htmlPath == "" {
		matches, _ := filepath.Glob(filepath.Join(folder, "OPEN-FIRST*.html"))
		for _, candidate := range matches {
			if existingFile(candidate) != "" {
				htmlPath = candidate
				break
			}
		}
	}
	if htmlPath == "" {
		err = errors.New("no consolidated HTML inventory report was found in the selected folder")
		return
	}

	docxCandidates := []string{
		filepath.Join(folder, "OPEN-FIRST - Server Inventory Report.docx"),
		filepath.Join(folder, "OPEN-FIRST - Server Rebuild Report.docx"),
	}
	for _, candidate := range docxCandidates {
		if existingFile(candidate) != "" {
			docxPath = candidate
			break
		}
	}
	summaryCandidates := []string{
		filepath.Join(folder, "OPEN-FIRST - Server Inventory Summary.txt"),
		filepath.Join(folder, "OPEN-FIRST - Server Rebuild Summary.txt"),
	}
	for _, candidate := range summaryCandidates {
		if existingFile(candidate) != "" {
			summaryPath = candidate
			break
		}
	}
	packagePath = folder
	reportName = filepath.Base(folder)
	return
}

func (a *application) setLoadedReport(htmlPath, packagePath, docxPath, summaryPath, reportName string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.loadedReportPath = htmlPath
	a.loadedReportPackage = packagePath
	a.loadedReportDocxPath = docxPath
	a.loadedReportSummaryPath = summaryPath
	a.loadedReportName = reportName
	a.loadedReportSerial++
}

// signedInAccountName is DOMAIN\user of the account running this
// application, offered as the guest account for PowerShell Direct (which
// still needs that account's password: it cannot reuse the sign-in).
func signedInAccountName() string {
	user := strings.TrimSpace(os.Getenv("USERNAME"))
	if user == "" {
		return ""
	}
	if domain := strings.TrimSpace(os.Getenv("USERDOMAIN")); domain != "" {
		return domain + `\` + user
	}
	return user
}

func newApplication() (*application, error) {
	token, err := randomHex(24)
	if err != nil {
		return nil, err
	}
	computerName := strings.TrimSpace(os.Getenv("COMPUTERNAME"))
	if computerName == "" {
		computerName = "This server"
	}
	psPath := powershellPath()
	cliToken, err := randomHex(24)
	if err != nil {
		return nil, err
	}
	app := &application{
		token:               token,
		cliToken:            cliToken,
		computerName:        computerName,
		signedInAccount:     signedInAccountName(),
		admin:               isAdministrator(),
		powerShellPath:      psPath,
		powerShellVersion:   queryPowerShellVersion(psPath),
		defaultOutputRoot:   defaultOutputRoot(),
		completedCollectors: make(map[string]bool),
		shutdown:            make(chan struct{}),
		lastClientActivity:  time.Now(),
	}
	app.state = internalState{
		Status: "idle",
		Phase:  "Ready", Message: "Choose an output directory and review the collection scope.",
		CurrentStep: "No active collector.",
		Progress:    0,
	}
	if err := app.initializeUpdater(); err != nil {
		return nil, fmt.Errorf("update system initialization failed: %w", err)
	}
	if savedOutputRoot := app.loadSavedOutputRoot(); savedOutputRoot != "" {
		app.defaultOutputRoot = savedOutputRoot
	}
	app.loadCollectionPreferences()
	app.moveOutputOffDesktop()
	app.uiSettings = loadUISettings(app.update.settingsDir)
	setUITimeFormat(app.uiSettings.TimeFormat)
	app.prodGuard = newPGGuard(loadPGSettings(app.update.settingsDir))
	app.pointPolicy = loadVMPointPolicy(app.update.settingsDir)
	app.vcRemember = newVCRemember(filepath.Join(app.update.settingsDir, "vcenter-signins.json"), replSeal, replUnseal)
	setVDDKFolder(loadVDDKSettings(app.update.settingsDir).Folder)
	app.connectors()
	return app, nil
}

func (a *application) setLastClientActivity() {
	a.mu.Lock()
	a.lastClientActivity = time.Now()
	a.mu.Unlock()
}

func (a *application) appendLog(text string) {
	text = strings.TrimRight(text, "\r\n")
	if text == "" {
		return
	}
	a.mu.Lock()
	entry := logEntry{Index: a.nextLogIndex, Text: text}
	a.nextLogIndex++
	a.logs = append(a.logs, entry)
	if a.launcherLog != nil {
		_, _ = a.launcherLog.WriteString(text + "\r\n")
	}
	a.parseLineLocked(text)
	a.mu.Unlock()
}

func (a *application) logLauncher(format string, values ...any) {
	message := fmt.Sprintf(format, values...)
	a.appendLog(fmt.Sprintf("%s [GUI] %s", uiLogStamp(time.Now()), message))
}

func (a *application) parseLineLocked(line string) {
	if a.parseACLExportLineLocked(line) {
		return
	}
	upper := strings.ToUpper(line)
	if strings.Contains(upper, "[WARN]") {
		a.state.WarningCount++
	}
	if strings.Contains(upper, "[ERROR]") {
		a.state.ErrorCount++
	}

	if marker := strings.Index(line, "Starting: "); marker >= 0 {
		name := strings.TrimSpace(line[marker+len("Starting: "):])
		if name != "" {
			a.state.CurrentStep = name
			if strings.EqualFold(name, "Consolidated inventory report generation") {
				a.state.Phase = "Generating consolidated reports"
				if a.state.Progress < 91 {
					a.state.Progress = 91
				}
			} else {
				a.state.Phase = "Collecting server configuration"
				if a.state.Progress < 8 {
					a.state.Progress = 8
				}
			}
			a.state.Message = "The collector is processing " + name + "."
		}
	}

	completeMarker := "Completed: "
	failedMarker := "Failed: "
	collectorName := ""
	if marker := strings.Index(line, completeMarker); marker >= 0 {
		collectorName = strings.TrimSpace(line[marker+len(completeMarker):])
	} else if marker := strings.Index(line, failedMarker); marker >= 0 {
		collectorName = strings.TrimSpace(line[marker+len(failedMarker):])
		if dot := strings.Index(collectorName, ". "); dot >= 0 {
			collectorName = collectorName[:dot]
		}
	}
	if collectorName != "" && !a.completedCollectors[collectorName] {
		a.completedCollectors[collectorName] = true
		a.state.CompletedSteps++
		progress := 8 + (a.state.CompletedSteps * 82 / maximumCollectors)
		if progress > 92 {
			progress = 92
		}
		if progress > a.state.Progress {
			a.state.Progress = progress
		}
	}

	if strings.Contains(upper, "VALIDATING THE EMBEDDED COLLECTOR") || strings.Contains(upper, "PARSER VALIDATION") {
		a.state.Phase = "Validating embedded scripts"
		a.state.Message = "The embedded PowerShell collector and execution wrapper are being checked."
		if a.state.Progress < 4 {
			a.state.Progress = 4
		}
	}
	if strings.Contains(upper, "STARTING INVENTORY COLLECTION") {
		a.state.Phase = "Starting collection"
		a.state.Message = "The PowerShell inventory collector is starting."
		if a.state.Progress < 7 {
			a.state.Progress = 7
		}
	}
	if strings.Contains(upper, "COLLECTOR RETURNED. VALIDATING REQUIRED OUTPUT") {
		a.state.Phase = "Validating generated output"
		a.state.Message = "The consolidated reports and supporting package are being validated."
		if a.state.Progress < 95 {
			a.state.Progress = 95
		}
	}
	if strings.Contains(upper, "FOUND AND VALIDATED") {
		a.state.Phase = "Final validation"
		a.state.Message = "PowerShell validation passed. The GUI is performing an independent final check."
		if a.state.Progress < 97 {
			a.state.Progress = 97
		}
	}
}

func (a *application) snapshot(since int) stateResponse {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastClientActivity = time.Now()
	if since < 0 {
		since = 0
	}
	logs := make([]logEntry, 0)
	for _, entry := range a.logs {
		if entry.Index >= since {
			logs = append(logs, entry)
		}
	}
	startedMs := int64(0)
	endedMs := int64(0)
	if !a.state.StartedAt.IsZero() {
		startedMs = a.state.StartedAt.UnixNano() / int64(time.Millisecond)
	}
	if !a.state.EndedAt.IsZero() {
		endedMs = a.state.EndedAt.UnixNano() / int64(time.Millisecond)
	}
	return stateResponse{
		ACLExport:               a.state.ACLExport,
		CollectionPreferences:   a.collectionPreferences,
		UI:                      a.uiSettings,
		RoleDetect:              a.roleDetectStateLocked(),
		Production:              a.prodGuard.View(),
		RecoveryPoints:          a.pointPolicy,
		TargetCheckpoints:       a.targetCheckpointsLocked(),
		TargetCheckpointScan:    a.targetCheckpointScanLocked(),
		AppVersion:              appVersion,
		Closing:                 a.closing,
		CollectorVersion:        collectorVersion,
		Update:                  a.updateSnapshot(),
		BuildIdentity:           binaryIdentityMarker,
		ComputerName:            a.computerName,
		SignedInAccount:         a.signedInAccount,
		IsAdministrator:         a.admin,
		PowerShellPath:          a.powerShellPath,
		PowerShellVersion:       a.powerShellVersion,
		DefaultOutputRoot:       a.defaultOutputRoot,
		Status:                  a.state.Status,
		Phase:                   a.state.Phase,
		Message:                 a.state.Message,
		CurrentStep:             a.state.CurrentStep,
		Progress:                a.state.Progress,
		CompletedSteps:          a.state.CompletedSteps,
		TotalSteps:              maximumCollectors,
		WarningCount:            a.state.WarningCount,
		ErrorCount:              a.state.ErrorCount,
		StartedAtUnixMs:         startedMs,
		EndedAtUnixMs:           endedMs,
		Running:                 a.state.Running,
		RunID:                   a.state.RunID,
		OutputRoot:              a.state.OutputRoot,
		PackagePath:             a.state.PackagePath,
		ZipPath:                 a.state.ZipPath,
		DocxReportPath:          a.state.DocxReportPath,
		HtmlReportPath:          a.state.HtmlReportPath,
		SummaryTextPath:         a.state.SummaryTextPath,
		Bundle:                  a.state.Bundle,
		BundleFailed:            a.state.BundleFailed,
		LauncherLogPath:         a.state.LauncherLogPath,
		DiagnosticPath:          a.state.DiagnosticPath,
		LoadedReportAvailable:   strings.TrimSpace(a.loadedReportPath) != "",
		LoadedReportPath:        a.loadedReportPath,
		LoadedReportPackage:     a.loadedReportPackage,
		LoadedReportDocxPath:    a.loadedReportDocxPath,
		LoadedReportSummaryPath: a.loadedReportSummaryPath,
		LoadedReportName:        a.loadedReportName,
		LoadedReportSerial:      a.loadedReportSerial,
		Restore:                 a.restoreSnapshotLocked(),
		ServerMove:              a.serverMoveSnapshotLocked(),
		Migrate:                 a.migrateSnapshotLocked(),
		VMware:                  a.vmwareSnapshotLocked(),
		Convert:                 a.convertSnapshotLocked(),
		Logs:                    logs,
		NextLogIndex:            a.nextLogIndex,
	}
}

func (a *application) authorize(request *http.Request) bool {
	token := request.URL.Query().Get("token")
	if token == "" {
		token = request.Header.Get("X-App-Token")
	}
	if token != "" && strings.EqualFold(token, a.token) {
		return true
	}
	return token != "" && a.cliToken != "" && strings.EqualFold(token, a.cliToken) && cliAllowed(request.Method, request.URL.Path)
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func (a *application) requireAuthorization(response http.ResponseWriter, request *http.Request) bool {
	if !a.authorize(request) {
		writeJSON(response, http.StatusForbidden, map[string]any{"ok": false, "error": "The local application token was missing or invalid."})
		return false
	}
	a.setLastClientActivity()
	return true
}

func (a *application) handleIndex(response http.ResponseWriter, request *http.Request) {
	if !a.authorize(request) {
		http.Error(response, "This local application link is invalid or expired.", http.StatusForbidden)
		return
	}
	a.setLastClientActivity()
	data, err := embeddedPayloads.ReadFile("index.html")
	if err != nil {
		http.Error(response, "The embedded interface could not be loaded.", http.StatusInternalServerError)
		return
	}
	html := string(data)
	html = strings.ReplaceAll(html, "__TOKEN__", a.token)
	html = strings.ReplaceAll(html, "__APP_VERSION__", appVersion)
	html = strings.ReplaceAll(html, "__COLLECTOR_VERSION__", collectorVersion)
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.Header().Set("Content-Security-Policy", applicationPageCSP)
	_, _ = io.WriteString(response, html)
}

func (a *application) handleState(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	since, _ := strconv.Atoi(request.URL.Query().Get("since"))
	writeJSON(response, http.StatusOK, a.snapshot(since))
}

func (a *application) handleBrowse(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if !a.beginCriticalOperation() {
		writeJSON(response, http.StatusConflict, map[string]any{"error": "An update is being installed."})
		return
	}
	defer a.endCriticalOperation()

	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	a.mu.Lock()
	running := a.state.Running
	a.mu.Unlock()
	if running {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The output directory cannot be changed while a collection is running."})
		return
	}
	selectedPath, selected, err := chooseFolder("Select the parent directory for the server inventory package.")
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !selected {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": ""})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "path": selectedPath})
}

func (a *application) handleBrowseReport(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if !a.beginCriticalOperation() {
		writeJSON(response, http.StatusConflict, map[string]any{"error": "An update is being installed."})
		return
	}
	defer a.endCriticalOperation()

	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	selectedPath, selected, err := chooseFolder("Select a server inventory package folder containing an HTML report.")
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if !selected {
		writeJSON(response, http.StatusOK, map[string]any{"ok": true, "selected": false})
		return
	}
	htmlPath, docxPath, summaryPath, packagePath, reportName, err := locateInventoryReport(selectedPath)
	if err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	a.setLoadedReport(htmlPath, packagePath, docxPath, summaryPath, reportName)
	writeJSON(response, http.StatusOK, map[string]any{
		"ok":          true,
		"selected":    true,
		"reportName":  reportName,
		"reportPath":  htmlPath,
		"packagePath": packagePath,
		"docxPath":    docxPath,
		"summaryPath": summaryPath,
	})
}

func (a *application) handleCurrentReport(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodGet {
		http.Error(response, "GET is required.", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	path := a.loadedReportPath
	a.mu.Unlock()
	if existingFile(path) == "" {
		http.Error(response, "No inventory report is currently loaded.", http.StatusNotFound)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		http.Error(response, "The inventory report could not be opened.", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		http.Error(response, "The inventory report could not be inspected.", http.StatusInternalServerError)
		return
	}
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	response.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'")
	response.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
	_, _ = io.Copy(response, file)
}

func (a *application) handleStart(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	var startRequest collectionStartRequest
	decoder := json.NewDecoder(io.LimitReader(request.Body, 64*1024))
	if err := decoder.Decode(&startRequest); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The collection settings were invalid: " + err.Error()})
		return
	}
	options := startRequest.collectionOptions
	bundlePassphrase, bundleConfirm := startRequest.BundlePassphrase, startRequest.BundlePassphraseConfirm
	startRequest.BundlePassphrase, startRequest.BundlePassphraseConfirm = "", ""
	if options.MigrationBundle {
		if !a.admin {
			writeJSON(response, http.StatusForbidden, map[string]any{"ok": false, "error": "Preparing a package for a new server needs administrator rights, because it exports certificates with their private keys and the IIS passwords. Run the application as administrator, or turn that option off."})
			return
		}
		if err := checkBundlePassphrase(bundlePassphrase, bundleConfirm); err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		limit, err := normalizeBundleLimit(options.BundleContentLimitGB)
		if err != nil {
			writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		options.BundleContentLimitGB = limit
	} else {
		bundlePassphrase = ""
	}
	bundleConfirm = ""
	if options.EventLogDays == 0 {
		options.EventLogDays = 30
	}
	if err := validateCollectionOptions(&options); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if err := testOutputWritable(options.OutputRoot); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}

	a.mu.Lock()
	if a.state.Running || a.installing {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A server inventory collection is already running."})
		return
	}
	if a.restoreBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A restore is running. Wait for it to finish before collecting."})
		return
	}
	if a.migrateBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A file migration step is running. Wait for it to finish before collecting."})
		return
	}
	if a.vmwareBlocksCollectionLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A VMware step is running (" + vmActionName(a.vmware.action) + "). Wait for it to finish before collecting."})
		return
	}
	if a.convertBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A disk conversion is running. Wait for it to finish, or stop it, before collecting."})
		return
	}
	a.mu.Unlock()

	runID, err := randomHex(16)
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "A secure run identifier could not be generated: " + err.Error()})
		return
	}
	packageName := fmt.Sprintf("%s_ServerInventory_%s_%s", safeName(a.computerName), time.Now().Format("20060102_150405"), runID[:8])
	packagePath := filepath.Join(options.OutputRoot, packageName)
	zipPath := filepath.Join(options.OutputRoot, packageName+".zip")
	launcherLogPath := filepath.Join(options.OutputRoot, packageName+"_GUI-Launcher.log")

	a.mu.Lock()
	if a.state.Running || a.installing {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A server inventory collection is already running."})
		return
	}
	if a.restoreBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A restore is running. Wait for it to finish before collecting."})
		return
	}
	if a.migrateBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A file migration step is running. Wait for it to finish before collecting."})
		return
	}
	if a.vmwareBlocksCollectionLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A VMware step is running (" + vmActionName(a.vmware.action) + "). Wait for it to finish before collecting."})
		return
	}
	if a.convertBusyLocked() {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A disk conversion is running. Wait for it to finish, or stop it, before collecting."})
		return
	}
	a.state = internalState{
		Status:          "running",
		Phase:           "Preparing collection",
		Message:         "The output directory and embedded collector are being prepared.",
		CurrentStep:     "Preflight validation",
		Progress:        2,
		StartedAt:       time.Now(),
		Running:         true,
		RunID:           runID,
		OutputRoot:      options.OutputRoot,
		PackagePath:     packagePath,
		ZipPath:         zipPath,
		DocxReportPath:  filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.docx"),
		HtmlReportPath:  filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Report.html"),
		SummaryTextPath: filepath.Join(packagePath, "OPEN-FIRST - Server Inventory Summary.txt"),
		LauncherLogPath: launcherLogPath,
	}
	a.saveApplicationSettings(options.OutputRoot)
	preferenceErr := a.saveCollectionPreferences(options)
	a.logs = nil
	a.nextLogIndex = 0
	a.completedCollectors = make(map[string]bool)
	a.mu.Unlock()

	go a.runCollection(options, packageName, runID, bundlePassphrase)
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true, "runId": runID, "packagePath": packagePath, "preferencesSaved": preferenceErr == nil})
}

func (a *application) handleCancel(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	a.mu.Lock()
	if !a.state.Running || a.cmd == nil || a.cmd.Process == nil {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "No collection process is currently running."})
		return
	}
	pid := a.cmd.Process.Pid
	a.state.CancelRequested = true
	a.state.Phase = "Canceling collection"
	a.state.Message = "Windows is stopping the PowerShell collector and its child processes."
	a.mu.Unlock()

	command := exec.Command("taskkill.exe", "/PID", strconv.Itoa(pid), "/T", "/F")
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := command.Run(); err != nil {
		a.mu.Lock()
		if a.cmd != nil && a.cmd.Process != nil {
			_ = a.cmd.Process.Kill()
		}
		a.mu.Unlock()
	}
	a.logLauncher("Cancellation was requested by the operator.")
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

func (a *application) handleOpen(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	var input struct {
		Kind string `json:"kind"`
	}
	if err := json.NewDecoder(io.LimitReader(request.Body, 16*1024)).Decode(&input); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The requested item was invalid."})
		return
	}
	a.mu.Lock()
	state := a.state
	loadedReportPath := a.loadedReportPath
	loadedReportPackage := a.loadedReportPackage
	loadedReportDocxPath := a.loadedReportDocxPath
	loadedReportSummaryPath := a.loadedReportSummaryPath
	restoreRollbackPath := a.restore.rollbackPath
	migrateWorkPath := a.migrateWorkPath(a.migrate.source, a.migrate.target)
	a.mu.Unlock()
	var target string
	var urlTarget string
	reveal := false
	switch strings.ToLower(input.Kind) {
	case "folder":
		target = state.PackagePath
	case "docx":
		target = state.DocxReportPath
	case "html":
		target = state.HtmlReportPath
	case "summary":
		target = state.SummaryTextPath
	case "zip":
		target = state.ZipPath
		reveal = true
	case "log":
		target = state.LauncherLogPath
	case "outputroot":
		target = state.OutputRoot
	case "diagnostics":
		target = state.DiagnosticPath
	case "loadedhtml":
		target = loadedReportPath
	case "loadedfolder":
		target = loadedReportPackage
	case "loadeddocx":
		target = loadedReportDocxPath
	case "loadedsummary":
		target = loadedReportSummaryPath
	case "pdf", "loadedpdf":
		source := state.HtmlReportPath
		if strings.EqualFold(input.Kind, "loadedpdf") {
			source = loadedReportPath
		}
		pdf, err := a.inventoryReportPDF(source)
		if err != nil {
			writeUserError(response, http.StatusConflict, &userMsg{Say: "The PDF of the report was not made.", Do: "Open the web page and print it to PDF there, or try again.", Details: err.Error()})
			return
		}
		target = pdf
	case "restorerollback":
		target = restoreRollbackPath
	case "migrationlogs":
		target = migrateWorkPath
	case "updaterelease":
		a.update.mu.Lock()
		manifest := a.update.currentManifest
		a.update.mu.Unlock()
		if manifest == nil || strings.TrimSpace(manifest.ReleaseURL) == "" {
			writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "No update release page is available."})
			return
		}
		urlTarget = manifest.ReleaseURL
	case "repository":
		urlTarget = repositoryURL
	default:
		if chapter, ok := tourChapterURL(input.Kind); ok {
			urlTarget = chapter
			break
		}
		if vmTarget, vmFolder, known := a.vmwareOpenTarget(strings.ToLower(input.Kind)); known {
			target = vmTarget
			if vmFolder {
				if strings.TrimSpace(target) == "" {
					writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "The requested output path is not available."})
					return
				}
				if _, err := os.Stat(target); err != nil {
					writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "The requested output does not exist: " + err.Error()})
					return
				}
				if err := shellOpenFolder(target); err != nil {
					writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "Windows could not open the requested output: " + err.Error()})
					return
				}
				writeJSON(response, http.StatusOK, map[string]any{"ok": true})
				return
			}
			break
		}
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The requested output type was not recognized."})
		return
	}
	if strings.TrimSpace(urlTarget) != "" {
		if err := shellOpen(urlTarget); err != nil {
			writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(response, http.StatusOK, map[string]any{"ok": true})
		return
	}
	if strings.TrimSpace(target) == "" {
		writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "The requested output path is not available."})
		return
	}
	if _, err := os.Stat(target); err != nil {
		writeJSON(response, http.StatusNotFound, map[string]any{"ok": false, "error": "The requested output does not exist: " + err.Error()})
		return
	}
	var err error
	if reveal {
		err = shellReveal(target)
	} else if strings.EqualFold(input.Kind, "folder") || strings.EqualFold(input.Kind, "outputroot") || strings.EqualFold(input.Kind, "diagnostics") || strings.EqualFold(input.Kind, "loadedfolder") || strings.EqualFold(input.Kind, "restorerollback") || strings.EqualFold(input.Kind, "migrationlogs") {
		err = shellOpenFolder(target)
	} else {
		err = shellOpen(target)
	}
	if err != nil {
		writeJSON(response, http.StatusInternalServerError, map[string]any{"ok": false, "error": "Windows could not open the requested output: " + err.Error()})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

func (a *application) handleUpdateCheck(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	var payload struct {
		Manual bool   `json:"manual"`
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(io.LimitReader(request.Body, 8*1024)).Decode(&payload)
	if err := a.beginUpdateCheck(payload.Manual, strings.EqualFold(payload.Reason, "focus")); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

func (a *application) handleUpdateDownload(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	if err := a.beginUpdateDownload(); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true})
}

// handleUpdateChannel saves the update channel (Help > Settings): stable, or
// test to also be offered signed test builds.
func (a *application) handleUpdateChannel(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	var payload struct {
		Channel string `json:"channel"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, 4*1024))
	if err := decoder.Decode(&payload); err != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": "The update channel could not be read."})
		return
	}
	if err := a.setUpdateChannel(strings.ToLower(strings.TrimSpace(payload.Channel))); err != nil {
		writeJSON(response, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true, "update": a.updateSnapshot()})
}

func (a *application) handleUpdateInstall(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	var payload struct {
		StopCopies bool `json:"stopCopies"`
	}
	if request.Body != nil {
		_ = json.NewDecoder(io.LimitReader(request.Body, 4096)).Decode(&payload)
	}
	if err := a.installReadyUpdateWith(payload.StopCopies); err != nil {
		body := map[string]any{"ok": false, "error": err.Error()}
		var copies installCopiesError
		if errors.As(err, &copies) {
			body["stopCopies"] = true
			body["copying"] = copies.names
		}
		writeJSON(response, http.StatusConflict, body)
		return
	}
	writeJSON(response, http.StatusAccepted, map[string]any{"ok": true, "restarting": true})
}

func (a *application) handleReset(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	a.mu.Lock()
	if a.state.Running || a.installing {
		a.mu.Unlock()
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "A running collection cannot be reset."})
		return
	}
	a.state = internalState{
		Status:      "idle",
		Phase:       "Ready",
		Message:     "Choose an output directory and review the collection scope.",
		CurrentStep: "No active collector.",
	}
	a.logs = nil
	a.nextLogIndex = 0
	a.completedCollectors = make(map[string]bool)
	a.mu.Unlock()
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
}

func (a *application) handleShutdown(response http.ResponseWriter, request *http.Request) {
	if !a.requireAuthorization(response, request) {
		return
	}
	if request.Method != http.MethodPost {
		writeJSON(response, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "POST is required."})
		return
	}
	a.mu.Lock()
	running := a.state.Running
	restoring := a.restore.status == "running"
	migrating := a.migrate.action != ""
	vmwareStep := a.vmware.action
	converting := a.convertBusyLocked()
	pushing := a.repl.pushing
	failing := a.repl.failing
	a.mu.Unlock()
	if a.sqlBusy() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a SQL Server cutover, test or rollback runs. Wait for it to finish."})
		return
	}
	if a.directoryFixBusy() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a change to Active Directory or Exchange runs. Wait for it to finish."})
		return
	}
	if a.dcBusy() {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a domain controller step runs (promotion, role moves, demotion or a roll back). Wait for it to finish."})
		return
	}
	if running {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while collection is running. Cancel the collection first."})
		return
	}
	if restoring {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a restore is running. Stop the restore and wait for the current item to finish."})
		return
	}
	if migrating {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a file migration step is running. Stop it first; a stopped copy continues where it left off next time."})
		return
	}
	if vmwareStep != "" {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a VMware step is running. Wait for it to finish, or stop it."})
		return
	}
	if converting {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while a disk conversion is running. Stop it first; a stopped conversion continues where it left off next time."})
		return
	}
	if pushing {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while it installs replication agents. Stop after this server, then close. Replication jobs keep running on the servers either way."})
		return
	}
	if failing {
		writeJSON(response, http.StatusConflict, map[string]any{"ok": false, "error": "The application cannot close while it creates or removes a VM started from replicated copies. Wait a moment for it to finish."})
		return
	}
	writeJSON(response, http.StatusOK, map[string]any{"ok": true})
	go func() {
		time.Sleep(300 * time.Millisecond)
		a.stopServer()
	}()
}

func (a *application) closeLauncherLog() {
	a.mu.Lock()
	logFile := a.launcherLog
	a.launcherLog = nil
	a.mu.Unlock()
	if logFile != nil {
		_ = logFile.Sync()
		_ = logFile.Close()
	}
}

func (a *application) markFailure(message string, canceled bool) {
	a.mu.Lock()
	a.state.Running = false
	a.state.EndedAt = time.Now()
	if canceled {
		a.state.Status = "canceled"
		a.state.Phase = "Collection canceled"
		a.state.Message = "The collection was canceled. Partial output and diagnostic files may remain."
	} else {
		a.state.Status = "failed"
		a.state.Phase = "Collection failed"
		a.state.Message = message
		a.state.ErrorCount++
	}
	a.state.CurrentStep = "Review the execution log for details."
	if a.state.Progress < 3 {
		a.state.Progress = 3
	}
	a.cmd = nil
	a.mu.Unlock()
	a.closeLauncherLog()
}

func (a *application) markSuccess(finalLogPath string) {
	a.mu.Lock()
	a.state.Running = false
	a.state.Status = "success"
	a.state.Phase = "Inventory complete"
	a.state.Message = "The consolidated reports and supporting package passed validation."
	if a.state.Bundle != "" {
		a.state.Message += " " + a.state.Bundle
	}
	a.state.CurrentStep = "Open the engineering report or summary to review the server inventory and configuration information."
	a.state.Progress = 100
	a.state.EndedAt = time.Now()
	a.state.LauncherLogPath = finalLogPath
	a.cmd = nil
	a.loadedReportPath = a.state.HtmlReportPath
	a.loadedReportPackage = a.state.PackagePath
	a.loadedReportDocxPath = a.state.DocxReportPath
	a.loadedReportSummaryPath = a.state.SummaryTextPath
	a.loadedReportName = filepath.Base(a.state.PackagePath)
	a.loadedReportSerial++
	a.mu.Unlock()
}

func (a *application) startAndStream(command *exec.Cmd) error {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	stdout, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := command.StderrPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}

	a.mu.Lock()
	a.cmd = command
	a.mu.Unlock()

	var readers sync.WaitGroup
	scan := func(reader io.Reader) {
		defer readers.Done()
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			a.appendLog(scanner.Text())
		}
		if err := scanner.Err(); err != nil {
			a.logLauncher("Output stream error: %v", err)
		}
	}
	readers.Add(2)
	go scan(stdout)
	go scan(stderr)
	waitErr := command.Wait()
	readers.Wait()

	a.mu.Lock()
	if a.cmd == command {
		a.cmd = nil
	}
	a.mu.Unlock()
	return waitErr
}

func (a *application) runCollection(options collectionOptions, packageName, runID, bundlePassphrase string) {
	a.mu.Lock()
	launcherLogPath := a.state.LauncherLogPath
	packagePath := a.state.PackagePath
	zipPath := a.state.ZipPath
	a.mu.Unlock()

	logFile, err := os.OpenFile(launcherLogPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		a.markFailure("The GUI launcher log could not be created: "+err.Error(), false)
		return
	}
	a.mu.Lock()
	a.launcherLog = logFile
	a.mu.Unlock()

	a.logLauncher("Application version: %s", appVersion)
	a.logLauncher("Collector version: %s", collectorVersion)
	a.logLauncher("Run ID: %s", runID)
	a.logLauncher("Output root: %s", options.OutputRoot)
	a.logLauncher("Expected package: %s", packagePath)
	a.logLauncher("Inventory categories: %s", strings.Join(options.InventoryCategories, ";"))
	a.logLauncher("Backup/export categories: %s", strings.Join(options.ExportCategories, ";"))
	a.logLauncher("Event history days when selected: %d", options.EventLogDays)
	a.logLauncher("Sensitive exports allowed: %t", options.IncludeSensitive)

	_ = os.MkdirAll(filepath.Join(a.update.appDataRoot, "Runtime"), 0700)
	temporaryDirectory, err := os.MkdirTemp(filepath.Join(a.update.appDataRoot, "Runtime"), "Collectors-")
	if err != nil {
		a.logLauncher("Temporary directory creation failed: %v", err)
		a.markFailure("A runtime directory could not be created: "+err.Error(), false)
		return
	}
	a.mu.Lock()
	a.temporaryDirectory = temporaryDirectory
	a.aclControlPath = filepath.Join(temporaryDirectory, "ACL-Control.json")
	a.state.DiagnosticPath = temporaryDirectory
	a.mu.Unlock()
	a.logLauncher("Runtime diagnostics directory: %s", temporaryDirectory)

	collectorPath, wrapperPath, validatorPath, collectorHash, wrapperHash, err := writeRuntimeFiles(temporaryDirectory)
	if err != nil {
		a.logLauncher("Embedded payload preparation failed: %v", err)
		a.markFailure("The embedded collector could not be prepared: "+err.Error(), false)
		return
	}
	a.logLauncher("Collector SHA-256: %s", collectorHash)
	a.logLauncher("Wrapper SHA-256: %s", wrapperHash)

	a.mu.Lock()
	a.state.Phase = "Validating embedded scripts"
	a.state.Message = "The PowerShell parser is checking the collector and execution wrapper."
	a.state.CurrentStep = "PowerShell parser validation"
	a.state.Progress = 4
	a.mu.Unlock()

	validateCommand := exec.Command(
		a.powerShellPath,
		"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-File", validatorPath,
		"-CollectorPath", collectorPath,
		"-WrapperPath", wrapperPath,
	)
	if err := a.startAndStream(validateCommand); err != nil {
		a.mu.Lock()
		canceled := a.state.CancelRequested
		a.mu.Unlock()
		if canceled {
			a.markFailure("", true)
		} else {
			a.logLauncher("PowerShell parser validation failed: %v", err)
			a.markFailure("The embedded PowerShell files failed parser validation. Review the launcher log and runtime diagnostics.", false)
		}
		return
	}
	a.mu.Lock()
	validatorCanceled := a.state.CancelRequested
	a.mu.Unlock()
	if validatorCanceled {
		a.markFailure("", true)
		return
	}
	a.logLauncher("Embedded payload syntax validation passed.")

	resultPath := filepath.Join(temporaryDirectory, "Run-Result.json")
	arguments := []string{
		"-NoLogo", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-File", wrapperPath,
		"-CollectorPath", collectorPath,
		"-OutputRoot", options.OutputRoot,
		"-PackageName", packageName,
		"-RunId", runID,
		"-ResultPath", resultPath,
		"-AclControlPath", filepath.Join(temporaryDirectory, "ACL-Control.json"),
		"-AclExportTimeoutSeconds", strconv.Itoa(options.AclExportTimeoutSeconds),
	}
	arguments = append(arguments,
		"-InventoryCategoryList", strings.Join(options.InventoryCategories, ";"),
		"-ExportCategoryList", strings.Join(options.ExportCategories, ";"),
		"-EventLogDays", strconv.Itoa(options.EventLogDays),
	)
	if options.IncludeSensitive {
		arguments = append(arguments, "-IncludeSensitive")
	}

	a.mu.Lock()
	a.state.Phase = "Starting collection"
	a.state.Message = "The embedded PowerShell collector is starting."
	a.state.CurrentStep = "Collector startup"
	a.state.Progress = 6
	a.mu.Unlock()
	a.logLauncher("Starting PowerShell inventory collection.")

	inventoryCommand := exec.Command(a.powerShellPath, arguments...)
	inventoryCommand.Dir = options.OutputRoot
	if err := a.startAndStream(inventoryCommand); err != nil {
		a.mu.Lock()
		canceled := a.state.CancelRequested
		a.mu.Unlock()
		if canceled {
			a.markFailure("", true)
			return
		}
		resultMessage := ""
		if result, readErr := readRunResult(resultPath); readErr == nil && result.Message != "" {
			resultMessage = result.Message
		}
		a.logLauncher("PowerShell collection failed: %v. %s", err, resultMessage)
		message := "The PowerShell collection process exited with an error."
		if resultMessage != "" {
			message += " " + resultMessage
		}
		a.markFailure(message, false)
		return
	}
	a.mu.Lock()
	inventoryCanceled := a.state.CancelRequested
	a.mu.Unlock()
	if inventoryCanceled {
		a.markFailure("", true)
		return
	}

	result, err := readRunResult(resultPath)
	if err != nil {
		a.logLauncher("The wrapper result file could not be read: %v", err)
		a.markFailure("PowerShell returned without a valid result file. Review the launcher log and runtime diagnostics.", false)
		return
	}
	if result.Status != "Success" || !strings.EqualFold(result.RunID, runID) {
		a.logLauncher("Unexpected wrapper result: status=%q, run ID=%q, message=%q", result.Status, result.RunID, result.Message)
		a.markFailure("The PowerShell wrapper did not report a validated success. "+result.Message, false)
		return
	}

	a.mu.Lock()
	a.state.Phase = "Independent final validation"
	a.state.Message = "The GUI is independently checking the reports, completion marker, archive, and checksum."
	a.state.CurrentStep = "Validating consolidated output"
	a.state.Progress = 98
	a.mu.Unlock()

	if err := validateCompletedOutput(packagePath, zipPath, runID); err != nil {
		a.logLauncher("Independent output validation failed: %v", err)
		a.markFailure("The generated package failed independent validation: "+err.Error(), false)
		return
	}
	a.logLauncher("Consolidated Word report, HTML report, text summary, completion marker, inventory folder, ZIP archive, and checksum were validated.")
	if options.MigrationBundle {
		a.runMigrationBundleStep(packagePath, zipPath, options, bundlePassphrase)
		bundlePassphrase = ""
	}
	a.logLauncher("Collection completed successfully.")
	a.closeLauncherLog()

	finalLogPath := filepath.Join(packagePath, "Logs", "GUI-Launcher.log")
	if err := copyFile(launcherLogPath, finalLogPath); err == nil {
		_ = os.Remove(launcherLogPath)
	} else {
		finalLogPath = launcherLogPath
	}
	_ = copyFile(wrapperPath, filepath.Join(packagePath, "00-Summary", "GUI-Run-Wrapper.ps1"))

	if err := os.RemoveAll(temporaryDirectory); err == nil {
		a.mu.Lock()
		a.temporaryDirectory = ""
		a.state.DiagnosticPath = ""
		a.mu.Unlock()
	}
	a.markSuccess(finalLogPath)
}

func (a *application) stopServer() {
	a.shutdownOnce.Do(func() {
		a.mu.Lock()
		a.closing = true
		a.mu.Unlock()
		// A restore is never cut off part way through an item. If the window
		// closes during one, ask it to stop after the current item and wait.
		a.stopRestoreAndWait()
		a.stopMigrateAndWait()
		a.consoleMgr().closeAll()
		a.handOffVMReceiverToService()
		a.stopVMReceiver("")
		a.stopWindowPersistence()
		// Keep the local backend alive until its owned browser windows are gone.
		// A modal page dialog must not leave an orphaned old app window.
		if err := a.closeApplicationBrowser(); err != nil {
			a.logUpdate("Browser shutdown failed: %v", err)
		}
		if a.server != nil {
			contextWithTimeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = a.server.Shutdown(contextWithTimeout)
			cancel()
		}
		a.mu.Lock()
		a.browserCmd = nil
		a.mu.Unlock()
		close(a.shutdown)
	})
}

func (a *application) idleMonitor() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			a.mu.Lock()
			running := a.state.Running
			idleFor := time.Since(a.lastClientActivity)
			activeCommand := a.cmd
			// The built-in window's close is authoritative; a minimized window's
			// throttled page must not be mistaken for a closed one.
			if a.webView != nil && a.webView.alive() {
				idleFor = 0
			}
			// Never abandon a restore part way through an item: wait for the
			// engine to finish even if the interface has gone away.
			if a.restore.status == "running" || a.migrate.action != "" {
				idleFor = 0
			}
			// Until the interface has painted once, a slow browser or a first
			// WebView2 start (which can take over 30 seconds) is still opening
			// it, so allow longer before treating the interface as closed.
			limit := idleShutdownAfter
			if !a.uiReady {
				limit = idleStartupGrace
			}
			if idleFor > limit && running {
				a.state.CancelRequested = true
			}
			a.mu.Unlock()
			if idleFor > limit {
				if running && activeCommand != nil && activeCommand.Process != nil {
					terminateProcessTree(activeCommand.Process.Pid)
				}
				a.stopServer()
				return
			}
		case <-a.shutdown:
			return
		}
	}
}

func (a *application) handleFavicon(response http.ResponseWriter, request *http.Request) {
	data, err := embeddedPayloads.ReadFile("favicon.ico")
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", "image/x-icon")
	response.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = response.Write(data)
}

func (a *application) handleAppIcon(response http.ResponseWriter, request *http.Request) {
	data, err := embeddedPayloads.ReadFile("app-icon.png")
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", "image/png")
	response.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = response.Write(data)
}

func (a *application) handleAppIconSVG(response http.ResponseWriter, request *http.Request) {
	data, err := embeddedPayloads.ReadFile("assets/icons/server-inventory.svg")
	if err != nil {
		http.NotFound(response, request)
		return
	}
	response.Header().Set("Content-Type", "image/svg+xml")
	response.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = response.Write(data)
}

func (a *application) serve(listener net.Listener) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/favicon.ico", a.handleFavicon)
	mux.HandleFunc("/app-icon.png", a.handleAppIcon)
	mux.HandleFunc("/app-icon.svg", a.handleAppIconSVG)
	mux.HandleFunc("/api/state", a.handleState)
	mux.HandleFunc("/api/browse", a.handleBrowse)
	mux.HandleFunc("/api/browse-report", a.handleBrowseReport)
	mux.HandleFunc("/api/pick", a.handlePick)
	mux.HandleFunc("/report/current", a.handleCurrentReport)
	mux.HandleFunc("/api/start", a.handleStart)
	mux.HandleFunc("/api/preferences", a.handlePreferences)
	mux.HandleFunc("/api/ui-settings", a.handleUISettings)
	mux.HandleFunc("/api/vmware/roles", a.handleRoleDetect)
	mux.HandleFunc("/api/ui-place", a.handleUIPlace)
	mux.HandleFunc("/api/profiles", a.handleMigrationProfiles)
	mux.HandleFunc("/api/vddk", a.handleVDDK)
	mux.HandleFunc("/api/production", a.handleProduction)
	mux.HandleFunc("/api/recovery-points", a.handleRecoveryPoints)
	mux.HandleFunc("/api/target-checkpoints", a.handleTargetCheckpoints)
	mux.HandleFunc("/api/cancel", a.handleCancel)
	mux.HandleFunc("/api/skip-acl-export", a.handleSkipACLExport)
	mux.HandleFunc("/api/open", a.handleOpen)
	mux.HandleFunc("/api/vmlog", a.handleVMLog)
	mux.HandleFunc("/api/report/savecopy", a.handleReportCopy)
	mux.HandleFunc("/api/restore/browse", a.handleRestoreBrowse)
	mux.HandleFunc("/api/restore/scan", a.handleRestoreScan)
	mux.HandleFunc("/api/restore/start", a.handleRestoreStart)
	mux.HandleFunc("/api/servermove/discover", a.handleServerMoveDiscover)
	mux.HandleFunc("/api/servermove/read", a.handleServerMoveRead)
	mux.HandleFunc("/api/servermove/sites", a.handleServerMoveSites)
	mux.HandleFunc("/api/servermove/forget", a.handleServerMoveForget)
	mux.HandleFunc("/api/restore/cancel", a.handleRestoreCancel)
	mux.HandleFunc("/api/migrate/discover", a.handleMigrateDiscover)
	mux.HandleFunc("/api/migrate/browse", a.handleMigrateBrowse)
	mux.HandleFunc("/api/migrate/plan", a.handleMigratePlan)
	mux.HandleFunc("/api/migrate/precheck", a.handleMigratePrecheck)
	mux.HandleFunc("/api/migrate/sync", a.handleMigrateSync)
	mux.HandleFunc("/api/migrate/cutover", a.handleMigrateCutover)
	mux.HandleFunc("/api/migrate/source-readonly", a.handleMigrateSourceReadOnly)
	mux.HandleFunc("/api/migrate/source-restore", a.handleMigrateSourceRestore)
	mux.HandleFunc("/api/migrate/dfs", a.handleMigrateDfs)
	mux.HandleFunc("/api/migrate/alias-check", a.handleMigrateAliasCheck)
	mux.HandleFunc("/api/migrate/alias", a.handleMigrateAlias)
	mux.HandleFunc("/api/migrate/cancel", a.handleMigrateCancel)
	mux.HandleFunc("/api/migrate/reset", a.handleMigrateReset)
	mux.HandleFunc("/api/migrate/throttle", a.handleMigrateThrottle)
	mux.HandleFunc("/api/migrate/autosync", a.handleMigrateAutoSync)
	mux.HandleFunc("/api/vmware/connect", a.handleVMwareConnect)
	mux.HandleFunc("/api/vmware/remember", a.handleVCRemember)
	mux.HandleFunc("/api/output-root", a.handleOutputRoot)
	mux.HandleFunc("/api/output-root/tidy", a.handleOutputTidy)
	mux.HandleFunc("/api/vmware/cancel", a.handleVMwareCancel)
	mux.HandleFunc("/api/vmware/open-inventory", a.handleVMwareOpenInventory)
	mux.HandleFunc("/api/vmware/sources", a.handleVMwareSources)
	mux.HandleFunc("/api/vmware/hyperv", a.handleVMwareHyperV)
	mux.HandleFunc("/api/hvperf", a.handleHVPerf)
	mux.HandleFunc("/api/backups", a.handleBackups)
	mux.HandleFunc("/api/alerts", a.handleAlerts)
	mux.HandleFunc("/api/alerts/", a.handleAlerts)
	mux.HandleFunc("/api/backups/", a.handleBackups)
	mux.HandleFunc("/api/vcperf", a.handleVCPerf)
	mux.HandleFunc("/api/vmware/inventory", a.handleVMwareInventory)
	mux.HandleFunc("/api/vmware/plan", a.handleVMwarePlan)
	mux.HandleFunc("/api/vmware/export-plan", a.handleVMwareExportPlan)
	mux.HandleFunc("/api/vmware/reset", a.handleVMwareReset)
	mux.HandleFunc("/api/vmware/switch", a.handleVMwareSwitch)
	mux.HandleFunc("/api/vmware/prepare", a.handleVMwarePrepare)
	mux.HandleFunc("/api/vmware/move", a.handleVMwareMove)
	mux.HandleFunc("/api/plans", a.handlePlans)
	mux.HandleFunc("/api/rolecheck", a.handleRoleChecks)
	mux.HandleFunc("/api/cutover", a.handleCutoverActions)
	mux.HandleFunc("/api/plans/dryrun", a.handleDryRun)
	mux.HandleFunc("/api/servers", a.handleServers)
	mux.HandleFunc("/api/customers", a.handleCustomers)
	mux.HandleFunc("/api/servers/report", a.handleServersReport)
	mux.HandleFunc("/api/support/bundle", a.handleSupportBundle)
	go a.startPlans()
	go a.startBackups()
	go a.startAlerts()
	go a.remoteDiscoveryRunner()
	go a.startSQL()
	mux.HandleFunc("/api/sql/", a.handleSQL)
	go a.startDCMig()
	mux.HandleFunc("/api/dc/", a.handleDC)
	go a.runMigrateScheduler()
	go a.runHVCheckWatch()
	go a.resumeVMReceiver()
	mux.HandleFunc("/api/hvremote/", a.handleHVRemote)
	mux.HandleFunc("/api/console/", a.handleConsole)
	mux.HandleFunc("/api/hvbuild/", a.handleHVBuild)
	mux.HandleFunc("/api/hostarchive", a.handleHostArchive)
	mux.HandleFunc("/api/remotediscovery", a.handleRemoteDiscovery)
	mux.HandleFunc("/api/directory", a.handleDirectory)
	mux.HandleFunc("/api/netconn/", a.handleNetconn)
	mux.HandleFunc("/api/san/", a.handleNetconn)
	mux.HandleFunc("/api/vmware/target/", a.handleVMwareTarget)
	mux.HandleFunc("/api/vmware/receiver", a.handleVMwareReceiver)
	mux.HandleFunc("/api/vmware/receiver/pair", a.handleVMwareReceiverPair)
	mux.HandleFunc("/api/receivers/find", a.handleReceiversFind)
	mux.HandleFunc("/api/receivers/pair", a.handleReceiversPair)
	mux.HandleFunc("/api/receivers/reach", a.handleReceiversReach)
	mux.HandleFunc("/api/vmware/agent/disks", a.handleVMwareAgentDisks)
	mux.HandleFunc("/api/vmware/agent/send", a.handleVMwareAgentSend)
	mux.HandleFunc("/api/vmware/agent/receiverdisks", a.handleVMwareAgentReceiverDisks)
	mux.HandleFunc("/api/repl/state", a.handleReplState)
	mux.HandleFunc("/api/repl/push", a.handleReplPush)
	mux.HandleFunc("/api/repl/agent", a.handleReplAgent)
	mux.HandleFunc("/api/repl/job", a.handleReplJob)
	mux.HandleFunc("/api/repl/failover", a.handleReplFailover)
	mux.HandleFunc("/api/repl/targettest", a.handleReplTargetTest)
	mux.HandleFunc("/api/repl/runbook", a.handleReplRunbook)
	mux.HandleFunc("/api/repl/local", a.handleReplLocal)
	mux.HandleFunc("/api/vmware/guest", a.handleVMwareGuest)
	mux.HandleFunc("/api/vmware/guest/", a.handleVMwareGuest)
	mux.HandleFunc("/api/vmware/guest-load", a.handleVMwareGuestLoad)
	mux.HandleFunc("/api/vmware/guest-auto", a.handleGuestAuto)
	mux.HandleFunc("/api/linuxfix", a.handleLinuxFix)
	mux.HandleFunc("/api/rollback/", a.handleRollback)
	mux.HandleFunc("/api/vmware/preflight/", a.handlePreflight)
	mux.HandleFunc("/api/vmware/guest-auto/", a.handleGuestAuto)
	mux.HandleFunc("/api/checknow", a.handleCheckNow)
	mux.HandleFunc("/api/vmware/guest-target", a.handleGuestTarget)
	mux.HandleFunc("/api/vmware/guest-target/", a.handleGuestTarget)
	mux.HandleFunc("/api/vmware/compare/browse", a.handleVMwareCompareBrowse)
	mux.HandleFunc("/api/vmware/compare", a.handleVMwareCompare)
	mux.HandleFunc("/api/convert/browse", a.handleConvertBrowse)
	mux.HandleFunc("/api/convert/inspect", a.handleConvertInspect)
	mux.HandleFunc("/api/convert/start", a.handleConvertStart)
	mux.HandleFunc("/api/convert/cancel", a.handleConvertCancel)
	mux.HandleFunc("/api/convert/repair", a.handleConvertRepair)
	mux.HandleFunc("/api/convert/connect", a.handleConvertConnect)
	mux.HandleFunc("/api/convert/forget", a.handleConvertForget)
	mux.HandleFunc("/api/convert/send", a.handleConvertSend)
	mux.HandleFunc("/api/convert/localdisks", a.handleConvertLocalDisks)
	mux.HandleFunc("/api/ui/ready", a.handleUIReady)
	mux.HandleFunc("/api/update/check", a.handleUpdateCheck)
	mux.HandleFunc("/api/update/download", a.handleUpdateDownload)
	mux.HandleFunc("/api/update/install", a.handleUpdateInstall)
	mux.HandleFunc("/api/update/channel", a.handleUpdateChannel)
	mux.HandleFunc("/api/reset", a.handleReset)
	mux.HandleFunc("/api/shutdown", a.handleShutdown)

	a.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      0,
		IdleTimeout:       60 * time.Second,
	}
	go a.idleMonitor()
	go func() {
		err := a.server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			messageBox("The local web interface stopped unexpectedly.\r\n\r\n"+err.Error(), displayName, mbOK|mbIconError)
			a.stopServer()
		}
	}()
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--update-helper" {
		os.Exit(runUpdateHelper(os.Args[2:]))
	}
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--agent") {
		os.Exit(runReplAgentCommand(os.Args[1:]))
	}
	if len(os.Args) > 1 && strings.HasPrefix(os.Args[1], "--receiver-service") {
		os.Exit(runVMReceiverServiceCommand(os.Args[1:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "--cli" {
		os.Exit(runCLICommand(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "--receiver" {
		os.Exit(runVMReceiverCommand(os.Args[2:]))
	}
	healthToken := extractHealthToken(os.Args[1:])
	_ = binaryIdentityMarker

	if !isAdministrator() {
		if err := relaunchElevated(); err != nil {
			messageBox("Administrator rights are required.\r\n\r\n"+err.Error(), displayName, mbOK|mbIconError)
		}
		return
	}

	app, err := newApplication()
	if err != nil {
		messageBox("The application could not initialize.\r\n\r\n"+err.Error(), displayName, mbOK|mbIconError)
		return
	}

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		messageBox("The local web interface could not start.\r\n\r\n"+err.Error(), displayName, mbOK|mbIconError)
		return
	}
	if err := app.serve(listener); err != nil {
		_ = listener.Close()
		messageBox("The local web interface could not start.\r\n\r\n"+err.Error(), displayName, mbOK|mbIconError)
		return
	}

	address := listener.Addr().(*net.TCPAddr)
	url := fmt.Sprintf("http://127.0.0.1:%d/?token=%s", address.Port, app.token)
	runtimeDir := filepath.Join(app.update.appDataRoot, "Runtime")
	_ = os.MkdirAll(runtimeDir, 0o700)
	urlFile := filepath.Join(runtimeDir, "application-url.txt")
	_ = os.WriteFile(urlFile, []byte(url), 0600)
	cliFile := writeCLIEndpoint(runtimeDir, address.Port, app.cliToken)
	windowIconPath := filepath.Join(runtimeDir, "application.ico")
	if iconData, iconErr := embeddedPayloads.ReadFile("favicon.ico"); iconErr == nil {
		_ = os.WriteFile(windowIconPath, iconData, 0600)
	}
	browserCmd, browserProfileDirectory, openErr := openInterfaceURL(url, filepath.Join(runtimeDir, "Browser-"+app.token))
	if openErr != nil {
		// Managed PCs often turn off guest browsing. Show the same interface in
		// the built-in WebView2 window instead of any personal browser profile.
		host, hostErr := startWebViewHost(app, url, filepath.Join(runtimeDir, "WebView2"), windowIconPath)
		if hostErr != nil {
			messageBox("The application interface could not open.\r\n\r\nA private Edge or Chrome guest window was not available:\r\n"+openErr.Error()+"\r\n\r\nThe built-in window is also unavailable: "+hostErr.Error()+". Installing the Microsoft Edge WebView2 Runtime, or allowing guest browsing, lets the application open.", displayName, mbOK|mbIconError)
			app.stopServer()
			_ = os.Remove(urlFile)
			return
		}
		app.mu.Lock()
		app.webView = host
		app.mu.Unlock()
		app.logUpdate("Opened the interface in the built-in window because no guest browser window was available: %v", strings.ReplaceAll(openErr.Error(), "\r\n", " "))
	} else if browserCmd != nil {
		app.mu.Lock()
		app.browserCmd = browserCmd
		app.browserProfileDirectory = browserProfileDirectory
		app.mu.Unlock()
	}

	if app.builtInWindow() == nil {
		go applyBrowserWindowIcon(windowIconPath)
	}
	go app.confirmHealthyWindowAndMark(healthToken)
	// The authenticated UI-ready event starts the scheduler after the first paint.

	<-app.shutdown
	removeCLIEndpoint(cliFile, app.cliToken)
	_ = os.Remove(urlFile)
	_ = os.Remove(windowIconPath)
}
