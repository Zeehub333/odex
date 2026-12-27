//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	shell32          = syscall.NewLazyDLL("shell32.dll")
	createWindowEx   = user32.NewProc("CreateWindowExW")
	registerClass    = user32.NewProc("RegisterClassExW")
	defWindowProc    = user32.NewProc("DefWindowProcW")
	postQuitMessage  = user32.NewProc("PostQuitMessage")
	getMessage       = user32.NewProc("GetMessageW")
	translateMessage = user32.NewProc("TranslateMessage")
	dispatchMessage  = user32.NewProc("DispatchMessageW")
	showWindow       = user32.NewProc("ShowWindow")
	updateWindow     = user32.NewProc("UpdateWindow")
	loadCursor       = user32.NewProc("LoadCursorW")
	sendMessage      = user32.NewProc("SendMessageW")
	setWindowText    = user32.NewProc("SetWindowTextW")
	getWindowText    = user32.NewProc("GetWindowTextW")
	getModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	setTimer         = user32.NewProc("SetTimer")
	killTimer        = user32.NewProc("KillTimer")
	shellExecute     = shell32.NewProc("ShellExecuteW")
)

const (
	wcMain         = "OSM_WINDOW"
	idStatus       = 1002
	idStart        = 1003
	idStop         = 1004
	idUpdate       = 1005
	idBrowser      = 1006
	idRemoteName   = 1007
	idRemoteURL    = 1008
	idAddRemote    = 1009
	idRemoveRemote = 1010
	idRemoteList   = 1011
	idBackendPort  = 1012
	idFrontendPort = 1013
)

type remoteHost struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

type windowConfig struct {
	Port         int          `json:"port"`
	BackendPort  int          `json:"backendPort"`
	FrontendPort int          `json:"frontendPort"`
	RemoteHosts  []remoteHost `json:"remoteHosts"`
}

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   uintptr
	ClassName  uintptr
	IconSm     uintptr
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct {
		X int32
		Y int32
	}
}

var (
	activeWindow     uintptr
	backendPortEdit  uintptr
	frontendPortEdit uintptr
	statusLabel      uintptr
	remoteNameEdit   uintptr
	remoteURLEdit    uintptr
	remoteList       uintptr
	activeProcess    *os.Process
	currentConfig    = windowConfig{Port: 10000, RemoteHosts: []remoteHost{}}
	wndProcCallback  uintptr
)

func utf16Ptr(value string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(value)
	return p
}

func callCreateWindow(parent uintptr, className, title string, style, exStyle uint32, x, y, width, height int, id uintptr) uintptr {
	instance, _, _ := getModuleHandle.Call(0)
	h, _, _ := createWindowEx.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(utf16Ptr(className))),
		uintptr(unsafe.Pointer(utf16Ptr(title))),
		uintptr(style),
		uintptr(x),
		uintptr(y),
		uintptr(width),
		uintptr(height),
		parent,
		id,
		instance,
		0,
	)
	return h
}

func setText(hwnd uintptr, text string) {
	setWindowText.Call(hwnd, uintptr(unsafe.Pointer(utf16Ptr(text))))
}

func getText(hwnd uintptr) string {
	buf := make([]uint16, 2048)
	n, _, _ := getWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func sendText(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	r, _, _ := sendMessage.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func configPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "odex")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "osm-window.json"), nil
}

func loadConfig() windowConfig {
	config := windowConfig{Port: 10000, BackendPort: 10000, FrontendPort: 10000, RemoteHosts: []remoteHost{}}
	root, rootErr := findProjectRoot()
	if rootErr == nil {
		storePath := filepath.Join(root, ".rex", "osm.json")
		if data, err := os.ReadFile(storePath); err == nil {
			var store struct {
				Config struct {
					UIPort   int `json:"uiPort"`
					CorePort int `json:"corePort"`
				} `json:"config"`
			}
			if json.Unmarshal(data, &store) == nil {
				if store.Config.CorePort > 0 {
					config.BackendPort = store.Config.CorePort
					config.Port = store.Config.CorePort
				}
				if store.Config.UIPort > 0 {
					config.FrontendPort = store.Config.UIPort
				}
			}
		}
	}
	path, err := configPath()
	if err == nil {
		data, err := os.ReadFile(path)
		if err == nil {
			_ = json.Unmarshal(data, &config)
		}
	}
	if config.Port < 1 || config.Port > 65535 {
		config.Port = 10000
	}
	if config.BackendPort < 1 || config.BackendPort > 65535 {
		config.BackendPort = config.Port
	}
	if config.FrontendPort < 1 || config.FrontendPort > 65535 {
		config.FrontendPort = config.Port
	}
	return config
}

func saveConfig(config windowConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

func findOSM() (string, error) {
	if exe, err := exec.LookPath("osm.exe"); err == nil {
		return exe, nil
	}
	home, err := os.UserHomeDir()
	if err == nil {
		candidate := filepath.Join(home, "AppData", "Local", "odex", "bin", "osm.exe")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	exe, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "osm.exe")
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("osm.exe not found")
}

func findProjectRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	for {
		if _, err := os.Stat(filepath.Join(dir, "core", "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("project root not found")
}

func startService(port int) error {
	exe, err := findOSM()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "run", "--port", strconv.Itoa(port))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	activeProcess = cmd.Process
	go func() { _ = cmd.Wait() }()
	return nil
}

func stopService() error {
	if activeProcess == nil {
		return fmt.Errorf("service is not running")
	}
	err := activeProcess.Kill()
	activeProcess = nil
	return err
}

func updateApp() error {
	root, err := findProjectRoot()
	if err != nil {
		return err
	}
	setup := filepath.Join(root, "_scripts", "setup.ps1")
	if _, err := os.Stat(setup); err != nil {
		return fmt.Errorf("setup.ps1 not found")
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", setup)
	cmd.Dir = root
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: false}
	return cmd.Start()
}

func openBrowser(port int) error {
	target := fmt.Sprintf("http://127.0.0.1:%d/core", port)
	r1, _, err := shellExecute.Call(
		0,
		uintptr(unsafe.Pointer(utf16Ptr("open"))),
		uintptr(unsafe.Pointer(utf16Ptr(target))),
		0,
		0,
		uintptr(1),
	)
	if r1 <= 32 {
		return err
	}
	return nil
}

func probe(port int) (string, int64) {
	start := time.Now()
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health", port))
	if err != nil {
		return "down", time.Since(start).Milliseconds()
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "down", time.Since(start).Milliseconds()
	}
	return "up", time.Since(start).Milliseconds()
}

func refreshRemoteList() {
	sendText(remoteList, 0x0184, 0, 0)
	for _, host := range currentConfig.RemoteHosts {
		text := host.Name + " - " + host.URL
		sendText(remoteList, 0x0180, 0, uintptr(unsafe.Pointer(utf16Ptr(text))))
	}
}

func truncateStatus(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 80 {
		return value[:80]
	}
	return value
}

func validRemote(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func configurePorts(backendPort, frontendPort int) error {
	exe, err := findOSM()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "config",
		"--corePort", strconv.Itoa(backendPort),
		"--uiPort", strconv.Itoa(frontendPort))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("config failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func onCommand(wParam uintptr) {
	switch wParam & 0xffff {
	case idStart:
		backendPort, backendErr := strconv.Atoi(strings.TrimSpace(getText(backendPortEdit)))
		frontendPort, frontendErr := strconv.Atoi(strings.TrimSpace(getText(frontendPortEdit)))
		if backendErr != nil || frontendErr != nil || backendPort < 1 || frontendPort < 1 ||
			backendPort > 65535 || frontendPort > 65535 {
			setText(statusLabel, "invalid ports")
			return
		}
		if err := configurePorts(backendPort, frontendPort); err != nil {
			setText(statusLabel, truncateStatus(err.Error()))
			return
		}
		if err := startService(backendPort); err != nil {
			setText(statusLabel, "error")
			return
		}
		currentConfig.BackendPort = backendPort
		currentConfig.FrontendPort = frontendPort
		currentConfig.Port = backendPort
		_ = saveConfig(currentConfig)
		status, latency := probe(backendPort)
		setText(statusLabel, fmt.Sprintf("%s • %dms", status, latency))
	case idStop:
		if err := stopService(); err != nil {
			setText(statusLabel, "error")
		} else {
			setText(statusLabel, "down")
		}
	case idUpdate:
		if err := updateApp(); err != nil {
			setText(statusLabel, "error")
		} else {
			setText(statusLabel, "updating")
		}
	case idBrowser:
		port, err := strconv.Atoi(strings.TrimSpace(getText(frontendPortEdit)))
		if err != nil {
			port = currentConfig.FrontendPort
		}
		if err := openBrowser(port); err != nil {
			setText(statusLabel, "browser error")
		}
	case idAddRemote:
		name := strings.TrimSpace(getText(remoteNameEdit))
		remoteURL := strings.TrimSpace(getText(remoteURLEdit))
		if name == "" || !validRemote(remoteURL) {
			setText(statusLabel, "invalid remote")
			return
		}
		for _, host := range currentConfig.RemoteHosts {
			if host.Name == name || host.URL == remoteURL {
				setText(statusLabel, "remote already exists")
				return
			}
		}
		currentConfig.RemoteHosts = append(currentConfig.RemoteHosts, remoteHost{Name: name, URL: remoteURL, Enabled: true})
		_ = saveConfig(currentConfig)
		refreshRemoteList()
		setText(statusLabel, "remote added")
	case idRemoveRemote:
		index, _, _ := sendMessage.Call(remoteList, 0x0188, 0, 0)
		if index == ^uintptr(0) {
			setText(statusLabel, "select remote")
			return
		}
		if int(index) >= len(currentConfig.RemoteHosts) {
			setText(statusLabel, "select remote")
			return
		}
		currentConfig.RemoteHosts = append(currentConfig.RemoteHosts[:int(index)], currentConfig.RemoteHosts[int(index)+1:]...)
		_ = saveConfig(currentConfig)
		refreshRemoteList()
		setText(statusLabel, "remote removed")
	}
}

func wndProc(hwnd uintptr, msgNum uint32, wParam, lParam uintptr) uintptr {
	switch msgNum {
	case 0x0002:
		killTimer.Call(hwnd, 1)
		postQuitMessage.Call(0)
	case 0x0111:
		onCommand(wParam)
	case 0x0113:
		port, err := strconv.Atoi(strings.TrimSpace(getText(backendPortEdit)))
		if err != nil {
			port = currentConfig.BackendPort
		}
		status, latency := probe(port)
		setText(statusLabel, fmt.Sprintf("%s • %dms", status, latency))
	}
	r, _, _ := defWindowProc.Call(hwnd, uintptr(msgNum), wParam, lParam)
	return r
}

func main() {
	currentConfig = loadConfig()

	instance, _, _ := getModuleHandle.Call(0)
	cursor, _, _ := loadCursor.Call(0, 32512)
	className := utf16Ptr(wcMain)
	wndProcCallback = syscall.NewCallback(wndProc)

	class := wndClassEx{
		Size:       uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      0,
		WndProc:    wndProcCallback,
		Instance:   instance,
		Cursor:     cursor,
		Background: 5,
		ClassName:  uintptr(unsafe.Pointer(className)),
	}
	registerClass.Call(uintptr(unsafe.Pointer(&class)))

	hwnd, _, _ := createWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16Ptr("OSM"))),
		0x10CF0000,
		uintptr(100),
		uintptr(100),
		uintptr(620),
		uintptr(480),
		0,
		0,
		instance,
		0,
	)
	activeWindow = hwnd

	callCreateWindow(hwnd, "STATIC", "بورت الباكند", 0x50000000, 0, 20, 18, 100, 20, 0)
	callCreateWindow(hwnd, "STATIC", "بورت الواجهة", 0x50000000, 0, 210, 18, 100, 20, 0)
	backendPortEdit = callCreateWindow(hwnd, "EDIT", strconv.Itoa(currentConfig.BackendPort), 0x50010080, 0, 20, 42, 180, 24, idBackendPort)
	frontendPortEdit = callCreateWindow(hwnd, "EDIT", strconv.Itoa(currentConfig.FrontendPort), 0x50010080, 0, 210, 42, 180, 24, idFrontendPort)
	statusLabel = callCreateWindow(hwnd, "STATIC", "down", 0x50000000, 0, 410, 42, 180, 24, idStatus)

	callCreateWindow(hwnd, "BUTTON", "تشغيل الخدمة", 0x50010000, 0, 20, 82, 130, 32, idStart)
	callCreateWindow(hwnd, "BUTTON", "ايقاف الخدمة", 0x50010000, 0, 160, 82, 130, 32, idStop)
	callCreateWindow(hwnd, "BUTTON", "تحديث التطبيق", 0x50010000, 0, 300, 82, 130, 32, idUpdate)
	callCreateWindow(hwnd, "BUTTON", "تشغيل المتصفح", 0x50010000, 0, 440, 82, 130, 32, idBrowser)

	callCreateWindow(hwnd, "STATIC", "هوست بعيد", 0x50000000, 0, 20, 132, 180, 20, 0)
	remoteNameEdit = callCreateWindow(hwnd, "EDIT", "", 0x50010080, 0, 20, 156, 180, 24, idRemoteName)
	remoteURLEdit = callCreateWindow(hwnd, "EDIT", "", 0x50010080, 0, 210, 156, 360, 24, idRemoteURL)
	callCreateWindow(hwnd, "BUTTON", "اضافة", 0x50010000, 0, 20, 194, 100, 32, idAddRemote)
	callCreateWindow(hwnd, "BUTTON", "حذف", 0x50010000, 0, 130, 194, 100, 32, idRemoveRemote)

	remoteList = callCreateWindow(hwnd, "LISTBOX", "", 0x50010041, 0, 20, 238, 550, 160, idRemoteList)
	refreshRemoteList()

	showWindow.Call(hwnd, 5)
	updateWindow.Call(hwnd)
	setTimer.Call(hwnd, 1, 5000, 0)

	var message msg
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if r == 0 {
			break
		}
		translateMessage.Call(uintptr(unsafe.Pointer(&message)))
		dispatchMessage.Call(uintptr(unsafe.Pointer(&message)))
	}
}
