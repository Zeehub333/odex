package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func projectRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	base := filepath.Dir(exe)
	for {
		if _, err := os.Stat(filepath.Join(base, "core", "go.mod")); err == nil {
			return base, nil
		}
		if _, err := os.Stat(filepath.Join(base, "_scripts", "setup.ps1")); err == nil {
			return base, nil
		}
		parent := filepath.Dir(base)
		if parent == base {
			break
		}
		base = parent
	}
	return "", fmt.Errorf("project root not found")
}

func ensureWindowsPrerequisites() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	if !commandExists("winget") {
		return fmt.Errorf("winget was not found")
	}
	if !commandExists("go") {
		fmt.Println("Installing Go...")
		if err := run("winget", "install", "--exact", "--id", "GoLang.Go",
			"--accept-package-agreements", "--accept-source-agreements"); err != nil {
			return err
		}
	}
	if !commandExists("node") || !commandExists("npm") {
		fmt.Println("Installing Node.js...")
		if err := run("winget", "install", "--exact", "--id", "OpenJS.NodeJS.LTS",
			"--accept-package-agreements", "--accept-source-agreements"); err != nil {
			return err
		}
	}
	return nil
}

func addUserPath(binDir string) error {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass",
		"-Command",
		`param([string]$BinDir)
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$entries = @()
if ($userPath) { $entries = $userPath.Split(";") | Where-Object { $_ } }
$hasBin = $entries | Where-Object { $_.TrimEnd("\") -ieq $BinDir.TrimEnd("\") }
if (-not $hasBin) {
  [Environment]::SetEnvironmentVariable("Path", ((@($entries) + $BinDir) -join ";"), "User")
}`,
		"-BinDir", binDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func main() {
	if runtime.GOOS != "windows" {
		fmt.Fprintln(os.Stderr, "osm-setup.exe requires Windows")
		os.Exit(1)
	}

	root, err := projectRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E001: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("OSM setup")
	if err := ensureWindowsPrerequisites(); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E002: %v\n", err)
		os.Exit(1)
	}

	if !commandExists("go") {
		fmt.Fprintln(os.Stderr, "OSM-E003: Go was installed but requires a new terminal")
		os.Exit(2)
	}
	if !commandExists("node") || !commandExists("npm") {
		fmt.Fprintln(os.Stderr, "OSM-E004: Node.js/npm were installed but require a new terminal")
		os.Exit(2)
	}

	binDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "odex", "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E005: %v\n", err)
		os.Exit(1)
	}
	osmPath := filepath.Join(binDir, "osm.exe")

	if err := os.Chdir(filepath.Join(root, "core")); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E006: %v\n", err)
		os.Exit(1)
	}
	if err := run("go", "mod", "tidy"); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E007: %v\n", err)
		os.Exit(1)
	}
	if err := run("go", "build", "-o", osmPath, "./osm"); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E008: %v\n", err)
		os.Exit(1)
	}

	if err := os.Chdir(root); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E009: %v\n", err)
		os.Exit(1)
	}
	if err := run("npm", "install", "--prefix", filepath.Join(root, "shell")); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E010: %v\n", err)
		os.Exit(1)
	}
	if err := run("npm", "install", "--prefix", filepath.Join(root, "packages", "uisdk")); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E011: %v\n", err)
		os.Exit(1)
	}
	if err := os.Chdir(filepath.Join(root, "packages", "uisdk")); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E012: %v\n", err)
		os.Exit(1)
	}
	if err := run("npm", "run", "build"); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E013: %v\n", err)
		os.Exit(1)
	}
	if err := addUserPath(binDir); err != nil {
		fmt.Fprintf(os.Stderr, "OSM-E014: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("OSM setup completed: %s\n", osmPath)
	fmt.Println(strings.TrimSpace(osmPath))
}
