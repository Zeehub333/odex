//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lxn/walk"
)

var osmProcess *os.Process

type remoteHost struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Enabled bool   `json:"enabled"`
}

type windowConfig struct {
	Port        int          `json:"port"`
	RemoteHosts []remoteHost `json:"remoteHosts"`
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

func loadWindowConfig() windowConfig {
	config := windowConfig{Port: 10000, RemoteHosts: []remoteHost{}}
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
	return config
}

func saveWindowConfig(config windowConfig) error {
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

func findOSMExe() (string, error) {
	if exe, err := exec.LookPath("osm.exe"); err == nil {
		return exe, nil
	}
	if base, err := os.UserHomeDir(); err == nil {
		candidate := filepath.Join(base, "AppData", "Local", "odex", "bin", "osm.exe")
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

func startService(port int) error {
	osmExe, err := findOSMExe()
	if err != nil {
		return err
	}
	cmd := exec.Command(osmExe, "run", "--port", strconv.Itoa(port))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	osmProcess = cmd.Process
	go func() { _ = cmd.Wait() }()
	return nil
}

func stopService() error {
	if osmProcess != nil {
		err := osmProcess.Kill()
		osmProcess = nil
		return err
	}
	cmd := exec.Command("taskkill", "/PID")
	_ = cmd
	entries, err := os.ReadDir(filepath.Join(os.TempDir(), "odex"))
	_ = entries
	return err
}

func openBrowser(port int) error {
	url := fmt.Sprintf("http://127.0.0.1:%d/core", port)
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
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

func health(port int) (string, time.Duration) {
	start := time.Now()
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health", port))
	if err != nil {
		return "down", time.Since(start)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "down", time.Since(start)
	}
	return "up", time.Since(start)
}

func main() {
	if runtime.GOOS != "windows" {
		fmt.Fprintln(os.Stderr, "OSM window requires Windows")
		os.Exit(1)
	}
	config := loadWindowConfig()

	var portEdit *walk.LineEdit
	var statusLabel *walk.Label
	var remoteEdit *walk.LineEdit
	var remoteNameEdit *walk.LineEdit

	mainWindow, err := walk.NewMainWindow()
	if err != nil {
		panic(err)
	}
	defer mainWindow.Dispose()

	mainWindow.SetTitle("OSM")
	mainWindow.SetSize(walk.Size{Width: 620, Height: 480})

	statusLabel, _ = walk.NewLabel(mainWindow)
	statusLabel.SetText("down")

	portEdit, _ = walk.NewLineEdit(mainWindow)
	portEdit.SetText(strconv.Itoa(config.Port))

	startButton, _ := walk.NewPushButton(mainWindow)
	startButton.SetText("تشغيل الخدمة")
	startButton.Clicked().Attach(func() {
		port, err := strconv.Atoi(strings.TrimSpace(portEdit.Text()))
		if err != nil {
			statusLabel.SetText("invalid port")
			return
		}
		if err := startService(port); err != nil {
			statusLabel.SetText("error")
			return
		}
		config.Port = port
		_ = saveWindowConfig(config)
		status, latency := health(port)
		statusLabel.SetText(fmt.Sprintf("%s • %dms", status, latency.Milliseconds()))
	})

	stopButton, _ := walk.NewPushButton(mainWindow)
	stopButton.SetText("ايقاف الخدمة")
	stopButton.Clicked().Attach(func() {
		if err := stopService(); err != nil {
			statusLabel.SetText("error")
		} else {
			statusLabel.SetText("down")
		}
	})

	browserButton, _ := walk.NewPushButton(mainWindow)
	browserButton.SetText("تشغيل المتصفح")
	browserButton.Clicked().Attach(func() {
		port, _ := strconv.Atoi(strings.TrimSpace(portEdit.Text()))
		if port < 1 {
			port = config.Port
		}
		_ = openBrowser(port)
	})

	updateButton, _ := walk.NewPushButton(mainWindow)
	updateButton.SetText("تحديث التطبيق")
	updateButton.Clicked().Attach(func() {
		_ = updateApp()
		statusLabel.SetText("updating")
	})

	remoteNameEdit, _ = walk.NewLineEdit(mainWindow)
	remoteNameEdit.SetText("")
	remoteEdit, _ = walk.NewLineEdit(mainWindow)
	remoteEdit.SetText("")

	addRemote, _ := walk.NewPushButton(mainWindow)
	addRemote.SetText("اضافة هوست بعيد")
	addRemote.Clicked().Attach(func() {
		name := strings.TrimSpace(remoteNameEdit.Text())
		url := strings.TrimSpace(remoteEdit.Text())
		if name == "" || url == "" {
			statusLabel.SetText("host required")
			return
		}
		config.RemoteHosts = append(config.RemoteHosts, remoteHost{Name: name, URL: url, Enabled: true})
		_ = saveWindowConfig(config)
		statusLabel.SetText("host added")
	})

	removeRemote, _ := walk.NewPushButton(mainWindow)
	removeRemote.SetText("حذف هوست بعيد")
	removeRemote.Clicked().Attach(func() {
		name := strings.TrimSpace(remoteNameEdit.Text())
		filtered := config.RemoteHosts[:0]
		for _, host := range config.RemoteHosts {
			if host.Name != name {
				filtered = append(filtered, host)
			}
		}
		config.RemoteHosts = filtered
		_ = saveWindowConfig(config)
		statusLabel.SetText("host removed")
	})

	mainWindow.Show()
	mainWindow.Run()
}
