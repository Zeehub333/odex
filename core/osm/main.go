package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"rex/core/compilers"
	"rex/core/engines"
	"rex/core/osm/storage"
)

type Package struct {
	Name        string            `json:"name"`
	Code        string            `json:"code,omitempty"`
	URL         string            `json:"url,omitempty"`
	Description string            `json:"description,omitempty"`
	Version     string            `json:"version,omitempty"`
	Status      string            `json:"status,omitempty"`
	Entities    int               `json:"entities,omitempty"`
	Apps        int               `json:"apps,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type Header struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type Database struct {
	Name     string            `json:"name"`
	Engine   string            `json:"engine"`
	Host     string            `json:"host"`
	Port     string            `json:"port,omitempty"`
	Username string            `json:"username,omitempty"`
	Password string            `json:"password,omitempty"`
	Instant  string            `json:"instant,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type Application struct {
	Name        string            `json:"name"`
	PackageID   string            `json:"packageId"`
	IconSrc     string            `json:"iconSrc,omitempty"`
	Version     string            `json:"version"`
	Description string            `json:"description,omitempty"`
	Author      string            `json:"author,omitempty"`
	Entry       string            `json:"entry"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type Store struct {
	Packages     []Package     `json:"packages"`
	Headers      []Header      `json:"headers"`
	Databases    []Database    `json:"databases"`
	Applications []Application `json:"applications"`
	Config       Config        `json:"config"`
}

type Config struct {
	UIPort   int `json:"uiPort"`
	CorePort int `json:"corePort"`
}

type CoreSettings struct {
	Network    CoreNetworkSettings    `json:"network"`
	Package    CorePackageSettings    `json:"package"`
	Identity   CoreIdentitySettings   `json:"identity"`
	FiscalYear CoreFiscalYearSettings `json:"fiscalYear"`
	Users      []CoreUserSettings     `json:"users"`
	Roles      []CoreRoleSettings     `json:"roles"`
	UpdatedAt  string                 `json:"updatedAt"`
}

type CoreUserSettings struct {
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	Roles       []string `json:"roles"`
	Status      string   `json:"status"`
}

type CoreRoleSettings struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type CoreNetworkSettings struct {
	Hosts          []string       `json:"hosts"`
	Ports          []int          `json:"ports"`
	BackendPort    int            `json:"backendPort"`
	FrontendPort   int            `json:"frontendPort"`
	MonitorEnabled bool           `json:"monitorEnabled"`
	Allowlist      []CoreHostRule `json:"allowlist"`
	Denylist       []CoreHostRule `json:"denylist"`
	Priority       string         `json:"priority"`
}

type CoreHostRule struct {
	Host    string `json:"host"`
	Enabled bool   `json:"enabled"`
}

type CorePackageSettings struct {
	MaxPackages     int    `json:"maxPackages"`
	AllowActivation bool   `json:"allowActivation"`
	AllowLock       bool   `json:"allowLock"`
	LoadPriority    string `json:"loadPriority"`
}

type CoreIdentitySettings struct {
	LegalName      string `json:"legalName"`
	CommercialName string `json:"commercialName"`
	TaxID          string `json:"taxId"`
	CountryCode    string `json:"countryCode"`
	CurrencyCode   string `json:"currencyCode"`
	FiscalYearKey  string `json:"fiscalYearKey"`
}

type CoreFiscalYearSettings struct {
	StartMonth int  `json:"startMonth"`
	StartDay   int  `json:"startDay"`
	Locked     bool `json:"locked"`
}

func baseDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidate := filepath.Join(dir, ".rex")
		if stat, err := os.Stat(candidate); err == nil && stat.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return filepath.Join(os.Getenv("REX_HOME"), "state"), nil
}

func storePath() (string, error) {
	dir, err := baseDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "osm.json"), nil
}

func loadStore() (Store, error) {
	path, err := storePath()
	if err != nil {
		return Store{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Store{
			Packages:     []Package{},
			Headers:      []Header{},
			Databases:    []Database{},
			Applications: []Application{},
			Config:       Config{UIPort: 10000, CorePort: 10000},
		}, nil
	}
	if err != nil {
		return Store{}, err
	}
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return Store{}, err
	}
	return store, nil
}

func saveStore(store Store) error {
	path, err := storePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}

func flagValue(args []string, name string) (string, bool) {
	for i, arg := range args {
		if arg == "--"+name {
			if i+1 < len(args) {
				return args[i+1], true
			}
			return "", true
		}
		if strings.HasPrefix(arg, "--"+name+"=") {
			return strings.TrimPrefix(arg, "--"+name+"="), true
		}
	}
	return "", false
}

func positional(args []string) []string {
	var result []string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--") {
			if !strings.Contains(args[i], "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				i++
			}
			continue
		}
		result = append(result, args[i])
	}
	return result
}

func metadataValues(args []string) map[string]string {
	metadata := map[string]string{}
	for i := 0; i < len(args); i++ {
		value := ""
		if args[i] == "--metadata" {
			if i+1 < len(args) {
				i++
				value = args[i]
			}
		} else if strings.HasPrefix(args[i], "--metadata=") {
			value = strings.TrimPrefix(args[i], "--metadata=")
		}
		if key, val, ok := strings.Cut(value, "="); ok && key != "" {
			metadata[key] = val
		}
	}
	return metadata
}

func printJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func crudPackage(args []string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	action := args[0]
	items := positional(args[1:])
	name := ""
	if len(items) > 0 {
		name = items[0]
	}
	url, _ := flagValue(args, "url")

	switch action {
	case "create-package":
		if name == "" {
			return errors.New("package name is required")
		}
		for _, item := range store.Packages {
			if item.Name == name {
				return fmt.Errorf("package %q already exists", name)
			}
		}
		store.Packages = append(store.Packages, Package{Name: name, URL: url})
	case "read-package":
		if name == "" {
			return printJSON(store.Packages)
		}
		for _, item := range store.Packages {
			if item.Name == name {
				return printJSON(item)
			}
		}
		return fmt.Errorf("package %q not found", name)
	case "update-package":
		if name == "" {
			return errors.New("package name is required")
		}
		found := false
		for i := range store.Packages {
			if store.Packages[i].Name == name {
				store.Packages[i].URL = url
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("package %q not found", name)
		}
	case "delete-package":
		if name == "" {
			return errors.New("package name is required")
		}
		for _, app := range store.Applications {
			if app.PackageID == name {
				return fmt.Errorf("package %q is used by application %q", name, app.Name)
			}
		}
		filtered := store.Packages[:0]
		found := false
		for _, item := range store.Packages {
			if item.Name == name {
				found = true
				continue
			}
			filtered = append(filtered, item)
		}
		if !found {
			return fmt.Errorf("package %q not found", name)
		}
		store.Packages = filtered
	default:
		return fmt.Errorf("unknown package command: %s", action)
	}
	if err := saveStore(store); err != nil {
		return err
	}
	syncCoreNetworkPorts(store.Config.CorePort, store.Config.UIPort)
	fmt.Printf("%s completed\n", action)
	return nil
}

func crudHeader(args []string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	action := args[0]
	items := positional(args[1:])
	name := ""
	if len(items) > 0 {
		name = items[0]
	}
	url, _ := flagValue(args, "url")

	switch action {
	case "create-header":
		if name == "" {
			return errors.New("header name is required")
		}
		for _, item := range store.Headers {
			if item.Name == name {
				return fmt.Errorf("header %q already exists", name)
			}
		}
		store.Headers = append(store.Headers, Header{Name: name, URL: url})
	case "read-header":
		if name == "" {
			return printJSON(store.Headers)
		}
		for _, item := range store.Headers {
			if item.Name == name {
				return printJSON(item)
			}
		}
		return fmt.Errorf("header %q not found", name)
	case "update-header":
		if name == "" {
			return errors.New("header name is required")
		}
		found := false
		for i := range store.Headers {
			if store.Headers[i].Name == name {
				store.Headers[i].URL = url
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("header %q not found", name)
		}
	case "delete-header":
		if name == "" {
			return errors.New("header name is required")
		}
		filtered := store.Headers[:0]
		found := false
		for _, item := range store.Headers {
			if item.Name == name {
				found = true
				continue
			}
			filtered = append(filtered, item)
		}
		if !found {
			return fmt.Errorf("header %q not found", name)
		}
		store.Headers = filtered
	default:
		return fmt.Errorf("unknown header command: %s", action)
	}
	if err := saveStore(store); err != nil {
		return err
	}
	fmt.Printf("%s completed\n", action)
	return nil
}

func crudDatabase(args []string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	action := args[0]
	items := positional(args[1:])
	name := ""
	if len(items) > 0 {
		name = items[0]
	}
	if name == "" {
		name, _ = flagValue(args, "name")
	}
	if action == "create-db" && name == "" {
		name, _ = flagValue(args, "instant")
	}
	engine, _ := flagValue(args, "engine")
	host, _ := flagValue(args, "host")
	port, _ := flagValue(args, "port")
	username, _ := flagValue(args, "username")
	password, _ := flagValue(args, "password")
	instant, _ := flagValue(args, "instant")
	engine = normalizedDatabaseEngine(engine)

	switch action {
	case "create-db":
		if name == "" {
			return errors.New("database name is required")
		}
		if engine == "" {
			return fmt.Errorf("unsupported database engine")
		}
		for _, item := range store.Databases {
			if item.Name == name {
				return fmt.Errorf("database %q already exists", name)
			}
		}
		store.Databases = append(store.Databases, Database{Name: name, Engine: engine, Host: host, Port: port, Username: username, Password: password, Instant: instant, Metadata: map[string]string{}})
	case "read-db":
		if name == "" {
			return printJSON(store.Databases)
		}
		for _, item := range store.Databases {
			if item.Name == name {
				return printJSON(item)
			}
		}
		return fmt.Errorf("database %q not found", name)
	case "update-db":
		if name == "" {
			return errors.New("database name is required")
		}
		found := false
		for i := range store.Databases {
			if store.Databases[i].Name == name {
				if engine != "" {
					store.Databases[i].Engine = engine
				}
				if host != "" {
					store.Databases[i].Host = host
				}
				if port != "" {
					store.Databases[i].Port = port
				}
				if username != "" {
					store.Databases[i].Username = username
				}
				if password != "" {
					store.Databases[i].Password = password
				}
				if instant != "" {
					store.Databases[i].Instant = instant
				}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("database %q not found", name)
		}
	case "delete-db":
		if name == "" {
			return errors.New("database name is required")
		}
		filtered := store.Databases[:0]
		found := false
		for _, item := range store.Databases {
			if item.Name == name {
				found = true
				continue
			}
			filtered = append(filtered, item)
		}
		if !found {
			return fmt.Errorf("database %q not found", name)
		}
		store.Databases = filtered
	default:
		return fmt.Errorf("unknown database command: %s", action)
	}
	if err := saveStore(store); err != nil {
		return err
	}
	fmt.Printf("%s completed\n", action)
	return nil
}

func projectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if stat, err := os.Stat(filepath.Join(dir, ".rex")); err == nil && stat.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", errors.New("REX project root not found")
}

func generateApplication(app Application) error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	appDir := filepath.Join(root, "odex", "packages", "REX", "applications", app.Name)
	dirs := []string{
		filepath.Join(appDir, "core"),
		filepath.Join(appDir, "shell"),
		filepath.Join(appDir, "shell", "shared", "UISDK"),
		filepath.Join(appDir, "http"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	files := map[string]string{
		filepath.Join(appDir, "Index.html"):                           "<!doctype html>\n<html lang=\"en\">\n  <head>\n    <meta charset=\"UTF-8\" />\n    <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" />\n    <title>" + app.Name + "</title>\n  </head>\n  <body>\n    <div id=\"app\"></div>\n    <script type=\"module\" src=\"./shell/main.ts\"></script>\n  </body>\n</html>\n",
		filepath.Join(appDir, "shell", "main.ts"):                     "export {};\n",
		filepath.Join(appDir, "shell", "shared", "UISDK", "index.ts"): "export {};\n",
	}
	manifest, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		return err
	}
	files[filepath.Join(appDir, "app.json")] = string(append(manifest, '\n'))
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func crudApplication(args []string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	action := args[0]
	items := positional(args[1:])
	name := ""
	if len(items) > 0 {
		name = items[0]
	}
	packageID, _ := flagValue(args, "packageId")
	iconSrc, _ := flagValue(args, "iconSrc")
	if iconSrc == "" {
		iconSrc, _ = flagValue(args, "IconSrc")
	}
	version, _ := flagValue(args, "version")
	description, _ := flagValue(args, "description")
	author, _ := flagValue(args, "author")
	entry, _ := flagValue(args, "entry")
	metadata := metadataValues(args)

	switch action {
	case "create-app":
		if name == "" {
			return errors.New("application name is required")
		}
		if packageID == "" {
			return errors.New("--packageId is required")
		}
		packageFound := false
		for _, pkg := range store.Packages {
			if pkg.Name == packageID {
				packageFound = true
				break
			}
		}
		if !packageFound {
			return fmt.Errorf("package %q not found", packageID)
		}
		for _, app := range store.Applications {
			if app.Name == name {
				return fmt.Errorf("application %q already exists", name)
			}
		}
		if version == "" {
			version = "1.0.0"
		}
		if entry == "" {
			entry = "shell/main.ts"
		}
		app := Application{
			Name:        name,
			PackageID:   packageID,
			IconSrc:     iconSrc,
			Version:     version,
			Description: description,
			Author:      author,
			Entry:       entry,
			Metadata:    metadata,
		}
		if err := generateApplication(app); err != nil {
			return err
		}
		store.Applications = append(store.Applications, app)
	case "read-app":
		if name == "" {
			return printJSON(store.Applications)
		}
		for _, app := range store.Applications {
			if app.Name == name {
				return printJSON(app)
			}
		}
		return fmt.Errorf("application %q not found", name)
	case "update-app":
		if name == "" {
			return errors.New("application name is required")
		}
		found := false
		for i := range store.Applications {
			if store.Applications[i].Name == name {
				if packageID != "" {
					packageFound := false
					for _, pkg := range store.Packages {
						if pkg.Name == packageID {
							packageFound = true
							break
						}
					}
					if !packageFound {
						return fmt.Errorf("package %q not found", packageID)
					}
					store.Applications[i].PackageID = packageID
				}
				if iconSrc != "" {
					store.Applications[i].IconSrc = iconSrc
				}
				if version != "" {
					store.Applications[i].Version = version
				}
				if description != "" {
					store.Applications[i].Description = description
				}
				if author != "" {
					store.Applications[i].Author = author
				}
				if entry != "" {
					store.Applications[i].Entry = entry
				}
				if len(metadata) > 0 {
					store.Applications[i].Metadata = metadata
				}
				if err := generateApplication(store.Applications[i]); err != nil {
					return err
				}
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("application %q not found", name)
		}
	case "delete-app":
		if name == "" {
			return errors.New("application name is required")
		}
		filtered := store.Applications[:0]
		found := false
		for _, app := range store.Applications {
			if app.Name == name {
				found = true
				continue
			}
			filtered = append(filtered, app)
		}
		if !found {
			return fmt.Errorf("application %q not found", name)
		}
		store.Applications = filtered
		root, err := projectRoot()
		if err != nil {
			return err
		}
		appDir := filepath.Join(root, "odex", "packages", "REX", "applications", name)
		if err := os.RemoveAll(appDir); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown application command: %s", action)
	}
	if err := saveStore(store); err != nil {
		return err
	}
	fmt.Printf("%s completed\n", action)
	return nil
}

func validatePort(name string, value int) error {
	if value < 1 || value > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", name)
	}
	return nil
}

func syncCoreNetworkPorts(corePort, uiPort int) {
	settings, err := loadCoreSettings()
	if err != nil {
		return
	}
	settings.Network.BackendPort = corePort
	settings.Network.FrontendPort = uiPort
	settings.Network.Ports = []int{corePort, uiPort}
	_ = saveCoreSettings(settings)
}

func configPorts(args []string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	if store.Config.UIPort == 0 {
		store.Config.UIPort = 10000
	}
	if store.Config.CorePort == 0 {
		store.Config.CorePort = 10000
	}

	if uiPort, ok := flagValue(args, "uiPort"); ok {
		value, err := strconv.Atoi(uiPort)
		if err != nil {
			return fmt.Errorf("invalid uiPort %q", uiPort)
		}
		if err := validatePort("uiPort", value); err != nil {
			return err
		}
		store.Config.UIPort = value
	}
	if corePort, ok := flagValue(args, "corePort"); ok {
		value, err := strconv.Atoi(corePort)
		if err != nil {
			return fmt.Errorf("invalid corePort %q", corePort)
		}
		if err := validatePort("corePort", value); err != nil {
			return err
		}
		store.Config.CorePort = value
	}
	if err := saveStore(store); err != nil {
		return err
	}
	syncCoreNetworkPorts(store.Config.CorePort, store.Config.UIPort)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(store.Config)
}

func testDatabase(name string) error {
	store, err := loadStore()
	if err != nil {
		return err
	}
	for _, db := range store.Databases {
		if db.Name != name {
			continue
		}
		if db.Host == "" {
			return errors.New("database host is not configured")
		}
		port := db.Port
		if port == "" {
			switch strings.ToLower(db.Engine) {
			case "sqlserver", "mssql":
				port = "1433"
			case "postgres", "postgresql":
				port = "5432"
			case "mysql", "mariadb":
				port = "3306"
			case "oracle":
				port = "1521"
			}
		}
		address := net.JoinHostPort(db.Host, port)
		if normalizedDatabaseEngine(db.Engine) != "sqlite" {
			conn, err := net.DialTimeout("tcp", address, 5*time.Second)
			if err != nil {
				return err
			}
			conn.Close()
		}
		if normalizedDatabaseEngine(db.Engine) == "sqlite" {
			fmt.Printf("Database %q is a local SQLite database\n", name)
			return nil
		}
		connection, err := openDatabase(db)
		if err != nil {
			return err
		}
		defer connection.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := connection.PingContext(ctx); err != nil {
			return err
		}
		fmt.Printf("Database %q is reachable at %s\n", name, address)
		return nil
	}
	return fmt.Errorf("database %q not found", name)
}

type entityDiagnosticsPrinted struct{}

func (entityDiagnosticsPrinted) Error() string { return "entity diagnostics were returned as JSON" }

func printEntityIssues(issues []storage.EntityDefinitionIssue) error {
	if err := printJSON(map[string]any{"valid": false, "issues": issues}); err != nil {
		return err
	}
	return entityDiagnosticsPrinted{}
}

func currentActor() (string, string) {
	actor := "system"
	if current, err := user.Current(); err == nil && current.Username != "" {
		actor = current.Username
	}
	role := strings.TrimSpace(os.Getenv("REX_OPERATOR_ROLE"))
	if role == "" {
		role = "user"
	}
	return actor, role
}

func entityDefinitionFromFile(path string) (storage.EntityDefinitionSpec, string, error) {
	var spec storage.EntityDefinitionSpec
	var reader io.Reader = os.Stdin
	if path != "-" {
		file, err := os.Open(path)
		if err != nil {
			return spec, "", fmt.Errorf("open entity definition: %w", err)
		}
		defer file.Close()
		reader = file
	}
	data, err := io.ReadAll(io.LimitReader(reader, 4_000_001))
	if err != nil {
		return spec, "", fmt.Errorf("read entity definition: %w", err)
	}
	if len(data) > 4_000_000 {
		return spec, "", errors.New("entity definition exceeds the 4MB limit")
	}
	var envelope struct {
		Definition *storage.EntityDefinitionSpec `json:"definition"`
		IconSVG    string                        `json:"icon_svg"`
	}
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(data, &shape); err != nil {
		return spec, "", fmt.Errorf("decode entity definition: %w", err)
	}
	if _, wrapped := shape["definition"]; wrapped {
		if err := decodeStrictEntityJSON(data, &envelope); err != nil {
			return spec, "", fmt.Errorf("decode entity definition envelope: %w", err)
		}
		if envelope.Definition == nil {
			return spec, "", errors.New("definition is required in the entity request envelope")
		}
		return *envelope.Definition, envelope.IconSVG, nil
	}
	if err := decodeStrictEntityJSON(data, &spec); err != nil {
		return spec, "", fmt.Errorf("decode entity definition: %w", err)
	}
	return spec, "", nil
}

func decodeStrictEntityJSON(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("multiple JSON values are not allowed")
		}
		return err
	}
	return nil
}

func storeEntityIcon(projectRoot, entityKey, iconSVG string) (string, error) {
	if err := storage.ValidateEntityIconSVG([]byte(iconSVG)); err != nil {
		return "", err
	}
	if len([]byte(iconSVG)) == 0 {
		return "", errors.New("SVG icon is empty")
	}
	digest := sha256.Sum256([]byte(iconSVG))
	filename := entityKey + "-" + hex.EncodeToString(digest[:]) + ".svg"
	iconDir := filepath.Join(projectRoot, "data", "entity-icons")
	if err := os.MkdirAll(iconDir, 0700); err != nil {
		return "", fmt.Errorf("create entity icon directory: %w", err)
	}
	path := filepath.Join(iconDir, filename)
	if existing, err := os.ReadFile(path); err == nil {
		if string(existing) != iconSVG {
			return "", errors.New("entity icon content hash conflict")
		}
		return filepath.ToSlash(filepath.Join("data", "entity-icons", filename)), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("check existing entity icon: %w", err)
	}

	temporary, err := os.CreateTemp(iconDir, ".entity-icon-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temporary entity icon: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0600); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("secure temporary entity icon: %w", err)
	}
	if _, err := temporary.Write([]byte(iconSVG)); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("write entity icon: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("sync entity icon: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("close entity icon: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		if existing, readErr := os.ReadFile(path); readErr == nil && string(existing) == iconSVG {
			return filepath.ToSlash(filepath.Join("data", "entity-icons", filename)), nil
		}
		return "", fmt.Errorf("install entity icon: %w", err)
	}
	return filepath.ToSlash(filepath.Join("data", "entity-icons", filename)), nil
}

func datasourceRegistered(datasourceID string) (bool, error) {
	store, err := loadStore()
	if err != nil {
		return false, fmt.Errorf("read OSM datasource registry: %w", err)
	}
	for _, database := range store.Databases {
		if database.Name == datasourceID || database.Metadata["datasource_id"] == datasourceID {
			return true, nil
		}
	}
	return false, nil
}

func documentCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("document command requires read or upsert")
	}
	root, err := projectRoot()
	if err != nil {
		return err
	}
	registry, err := storage.OpenEntityRegistryAt(root)
	if err != nil {
		return err
	}
	defer registry.Close()
	switch args[0] {
	case "read":
		items := positional(args[1:])
		if len(items) != 1 {
			return errors.New("document key is required")
		}
		doc, err := registry.ReadDocumentDefinition(context.Background(), items[0])
		if err != nil {
			return err
		}
		return printJSON(doc)
	case "upsert":
		path, ok := flagValue(args, "definition")
		if !ok || path == "" {
			return errors.New("--definition <path> is required")
		}
		var reader io.Reader = os.Stdin
		if path != "-" {
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("open document definition: %w", err)
			}
			defer file.Close()
			reader = file
		}
		data, err := io.ReadAll(io.LimitReader(reader, 4_000_001))
		if err != nil {
			return err
		}
		if len(data) > 4_000_000 {
			return errors.New("document definition exceeds the 4MB limit")
		}
		var doc storage.DocumentDefinitionSpec
		if err := decodeStrictEntityJSON(data, &doc); err != nil {
			return fmt.Errorf("decode document definition: %w", err)
		}
		actor, _ := currentActor()
		if err := registry.UpsertDocumentDefinition(context.Background(), doc, actor); err != nil {
			return printEntityIssues([]storage.EntityDefinitionIssue{{
				Code: "LGC-EDOCUMENT-DEFINITION", Severity: "error", MessageRaw: err.Error(),
				MessageAr:    "تعريف المستند غير صالح أو يتعارض مع قيد استحقاق مرتبط.",
				ResolutionAr: "راجع حقول المستند ومراجع القيود المرتبطة به.",
				VerifyStepAr: "تحقق من الحقول وأنواعها والمستندات الفرعية ثم أعد الحفظ.",
				Path:         "document",
			}})
		}
		return printJSON(doc)
	default:
		return fmt.Errorf("unknown document action %q", args[0])
	}
}

func entityCommand(args []string) error {
	if len(args) == 0 {
		return errors.New("entity command requires list, read, validate, upsert, xsql-inspect, transfer, link-accrual, link-document, or bindings")
	}
	if args[0] == "xsql-inspect" {
		return xsqlInspectCommand(args[1:])
	}
	root, err := projectRoot()
	if err != nil {
		return err
	}
	registry, err := storage.OpenEntityRegistryAt(root)
	if err != nil {
		return err
	}
	defer registry.Close()

	action := args[0]
	items := positional(args[1:])
	actor, actorRole := currentActor()
	switch action {
	case "list":
		definitions, err := registry.ListEntityDefinitions(context.Background())
		if err != nil {
			return err
		}
		return printJSON(definitions)
	case "read":
		if len(items) == 0 {
			return errors.New("entity key is required")
		}
		definition, err := registry.ReadEntityDefinition(context.Background(), items[0])
		if err != nil {
			return err
		}
		return printJSON(definition)
	case "validate", "upsert":
		definitionPath, _ := flagValue(args, "definition")
		if definitionPath == "" && len(items) > 0 {
			definitionPath = items[0]
		}
		if definitionPath == "" {
			return errors.New("--definition <path> is required")
		}
		spec, iconSVG, err := entityDefinitionFromFile(definitionPath)
		if err != nil {
			return err
		}
		registered, err := datasourceRegistered(spec.DatasourceID)
		if err != nil {
			return err
		}
		if !registered {
			return printEntityIssues([]storage.EntityDefinitionIssue{{
				Code: "LGC-EENTITY-DATASOURCE-UNKNOWN", Severity: "error",
				MessageRaw:   "datasource_id is not registered in OSM.",
				MessageAr:    "مصدر البيانات المشار إليه غير مسجل في OSM.",
				ResolutionAr: "سجّل مصدر البيانات في مدير الكور ثم اختر datasource_id المطابق.",
				VerifyStepAr: "اعرض مصادر البيانات المسجلة وتحقق من تطابق المعرّف.",
				Path:         "datasource_id",
			}})
		}
		if iconPath, hasIcon := flagValue(args, "icon-file"); hasIcon && iconPath != "" {
			icon, err := os.ReadFile(iconPath)
			if err != nil {
				return fmt.Errorf("read entity SVG icon: %w", err)
			}
			if err := storage.ValidateEntityIconSVG(icon); err != nil {
				return printEntityIssues([]storage.EntityDefinitionIssue{{
					Code: "LGC-EENTITY-ICON-SVG", Severity: "error",
					MessageRaw:   err.Error(),
					MessageAr:    "أيقونة SVG أكبر من الحد أو تحتوي محتوى غير آمن.",
					ResolutionAr: "استخدم ملف SVG صالحًا وآمنًا لا يتجاوز 2MB.",
					VerifyStepAr: "افحص الملف في الكور قبل ربط icon_asset_ref بالتعريف.",
					Path:         "icon_asset_ref",
				}})
			}
			iconSVG = string(icon)
		}
		issues := storage.ValidateEntityDefinition(spec, actorRole)
		if len(issues) > 0 {
			return printEntityIssues(issues)
		}
		if iconSVG != "" {
			if err := storage.ValidateEntityIconSVG([]byte(iconSVG)); err != nil {
				return printEntityIssues([]storage.EntityDefinitionIssue{{
					Code: "LGC-EENTITY-ICON-SVG", Severity: "error",
					MessageRaw:   err.Error(),
					MessageAr:    "أيقونة SVG أكبر من الحد أو تحتوي محتوى غير آمن.",
					ResolutionAr: "استخدم ملف SVG صالحًا وآمنًا لا يتجاوز 2MB.",
					VerifyStepAr: "افحص الملف في الكور قبل ربط icon_asset_ref بالتعريف.",
					Path:         "icon_asset_ref",
				}})
			}
			if action == "upsert" {
				spec.IconAssetRef, err = storeEntityIcon(root, spec.EntityKey, iconSVG)
				if err != nil {
					return err
				}
			}
		}
		if action == "validate" {
			if err := registry.ValidateEntityDefinition(context.Background(), spec, actor, actorRole); err != nil {
				var validationError *storage.EntityDefinitionValidationError
				if errors.As(err, &validationError) {
					return printEntityIssues(validationError.Issues)
				}
				return err
			}
			return printJSON(map[string]any{"valid": true, "entity_key": spec.EntityKey, "entity_type": spec.EntityType})
		}
		if err := registry.UpsertEntityDefinition(context.Background(), spec, actor, actorRole); err != nil {
			var validationError *storage.EntityDefinitionValidationError
			if errors.As(err, &validationError) {
				return printEntityIssues(validationError.Issues)
			}
			return err
		}
		saved, err := registry.ReadEntityDefinition(context.Background(), spec.EntityKey)
		if err != nil {
			return err
		}
		return printJSON(saved)
	case "transfer":
		if len(items) < 2 {
			return errors.New("entity key and target app key are required")
		}
		store, err := loadStore()
		if err != nil {
			return err
		}
		found := false
		for _, app := range store.Applications {
			if app.Name == items[1] {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("target app %q is not registered in OSM", items[1])
		}
		if err := registry.TransferEntityApp(context.Background(), items[0], items[1], actor); err != nil {
			return err
		}
		return printJSON(map[string]string{"entity_key": items[0], "app_key": items[1]})
	case "link-accrual":
		definitionPath, _ := flagValue(args, "definition")
		if len(items) == 0 || definitionPath == "" {
			return errors.New("entity key and --definition <accrual-json> are required")
		}
		data, err := os.ReadFile(definitionPath)
		if err != nil {
			return err
		}
		var accrual storage.AccrualDefinitionSpec
		if err := json.Unmarshal(data, &accrual); err != nil {
			return fmt.Errorf("decode accrual definition: %w", err)
		}
		if err := registry.LinkEntityAccrual(context.Background(), items[0], accrual, actor); err != nil {
			var validationError *storage.EntityDefinitionValidationError
			if errors.As(err, &validationError) {
				return printEntityIssues(validationError.Issues)
			}
			return err
		}
		return printJSON(map[string]string{"entity_key": items[0], "accrual_key": accrual.AccrualKey})
	case "link-document":
		definitionPath, _ := flagValue(args, "definition")
		if len(items) == 0 || definitionPath == "" {
			return errors.New("entity key and --definition <document-link-json> are required")
		}
		data, err := os.ReadFile(definitionPath)
		if err != nil {
			return err
		}
		var binding storage.DocumentImpactBinding
		if err := json.Unmarshal(data, &binding); err != nil {
			return fmt.Errorf("decode document impact binding: %w", err)
		}
		if err := registry.LinkEntityDocument(context.Background(), items[0], binding, actor); err != nil {
			return err
		}
		return printJSON(map[string]string{"entity_key": items[0], "document_key": binding.DocumentKey})
	case "bindings":
		if len(items) == 0 {
			return errors.New("entity key is required")
		}
		columnArg, _ := flagValue(args, "columns")
		var actualColumns []string
		for _, column := range strings.Split(columnArg, ",") {
			if column = strings.TrimSpace(column); column != "" {
				actualColumns = append(actualColumns, column)
			}
		}
		bindingMap, err := registry.ExportEntityBindingMap(context.Background(), items[0], actualColumns)
		if err != nil {
			return err
		}
		return printJSON(bindingMap)
	default:
		return fmt.Errorf("unknown entity command: %s", action)
	}
}

func initializeEntityRegistry() error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	registry, err := storage.OpenEntityRegistryAt(root)
	if err != nil {
		return err
	}
	return registry.Close()
}

func createPackageStructure(pkg Package) error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	code := pkg.Code
	if code == "" {
		code = pkg.Name
	}
	if code == "" || strings.ContainsAny(code, `/\\`) || code == "." || code == ".." ||
		!regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`).MatchString(code) {
		return fmt.Errorf("invalid package code")
	}
	packageRoot := filepath.Join(root, "packages", code)
	dirs := []string{
		filepath.Join(packageRoot, "apps"),
		filepath.Join(packageRoot, "workspaces"),
		filepath.Join(packageRoot, "shared"),
		filepath.Join(packageRoot, "localize"),
		filepath.Join(packageRoot, "data"),
		filepath.Join(packageRoot, "data", "entities"),
		filepath.Join(packageRoot, "data", "migrations"),
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	files := map[string]string{
		filepath.Join(packageRoot, "manifest.json"): fmt.Sprintf("{\n  \"id\": %q,\n  \"name\": %q,\n  \"nameAr\": %q,\n  \"packageId\": %q,\n  \"version\": %q,\n  \"status\": %q\n}\n",
			code, pkg.Name, pkg.Name, code, pkg.Version, pkg.Status),
		filepath.Join(packageRoot, "data", "connections.json"):           fmt.Sprintf("{\n  \"packageId\": %q,\n  \"databaseRef\": \"odex.db\",\n  \"enabledConnections\": [],\n  \"ruleKeys\": [],\n  \"syncPolicy\": {\"mode\":\"atomic\",\"dryRunRequired\":true,\"rollbackOnFailure\":true}\n}\n", code),
		filepath.Join(packageRoot, "data", "migrations", "history.json"): fmt.Sprintf("{\n  \"package\": %q,\n  \"history\": []\n}\n", code),
		filepath.Join(packageRoot, "data", "entities.json"):              "[]\n",
		filepath.Join(packageRoot, "data", "users.json"):                 "[]\n",
		filepath.Join(packageRoot, "data", "audit_logs.json"):            "[]\n",
		filepath.Join(packageRoot, "data", "app_status.json"):            "{\"status\":\"initialized\",\"lastUpdatedAt\":null}\n",
		filepath.Join(packageRoot, "localize", "ar.pm"):                  fmt.Sprintf("msgid \"\"\nmsgstr \"\"\n\"Language: ar\\n\"\n\"Direction: rtl\\n\"\n\"Plural-Forms: nplurals=6; plural=(n==0 ? 0 : n==1 ? 1 : n==2 ? 2 : n%%100>=3 && n%%100<=10 ? 3 : n%%100>=11 ? 4 : 5);\\n\"\n\n#: packages/%s/manifest.json\nmsgid %q\nmsgstr %q\n", code, pkg.Name, pkg.Name),
		filepath.Join(packageRoot, "localize", "en.pm"):                  fmt.Sprintf("msgid \"\"\nmsgstr \"\"\n\"Language: en\\n\"\n\"Direction: ltr\\n\"\n\"Plural-Forms: nplurals=2; plural=(n != 1);\\n\"\n\n#: packages/%s/manifest.json\nmsgid %q\nmsgstr %q\n", code, pkg.Name, pkg.Name),
	}
	for path, content := range files {
		if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(path, []byte(content), 0644); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}

	for _, dbName := range []string{"odex.db", "seed.db"} {
		dbPath := filepath.Join(packageRoot, "data", dbName)
		if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
			file, err := os.Create(dbPath)
			if err != nil {
				return err
			}
			if err := file.Close(); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func xsqlInspectCommand(args []string) error {
	queryPath, ok := flagValue(args, "query")
	if !ok || queryPath == "" {
		return errors.New("--query <path|-> is required")
	}
	var reader io.Reader = os.Stdin
	if queryPath != "-" {
		file, err := os.Open(queryPath)
		if err != nil {
			return fmt.Errorf("open XSQL query: %w", err)
		}
		defer file.Close()
		reader = file
	}
	data, err := io.ReadAll(io.LimitReader(reader, 400_001))
	if err != nil {
		return fmt.Errorf("read XSQL query: %w", err)
	}
	if len(data) > 400_000 || !utf8.Valid(data) {
		return errors.New("XSQL query exceeds the input limit or is not valid UTF-8")
	}
	analysis, err := storage.AnalyzeXSQL(string(data))
	if err != nil {
		return printEntityIssues([]storage.EntityDefinitionIssue{{
			Code: "LGC-EENTITY-XSQL-SYNTAX", Severity: "error", MessageRaw: err.Error(),
			MessageAr:    "بنية استعلام XSQL غير صالحة.",
			ResolutionAr: "استخدم SELECT أو WITH واحدًا ومعاملات {{name}} صحيحة. هذا الأمر لا ينفذ الاستعلام.",
			VerifyStepAr: "راجع علامات الاقتباس والتعليقات والأقواس ثم أعد الفحص.",
			Path:         "xsql_query",
		}})
	}
	return printJSON(analysis)
}

type entityDefinitionSummary struct {
	EntityKey    string `json:"entity_key"`
	EntityType   string `json:"entity_type"`
	Label        string `json:"label"`
	DatasourceID string `json:"datasource_id"`
	Status       string `json:"status"`
	FieldCount   int    `json:"field_count"`
}

func entityDefinitionsAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root, err := projectRoot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	registry, err := storage.OpenEntityRegistryAt(root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer registry.Close()
	definitions, err := registry.ListEntityDefinitions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	summaries := make([]entityDefinitionSummary, 0, len(definitions))
	for _, definition := range definitions {
		summaries = append(summaries, entityDefinitionSummary{
			EntityKey: definition.EntityKey, EntityType: definition.EntityType,
			Label: definition.Label, DatasourceID: definition.DatasourceID,
			Status: definition.Status, FieldCount: len(definition.Fields),
		})
	}
	if err := json.NewEncoder(w).Encode(summaries); err != nil {
		http.Error(w, "encode entity summaries: "+err.Error(), http.StatusInternalServerError)
	}
}

func packageAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	store, err := loadStore()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		packages := append([]Package{}, store.Packages...)
		root, err := projectRoot()
		if err == nil {
			entries, err := os.ReadDir(filepath.Join(root, "packages"))
			if err == nil {
				known := map[string]bool{}
				for _, pkg := range packages {
					known[strings.ToLower(pkg.Code)] = true
					if pkg.Code == "" {
						known[strings.ToLower(pkg.Name)] = true
					}
				}
				for _, entry := range entries {
					if !entry.IsDir() {
						continue
					}
					code := entry.Name()
					if code == "connectors" || code == "shared" || code == "uisdk" || known[strings.ToLower(code)] {
						continue
					}
					manifestPath := filepath.Join(root, "packages", code, "manifest.json")
					pkg := Package{Name: code, Code: code, Status: "نشط", Version: "1.0.0"}
					if data, err := os.ReadFile(manifestPath); err == nil {
						var manifest map[string]any
						if json.Unmarshal(data, &manifest) == nil {
							if name, ok := manifest["name"].(string); ok && name != "" {
								pkg.Name = name
							}
							if nameAr, ok := manifest["nameAr"].(string); ok && nameAr != "" && pkg.Name == code {
								pkg.Name = nameAr
							}
							if version, ok := manifest["version"].(string); ok {
								pkg.Version = version
							}
							if status, ok := manifest["status"].(string); ok {
								pkg.Status = status
							}
						}
					}
					packages = append(packages, pkg)
				}
			}
		}
		if err := json.NewEncoder(w).Encode(packages); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case http.MethodPost:
		var pkg Package
		if err := json.NewDecoder(r.Body).Decode(&pkg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if pkg.Name == "" && pkg.Code != "" {
			pkg.Name = pkg.Code
		}
		if pkg.Name == "" {
			http.Error(w, "package name is required", http.StatusBadRequest)
			return
		}
		for _, existing := range store.Packages {
			if existing.Name == pkg.Name || (pkg.Code != "" && existing.Code == pkg.Code) {
				http.Error(w, "package already exists", http.StatusConflict)
				return
			}
		}
		store.Packages = append(store.Packages, pkg)
		if err := createPackageStructure(pkg); err != nil {
			store.Packages = store.Packages[:len(store.Packages)-1]
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(pkg)
	case http.MethodPut:
		var update struct {
			OldName string `json:"oldName"`
			Package
		}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		target := update.OldName
		if target == "" {
			target = update.Name
		}
		found := false
		for i := range store.Packages {
			if store.Packages[i].Name == target || (update.Code != "" && store.Packages[i].Code == update.Code) {
				store.Packages[i] = update.Package
				if store.Packages[i].Name == "" {
					store.Packages[i].Name = update.Code
				}
				found = true
				break
			}
		}
		if !found {
			http.Error(w, "package not found", http.StatusNotFound)
			return
		}
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		root, err := projectRoot()
		if err == nil {
			manifestPath := filepath.Join(root, "packages", update.Code, "manifest.json")
			if update.Code != "" {
				manifest := fmt.Sprintf("{\n  \"id\": %q,\n  \"name\": %q,\n  \"nameAr\": %q,\n  \"packageId\": %q,\n  \"version\": %q,\n  \"status\": %q\n}\n",
					update.Code, update.Name, update.Name, update.Code, update.Version, update.Status)
				if err := os.MkdirAll(filepath.Dir(manifestPath), 0755); err == nil {
					_ = os.WriteFile(manifestPath, []byte(manifest), 0644)
				}
			}
		}
		json.NewEncoder(w).Encode(store.Packages)
	case http.MethodDelete:
		name := r.URL.Query().Get("name")
		code := r.URL.Query().Get("code")
		if name == "" && code == "" {
			http.Error(w, "package name or code is required", http.StatusBadRequest)
			return
		}
		filtered := store.Packages[:0]
		found := false
		deletedCode := code
		for _, pkg := range store.Packages {
			if pkg.Name == name || (code != "" && pkg.Code == code) {
				found = true
				if deletedCode == "" {
					deletedCode = pkg.Code
				}
				continue
			}
			filtered = append(filtered, pkg)
		}
		if !found {
			http.Error(w, "package not found", http.StatusNotFound)
			return
		}
		store.Packages = filtered
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		root, err := projectRoot()
		if err == nil {
			folderCode := deletedCode
			if folderCode == "" {
				folderCode = name
			}
			packageRoot := filepath.Join(root, "packages", folderCode)
			if _, err := os.Stat(packageRoot); err == nil {
				if err := os.RemoveAll(packageRoot); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func coreSettingsPath() (string, error) {
	dir, err := baseDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "core-settings.json"), nil
}

func defaultCoreSettings() CoreSettings {
	return CoreSettings{
		Network:    CoreNetworkSettings{Hosts: []string{"127.0.0.1"}, Ports: []int{10000, 10000}, BackendPort: 10000, FrontendPort: 10000, MonitorEnabled: true, Allowlist: []CoreHostRule{}, Denylist: []CoreHostRule{}, Priority: "deny"},
		Package:    CorePackageSettings{MaxPackages: 100, AllowActivation: true, AllowLock: true, LoadPriority: "order"},
		Identity:   CoreIdentitySettings{},
		FiscalYear: CoreFiscalYearSettings{StartMonth: 1, StartDay: 1, Locked: false},
		Users:      []CoreUserSettings{},
		Roles:      []CoreRoleSettings{},
		UpdatedAt:  time.Now().UTC().Format(time.RFC3339),
	}
}

func loadCoreSettings() (CoreSettings, error) {
	path, err := coreSettingsPath()
	if err != nil {
		return CoreSettings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultCoreSettings(), nil
	}
	if err != nil {
		return CoreSettings{}, err
	}
	var settings CoreSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return CoreSettings{}, err
	}
	return settings, nil
}

func saveCoreSettings(settings CoreSettings) error {
	path, err := coreSettingsPath()
	if err != nil {
		return err
	}
	settings.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "core-settings-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func normalizeCoreHost(value string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(value))
	if host == "" {
		return "", errors.New("empty host")
	}
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimPrefix(host, "https://")
	host = strings.Trim(host, "[]")
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if strings.Contains(host, "-") {
		parts := strings.Split(host, "-")
		if len(parts) == 2 && net.ParseIP(strings.TrimSpace(parts[0])) != nil && net.ParseIP(strings.TrimSpace(parts[1])) != nil {
			return parts[0] + "-" + parts[1], nil
		}
	}
	if strings.Contains(host, "/") {
		if _, _, err := net.ParseCIDR(host); err == nil {
			return host, nil
		}
		return "", fmt.Errorf("invalid CIDR %q", value)
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String(), nil
	}
	if strings.HasPrefix(host, "*.") {
		host = host[2:]
	}
	if len(host) > 253 || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") {
		return "", fmt.Errorf("invalid host %q", value)
	}
	labels := strings.Split(host, ".")
	if len(labels) < 1 {
		return "", fmt.Errorf("invalid host %q", value)
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return "", fmt.Errorf("invalid host %q", value)
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' {
				return "", fmt.Errorf("invalid host %q", value)
			}
		}
		if strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", fmt.Errorf("invalid host %q", value)
		}
	}
	return host, nil
}

func coreHostRuleIsAllowed(settings CoreSettings, host string) (bool, string) {
	candidate := strings.ToLower(strings.TrimSpace(host))
	match := func(rules []CoreHostRule) bool {
		for _, rule := range rules {
			if !rule.Enabled {
				continue
			}
			pattern := strings.ToLower(strings.TrimSpace(rule.Host))
			if pattern == candidate || (strings.HasPrefix(pattern, "*.") && strings.HasSuffix(candidate, pattern[1:])) {
				return true
			}
			if ip := net.ParseIP(candidate); ip != nil {
				if _, cidr, err := net.ParseCIDR(pattern); err == nil && cidr.Contains(ip) {
					return true
				}
			}
			if strings.Contains(pattern, "-") {
				parts := strings.SplitN(pattern, "-", 2)
				if len(parts) == 2 {
					left, right := net.ParseIP(strings.TrimSpace(parts[0])), net.ParseIP(strings.TrimSpace(parts[1]))
					ip := net.ParseIP(candidate)
					if left != nil && right != nil && ip != nil {
						if bytes.Compare(ip, left) >= 0 && bytes.Compare(ip, right) <= 0 {
							return true
						}
					}
				}
			}
		}
		return false
	}
	allow := match(settings.Network.Allowlist)
	deny := match(settings.Network.Denylist)
	if settings.Network.Priority == "allow" && allow {
		return true, "allow"
	}
	if deny {
		return false, "deny"
	}
	if allow {
		return true, "allow"
	}
	return len(settings.Network.Allowlist) == 0, "default"
}

var coreNetworkProbeMu sync.Mutex
var coreNetworkProbeHistory = make([]map[string]any, 0, 180)
var coreNetworkDebugEvents = make([]map[string]any, 0, 500)

func appendCoreNetworkDebug(level, host, event, status string, details map[string]any) {
	coreNetworkProbeMu.Lock()
	defer coreNetworkProbeMu.Unlock()
	entry := map[string]any{
		"id":        fmt.Sprintf("%d", time.Now().UnixNano()),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     level,
		"host":      host,
		"event":     event,
		"status":    status,
		"details":   details,
	}
	coreNetworkDebugEvents = append(coreNetworkDebugEvents, entry)
	if len(coreNetworkDebugEvents) > 500 {
		coreNetworkDebugEvents = coreNetworkDebugEvents[len(coreNetworkDebugEvents)-500:]
	}
}

func appendCoreLog(category, action, actor, status string, details map[string]any) {
	dir, err := baseDir()
	if err != nil {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}
	entry := map[string]any{
		"id":        fmt.Sprintf("%d", time.Now().UnixNano()),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"category":  category,
		"action":    action,
		"actor":     actor,
		"status":    status,
		"details":   details,
	}
	data, _ := json.Marshal(entry)
	path := filepath.Join(dir, "core-system.log")
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer file.Close()
	_, _ = file.Write(append(data, '\n'))
}

func coreSettingsAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		settings, err := loadCoreSettings()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store, storeErr := loadStore()
		if storeErr == nil {
			if store.Config.CorePort > 0 {
				settings.Network.BackendPort = store.Config.CorePort
			}
			if store.Config.UIPort > 0 {
				settings.Network.FrontendPort = store.Config.UIPort
			}
			if settings.Network.BackendPort > 0 && settings.Network.FrontendPort > 0 {
				settings.Network.Ports = []int{settings.Network.BackendPort, settings.Network.FrontendPort}
			}
		}
		_ = json.NewEncoder(w).Encode(settings)
	case http.MethodPut:
		var settings CoreSettings
		if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if len(settings.Network.Ports) > 0 {
			for _, port := range settings.Network.Ports {
				if port < 1 || port > 65535 {
					http.Error(w, "invalid port", http.StatusBadRequest)
					return
				}
			}
		}
		if settings.Network.Priority != "deny" && settings.Network.Priority != "allow" {
			settings.Network.Priority = "deny"
		}
		for name, rules := range map[string][]CoreHostRule{"allow": settings.Network.Allowlist, "deny": settings.Network.Denylist} {
			seen := make(map[string]bool)
			normalized := make([]CoreHostRule, 0, len(rules))
			for _, rule := range rules {
				host, err := normalizeCoreHost(rule.Host)
				if err != nil {
					http.Error(w, fmt.Sprintf("invalid %s host %q", name, rule.Host), http.StatusBadRequest)
					return
				}
				if !seen[host] {
					seen[host] = true
					normalized = append(normalized, CoreHostRule{Host: host, Enabled: rule.Enabled})
				}
			}
			if name == "allow" {
				settings.Network.Allowlist = normalized
			} else {
				settings.Network.Denylist = normalized
			}
		}
		backendPort := settings.Network.BackendPort
		frontendPort := settings.Network.FrontendPort
		if len(settings.Network.Ports) >= 2 {
			backendPort = settings.Network.Ports[0]
			frontendPort = settings.Network.Ports[1]
		} else if len(settings.Network.Ports) == 1 {
			backendPort = settings.Network.Ports[0]
			if frontendPort == 0 {
				frontendPort = backendPort
			}
		}
		if backendPort == 0 {
			backendPort = 10000
		}
		if frontendPort == 0 {
			frontendPort = 10000
		}
		if err := validatePort("backendPort", backendPort); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := validatePort("frontendPort", frontendPort); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		settings.Network.BackendPort = backendPort
		settings.Network.FrontendPort = frontendPort
		settings.Network.Ports = []int{backendPort, frontendPort}
		if err := saveCoreSettings(settings); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		store, storeErr := loadStore()
		if storeErr == nil {
			store.Config.CorePort = backendPort
			store.Config.UIPort = frontendPort
			_ = saveStore(store)
		}
		appendCoreLog("system", "settings.update", "core-admin", "ok", map[string]any{"network": settings.Network})
		_ = json.NewEncoder(w).Encode(settings)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func coreNetworkProbeAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	settings, err := loadCoreSettings()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	host := strings.TrimSpace(r.URL.Query().Get("host"))
	if host == "" && len(settings.Network.Hosts) > 0 {
		host = settings.Network.Hosts[0]
	}
	host, err = normalizeCoreHost(host)
	if err != nil {
		appendCoreNetworkDebug("error", host, "probe", "invalid", map[string]any{"resolution_ar": "تحقق من صيغة المضيف.", "verify_step_ar": "أعد إدخال المضيف أو CIDR صحيح."})
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	allowed, match := coreHostRuleIsAllowed(settings, host)
	latency := int64(0)
	status := "down"
	if allowed {
		port := "10000"
		if len(settings.Network.Ports) > 0 {
			port = strconv.Itoa(settings.Network.Ports[0])
		}
		start := time.Now()
		resp, probeErr := http.Get("http://127.0.0.1:" + port + "/health")
		latency = time.Since(start).Milliseconds()
		if probeErr == nil && resp != nil {
			resp.Body.Close()
			status = "up"
			if latency >= 500 {
				status = "degraded"
			}
		}
		appendCoreNetworkDebug("info", host, "probe", status, map[string]any{"match": match, "latencyMs": latency})
	} else {
		appendCoreNetworkDebug("warning", host, "allow_block", "blocked", map[string]any{"match": match, "resolution_ar": "راجع أولويات الحظر والسماح.", "verify_step_ar": "تحقق من تطابق المضيف في القائمتين."})
	}
	sample := map[string]any{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"host":      host,
		"latencyMs": latency,
		"success":   status != "down",
		"status":    status,
		"match":     match,
		"allowed":   allowed,
	}
	coreNetworkProbeMu.Lock()
	coreNetworkProbeHistory = append(coreNetworkProbeHistory, sample)
	if len(coreNetworkProbeHistory) > 180 {
		coreNetworkProbeHistory = coreNetworkProbeHistory[len(coreNetworkProbeHistory)-180:]
	}
	history := append([]map[string]any(nil), coreNetworkProbeHistory...)
	coreNetworkProbeMu.Unlock()
	_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "latencyMs": latency, "allowed": allowed, "match": match, "host": host, "history": history})
}

func coreNetworkDebugAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	level := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("level")))
	hostFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("host")))
	coreNetworkProbeMu.Lock()
	items := make([]map[string]any, 0, len(coreNetworkDebugEvents))
	for i := len(coreNetworkDebugEvents) - 1; i >= 0; i-- {
		item := coreNetworkDebugEvents[i]
		if level != "" && level != "all" && fmt.Sprint(item["level"]) != level {
			continue
		}
		if hostFilter != "" && !strings.Contains(strings.ToLower(fmt.Sprint(item["host"])), hostFilter) {
			continue
		}
		items = append(items, item)
	}
	coreNetworkProbeMu.Unlock()
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "total": len(items)})
}

func coreHealthAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	start := time.Now()
	settings, err := loadCoreSettings()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	port := "10000"
	if len(settings.Network.Ports) > 0 && settings.Network.Ports[0] > 0 {
		port = strconv.Itoa(settings.Network.Ports[0])
	}
	resp, err := http.Get("http://127.0.0.1:" + port + "/health")
	status := "ok"
	latency := time.Since(start).Milliseconds()
	if err != nil || resp == nil {
		status = "error"
	} else {
		resp.Body.Close()
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":    status,
		"latencyMs": latency,
		"hosts":     settings.Network.Hosts,
		"ports":     settings.Network.Ports,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

func coreSeedAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Scope   string `json:"scope"`
		Package string `json:"package,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	pkg := strings.TrimSpace(req.Package)
	if pkg == "" {
		pkg = "rex"
	}
	root, err := projectRoot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	packageRoot := filepath.Join(root, "packages", pkg)
	counts, err := engines.SeedSharedData(packageRoot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	appendCoreLog("seed", "shared.seed", "core-admin", "ok", map[string]any{"scope": req.Scope, "counts": counts})
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "scope": req.Scope, "counts": counts})
}

func coreLogsAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir, err := baseDir()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	if page < 1 {
		page = 1
	}
	data, err := os.ReadFile(filepath.Join(dir, "core-system.log"))
	if errors.Is(err, os.ErrNotExist) {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}, "page": page, "pageSize": pageSize, "total": 0})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	items := make([]map[string]any, 0)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			continue
		}
		var item map[string]any
		if json.Unmarshal([]byte(lines[i]), &item) != nil {
			continue
		}
		if category != "" && fmt.Sprint(item["category"]) != category {
			continue
		}
		items = append(items, item)
	}
	start := (page - 1) * pageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + pageSize
	if end > len(items) {
		end = len(items)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items[start:end], "page": page, "pageSize": pageSize, "total": len(items)})
}

func addZipFiles(root string, zw *zip.Writer, allowedRoots []string) error {
	for _, relRoot := range allowedRoots {
		fullRoot := filepath.Join(root, relRoot)
		info, err := os.Stat(fullRoot)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		if !info.IsDir() {
			data, err := os.ReadFile(fullRoot)
			if err != nil {
				return err
			}
			h := &zip.FileHeader{Name: filepath.ToSlash(relRoot), Method: zip.Deflate}
			h.SetMode(0644)
			w, err := zw.CreateHeader(h)
			if err != nil {
				return err
			}
			if _, err := w.Write(data); err != nil {
				return err
			}
			continue
		}
		err = filepath.WalkDir(fullRoot, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			h := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate}
			h.SetMode(0644)
			w, err := zw.CreateHeader(h)
			if err != nil {
				return err
			}
			_, err = w.Write(data)
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func coreBackupAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root, err := projectRoot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	dir, err := baseDir()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmp, err := os.CreateTemp("", "odex-backup-*.zip")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	zw := zip.NewWriter(tmp)
	allowed := []string{
		filepath.Join("core", "localize"),
		filepath.Join("packages", "rex", "localize"),
		filepath.Join("packages", "rex", "data"),
		filepath.Join("migrations"),
	}
	if err := addZipFiles(root, zw, allowed); err != nil {
		tmp.Close()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	settings, _ := loadCoreSettings()
	settingsData, _ := json.MarshalIndent(settings, "", "2")
	wr, _ := zw.Create("manifest/core-settings.json")
	_, _ = wr.Write(settingsData)
	storeData, _ := os.ReadFile(filepath.Join(dir, "osm.json"))
	if len(storeData) > 0 {
		wr, _ = zw.Create("manifest/osm.json")
		_, _ = wr.Write(storeData)
	}
	if err := zw.Close(); err != nil {
		tmp.Close()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmp.Close(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := os.ReadFile(tmpName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sum := sha256.Sum256(data)
	appendCoreLog("backup", "backup.create", "core-admin", "ok", map[string]any{"sha256": hex.EncodeToString(sum[:])})
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=odex-backup.zip")
	_, _ = w.Write(data)
}

func coreRestoreAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file, header, err := r.FormFile("archive")
	if err != nil {
		http.Error(w, "archive is required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	if header.Size <= 0 {
		http.Error(w, "empty archive", http.StatusBadRequest)
		return
	}
	tmpArchive, err := os.CreateTemp("", "odex-restore-*.zip")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpArchiveName := tmpArchive.Name()
	defer os.Remove(tmpArchiveName)
	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmpArchive, sum), file); err != nil {
		tmpArchive.Close()
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := tmpArchive.Close(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	reader, err := zip.OpenReader(tmpArchiveName)
	if err != nil {
		http.Error(w, "invalid zip archive", http.StatusBadRequest)
		return
	}
	defer reader.Close()
	root, err := projectRoot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	restoreRoot, err := os.MkdirTemp("", "odex-restore-stage-*")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.RemoveAll(restoreRoot)
	allowedPrefix := map[string]bool{
		"core/localize/":         true,
		"packages/rex/localize/": true,
		"packages/rex/data/":     true,
		"migrations/":            true,
		"manifest/":              true,
	}
	for _, entry := range reader.File {
		name := strings.TrimPrefix(filepath.ToSlash(entry.Name), "./")
		prefixAllowed := false
		for prefix := range allowedPrefix {
			if name == strings.TrimSuffix(prefix, "/") || strings.HasPrefix(name, prefix) {
				prefixAllowed = true
				break
			}
		}
		if !prefixAllowed {
			continue
		}
		dest := filepath.Join(restoreRoot, filepath.FromSlash(name))
		if !strings.HasPrefix(filepath.Clean(dest), filepath.Clean(restoreRoot)+string(os.PathSeparator)) {
			http.Error(w, "unsafe archive path", http.StatusBadRequest)
			return
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(dest, 0755); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		src, err := entry.Open()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		dst, err := os.Create(dest)
		if err != nil {
			src.Close()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, copyErr := io.Copy(dst, src)
		src.Close()
		dstCloseErr := dst.Close()
		if copyErr != nil || dstCloseErr != nil {
			http.Error(w, "failed to stage archive", http.StatusBadRequest)
			return
		}
	}
	for _, rel := range []string{"core/localize", "packages/rex/localize", "packages/rex/data", "migrations"} {
		src := filepath.Join(restoreRoot, filepath.FromSlash(rel))
		dest := filepath.Join(root, filepath.FromSlash(rel))
		if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.Rename(dest, dest+".odex-rollback"); err != nil && !errors.Is(err, os.ErrNotExist) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.Rename(src, dest); err != nil {
			if rollbackErr := os.Rename(dest+".odex-rollback", dest); rollbackErr != nil {
				http.Error(w, "restore and rollback failed", http.StatusInternalServerError)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = os.RemoveAll(dest + ".odex-rollback")
	}
	if manifest := filepath.Join(restoreRoot, "manifest", "core-settings.json"); fileExists(manifest) {
		data, err := os.ReadFile(manifest)
		if err == nil {
			var settings CoreSettings
			if json.Unmarshal(data, &settings) == nil {
				_ = saveCoreSettings(settings)
			}
		}
	}
	appendCoreLog("restore", "backup.restore", "core-admin", "ok", map[string]any{"sha256": hex.EncodeToString(sum.Sum(nil))})
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "restored", "sha256": hex.EncodeToString(sum.Sum(nil))})
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

type GitCredentialConfig struct {
	Repository string `json:"repository"`
	Username   string `json:"username,omitempty"`
	RemoteName string `json:"remoteName"`
	UpdatedAt  string `json:"updatedAt"`
}

func gitCredentialConfigPath() (string, error) {
	dir, err := baseDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "git.json"), nil
}

func saveGitCredentialConfig(config GitCredentialConfig) error {
	path, err := gitCredentialConfigPath()
	if err != nil {
		return err
	}
	config.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}

func loadGitCredentialConfig() (GitCredentialConfig, error) {
	path, err := gitCredentialConfigPath()
	if err != nil {
		return GitCredentialConfig{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return GitCredentialConfig{}, nil
	}
	if err != nil {
		return GitCredentialConfig{}, err
	}
	var config GitCredentialConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return GitCredentialConfig{}, err
	}
	return config, nil
}

func gitProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git repository not found: %s", strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func runGit(root string, args ...string) (string, error) {
	cmdArgs := append([]string{"-C", root}, args...)
	cmd := exec.Command("git", cmdArgs...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		text := strings.TrimSpace(string(out))
		if text == "" {
			text = err.Error()
		}
		return text, fmt.Errorf("git %s failed: %s", strings.Join(args, " "), text)
	}
	return strings.TrimSpace(string(out)), nil
}

func gitAddGit(args []string) error {
	repository, ok := flagValue(args, "repo")
	if !ok {
		repository, ok = flagValue(args, "link")
	}
	if !ok || strings.TrimSpace(repository) == "" {
		return errors.New("usage: osm add-git --repo <url> [--link <url>] [--username <user>] [--password <password>]")
	}
	username, _ := flagValue(args, "username")
	password, _ := flagValue(args, "password")
	if strings.TrimSpace(username) == "" {
		username = ""
	}
	root, err := gitProjectRoot()
	if err != nil {
		return err
	}
	if _, err := runGit(root, "remote", "get-url", "origin"); err == nil {
		if _, err := runGit(root, "remote", "set-url", "origin", repository); err != nil {
			return err
		}
	} else if _, err := runGit(root, "remote", "add", "origin", repository); err != nil {
		return err
	}
	if strings.TrimSpace(username) != "" {
		if _, err := runGit(root, "config", "credential.username", username); err != nil {
			return err
		}
	}
	if strings.TrimSpace(password) != "" {
		if err := configureGitCredentialHelper(username, password); err != nil {
			return err
		}
	}
	config := GitCredentialConfig{
		Repository: repository,
		Username:   username,
		RemoteName: "origin",
	}
	if err := saveGitCredentialConfig(config); err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(map[string]any{
		"status":         "ok",
		"repository":     repository,
		"username":       username,
		"passwordStored": false,
	})
}

func configureGitCredentialHelper(username, password string) error {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return nil
	}
	credentialInput := fmt.Sprintf("protocol=https\nhost=github.com\nusername=%s\npassword=%s\n\n", username, password)
	cmd := exec.Command("git", "credential", "approve")
	cmd.Stdin = strings.NewReader(credentialInput)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git credential approval failed: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func gitPush(args []string) error {
	commitMessage, _ := flagValue(args, "commitMessage")
	if strings.TrimSpace(commitMessage) == "" {
		commitMessage = "chore: update project files"
	}
	root, err := gitProjectRoot()
	if err != nil {
		return err
	}
	if _, err := runGit(root, "add", "-A"); err != nil {
		return err
	}
	staged, err := runGit(root, "diff", "--cached", "--name-only")
	if err != nil {
		return err
	}
	commit := ""
	if strings.TrimSpace(staged) != "" {
		if _, err := runGit(root, "commit", "-m", commitMessage,
			"-m", "Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"); err != nil {
			return err
		}
		commit, err = runGit(root, "rev-parse", "--short", "HEAD")
		if err != nil {
			return err
		}
	}
	if _, err := runGit(root, "push", "-u", "origin", "HEAD"); err != nil {
		return err
	}
	return printJSON(map[string]any{"status": "ok", "commit": commit})
}

func gitPull(args []string) error {
	root, err := gitProjectRoot()
	if err != nil {
		return err
	}
	if _, err := runGit(root, "fetch", "origin"); err != nil {
		return err
	}
	branch, err := runGit(root, "branch", "--show-current")
	if err != nil {
		return err
	}
	if strings.TrimSpace(branch) == "" {
		return errors.New("detached HEAD is not supported")
	}
	output, err := runGit(root, "pull", "--ff-only", "origin", branch)
	if err != nil {
		return err
	}
	return printJSON(map[string]any{"status": "ok", "branch": branch, "output": output})
}

func coreTransferAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		TargetOS string `json:"targetOS"`
		Host     string `json:"host"`
		Port     int    `json:"port"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	target := strings.ToLower(strings.TrimSpace(req.TargetOS))
	if target != "windows" && target != "linux" {
		http.Error(w, "targetOS must be windows or linux", http.StatusBadRequest)
		return
	}
	if req.Host == "" || req.Port < 1 || req.Port > 65535 {
		http.Error(w, "host and valid port are required", http.StatusBadRequest)
		return
	}
	manifest := map[string]any{
		"targetOS":  target,
		"host":      req.Host,
		"port":      req.Port,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
		"dryRun":    true,
	}
	data, _ := json.MarshalIndent(manifest, "", "  ")
	sum := sha256.Sum256(data)
	appendCoreLog("transfer", "transfer.manifest", "core-admin", "pending", map[string]any{"targetOS": target, "host": req.Host, "sha256": hex.EncodeToString(sum[:])})
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "verified", "manifest": manifest, "sha256": hex.EncodeToString(sum[:])})
}

func databaseAPIHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	store, err := loadStore()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if err := json.NewEncoder(w).Encode(store.Databases); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	case http.MethodPost:
		var db Database
		if err := json.NewDecoder(r.Body).Decode(&db); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if db.Name == "" {
			http.Error(w, "database name is required", http.StatusBadRequest)
			return
		}
		if db.Engine != "" {
			normalized := normalizedDatabaseEngine(strings.ToLower(strings.ReplaceAll(db.Engine, " ", "")))
			if normalized != "" {
				db.Engine = normalized
			}
		}
		for _, existing := range store.Databases {
			if existing.Name == db.Name {
				http.Error(w, "database already exists", http.StatusConflict)
				return
			}
		}
		store.Databases = append(store.Databases, db)
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(db)
	case http.MethodPut:
		var update struct {
			OldName string `json:"oldName"`
			Database
		}
		if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		target := update.OldName
		if target == "" {
			target = update.Name
		}
		if update.Engine != "" {
			normalized := normalizedDatabaseEngine(strings.ToLower(strings.ReplaceAll(update.Engine, " ", "")))
			if normalized != "" {
				update.Engine = normalized
			}
		}
		found := false
		for i := range store.Databases {
			if store.Databases[i].Name == target {
				store.Databases[i] = update.Database
				found = true
				break
			}
		}
		if !found {
			http.Error(w, "database not found", http.StatusNotFound)
			return
		}
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(store.Databases)
	case http.MethodDelete:
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "database name is required", http.StatusBadRequest)
			return
		}
		filtered := store.Databases[:0]
		found := false
		for _, db := range store.Databases {
			if db.Name == name {
				found = true
				continue
			}
			filtered = append(filtered, db)
		}
		if !found {
			http.Error(w, "database not found", http.StatusNotFound)
			return
		}
		store.Databases = filtered
		if err := saveStore(store); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func runServer(args []string) error {
	host, hasHost := flagValue(args, "host")
	port, hasPort := flagValue(args, "port")
	uiPort := "10000"
	if !hasHost || host == "" {
		host = "127.0.0.1"
	}
	if !hasPort || port == "" {
		store, err := loadStore()
		if err != nil {
			return err
		}
		if store.Config.CorePort > 0 {
			port = strconv.Itoa(store.Config.CorePort)
		} else {
			port = "10000"
		}
	}
	if _, err := strconv.Atoi(port); err != nil {
		return fmt.Errorf("invalid port %q", port)
	}
	store, storeErr := loadStore()
	if storeErr == nil && store.Config.UIPort > 0 {
		uiPort = strconv.Itoa(store.Config.UIPort)
	}
	if _, err := strconv.Atoi(uiPort); err != nil {
		return fmt.Errorf("invalid uiPort %q", uiPort)
	}
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})
	http.HandleFunc("/api/packages", packageAPIHandler)
	http.HandleFunc("/api/databases", databaseAPIHandler)
	http.HandleFunc("/api/entity-definitions", entityDefinitionsAPIHandler)
	http.HandleFunc("/api/localize", localizeAPIHandler)
	http.HandleFunc("/api/core/settings", coreSettingsAPIHandler)
	http.HandleFunc("/api/core/health", coreHealthAPIHandler)
	http.HandleFunc("/api/core/network/probe", coreNetworkProbeAPIHandler)
	http.HandleFunc("/api/core/network/debug", coreNetworkDebugAPIHandler)
	http.HandleFunc("/api/core/seed", coreSeedAPIHandler)
	http.HandleFunc("/api/core/logs", coreLogsAPIHandler)
	http.HandleFunc("/api/core/backup", coreBackupAPIHandler)
	http.HandleFunc("/api/core/restore", coreRestoreAPIHandler)
	http.HandleFunc("/api/core/transfer", coreTransferAPIHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/core", http.StatusTemporaryRedirect)
			return
		}
		http.NotFound(w, r)
	})
	http.HandleFunc("/core", func(w http.ResponseWriter, r *http.Request) {
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "core", "ui", "index.html"))
	})
	http.HandleFunc("/uisdk/components.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "packages", "uisdk", "components.css"))
	})
	http.HandleFunc("/uisdk/runtime/entity-form.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "packages", "uisdk", "runtime", "entity-form.js"))
	})
	http.HandleFunc("/core/entities", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "core", "ui", "entity-editor.html"))
	})
	http.HandleFunc("/core/settings", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "core", "ui", "core-settings.html"))
	})
	http.HandleFunc("/core/", func(w http.ResponseWriter, r *http.Request) {
		root, err := projectRoot()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		trimmed := strings.TrimPrefix(r.URL.Path, "/core/")
		parts := strings.Split(strings.Trim(trimmed, "/"), "/")
		if len(parts) == 2 && parts[0] != "" && parts[1] == "edit" {
			http.ServeFile(w, r, filepath.Join(root, "core", "ui", "packages-manager.html"))
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "core", "ui", trimmed))
	})
	if uiPort != port {
		frontendMux := http.NewServeMux()
		backendTarget := &url.URL{Scheme: "http", Host: net.JoinHostPort(host, port)}
		apiProxy := httputil.NewSingleHostReverseProxy(backendTarget)
		frontendMux.Handle("/api/", apiProxy)
		frontendMux.Handle("/health", apiProxy)
		frontendMux.Handle("/uisdk/", http.StripPrefix("/uisdk/", http.FileServer(http.Dir(filepath.Join(func() string {
			root, _ := projectRoot()
			return filepath.Join(root, "packages", "uisdk")
		}())))))
		frontendMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			root, err := projectRoot()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if r.URL.Path == "/" {
				http.Redirect(w, r, "/core", http.StatusTemporaryRedirect)
				return
			}
			if r.URL.Path == "/core" {
				http.ServeFile(w, r, filepath.Join(root, "core", "ui", "index.html"))
				return
			}
			if r.URL.Path == "/core/entities" {
				http.ServeFile(w, r, filepath.Join(root, "core", "ui", "entity-editor.html"))
				return
			}
			if r.URL.Path == "/core/settings" {
				http.ServeFile(w, r, filepath.Join(root, "core", "ui", "core-settings.html"))
				return
			}
			if strings.HasPrefix(r.URL.Path, "/core/") {
				trimmed := strings.TrimPrefix(r.URL.Path, "/core/")
				parts := strings.Split(strings.Trim(trimmed, "/"), "/")
				if len(parts) == 2 && parts[1] == "edit" {
					http.ServeFile(w, r, filepath.Join(root, "core", "ui", "packages-manager.html"))
					return
				}
				http.ServeFile(w, r, filepath.Join(root, "core", "ui", trimmed))
				return
			}
			http.NotFound(w, r)
		})
		go func() {
			address := net.JoinHostPort(host, uiPort)
			fmt.Printf("REX UI listening on http://%s\n", address)
			if err := http.ListenAndServe(address, frontendMux); err != nil {
				fmt.Fprintln(os.Stderr, "frontend listener:", err)
			}
		}()
	}
	address := net.JoinHostPort(host, port)
	fmt.Printf("REX OSM listening on http://%s\n", address)
	return http.ListenAndServe(address, nil)
}

func buildUISDK() error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	command := exec.Command("npm", "run", "build")
	command.Dir = filepath.Join(root, "packages", "uisdk")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func runCaptured(command *exec.Cmd) (string, error) {
	var output bytes.Buffer
	command.Stdout = &output
	command.Stderr = &output
	err := command.Run()
	return output.String(), err
}

func buildCore() error {
	root, err := projectRoot()
	if err != nil {
		return err
	}
	command := exec.Command("go", "build", "./...")
	command.Dir = filepath.Join(root, "core")
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func buildProject(args []string) error {
	target := "all"
	if len(args) > 0 {
		target = strings.ToLower(args[0])
	}

	switch target {
	case "uisdk", "shell":
		fmt.Println("OSM building UISDK")
		return buildUISDK()
	case "core", "go":
		fmt.Println("OSM building Go core")
		return buildCore()
	case "all", "*":
		fmt.Println("OSM building Go core")
		if err := buildCore(); err != nil {
			return err
		}
		fmt.Println("OSM building UISDK")
		return buildUISDK()
	default:
		return fmt.Errorf("unknown build target %q; use core, uisdk, or all", target)
	}
}

func analyzeXML(root string) ([]compilers.Diagnostic, error) {
	var diagnostics []compilers.Diagnostic
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			name := entry.Name()
			if name == ".git" || name == "node_modules" || name == ".rex" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".xml") {
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			diagnostics = append(diagnostics, compilers.CompileRaw("xml", string(content))...)
		}
		return nil
	})
	return diagnostics, err
}

func analyzeProject(args []string) error {
	root, err := projectRoot()
	if err != nil {
		return err
	}

	target := "all"
	if len(args) > 0 {
		target = strings.ToLower(args[0])
	}

	var diagnostics []compilers.Diagnostic
	if target == "all" || target == "core" || target == "go" {
		goBuild := exec.Command("go", "build", "./...")
		goBuild.Dir = filepath.Join(root, "core")
		goOutput, goErr := runCaptured(goBuild)
		diagnostics = append(diagnostics, compilers.CompileRaw("go", goOutput)...)
		if goErr != nil && goOutput == "" {
			diagnostics = append(diagnostics, compilers.CompileRaw("osm", "OSM analyze: Go build failed")...)
		}

		goVet := exec.Command("go", "vet", "./...")
		goVet.Dir = filepath.Join(root, "core")
		vetOutput, vetErr := runCaptured(goVet)
		diagnostics = append(diagnostics, compilers.CompileRaw("go", vetOutput)...)
		if vetErr != nil && vetOutput == "" {
			diagnostics = append(diagnostics, compilers.CompileRaw("osm", "OSM analyze: go vet failed")...)
		}
	}

	if target == "all" || target == "uisdk" || target == "shell" || target == "typescript" || target == "ts" {
		tsc := exec.Command("npm", "run", "build")
		tsc.Dir = filepath.Join(root, "packages", "uisdk")
		tsOutput, tsErr := runCaptured(tsc)
		diagnostics = append(diagnostics, compilers.CompileRaw("typescript", tsOutput)...)
		if tsErr != nil && tsOutput == "" {
			diagnostics = append(diagnostics, compilers.CompileRaw("typescript", "TypeScript build failed")...)
		}
	}

	if target == "all" || target == "xml" {
		xmlDiagnostics, xmlErr := analyzeXML(root)
		if xmlErr != nil {
			return xmlErr
		}
		diagnostics = append(diagnostics, xmlDiagnostics...)
	}

	if target != "all" && target != "core" && target != "go" &&
		target != "uisdk" && target != "shell" && target != "typescript" &&
		target != "ts" && target != "xml" {
		return fmt.Errorf("unknown analyze target %q; use core, uisdk, xml, or all", target)
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if len(diagnostics) == 0 {
		fmt.Println("No diagnostics found")
		return nil
	}
	return encoder.Encode(diagnostics)
}

func usage() {
	fmt.Println(`OSM package manager

osm run [--host 127.0.0.1] [--port 10000]
osm config [--uiPort 10000] [--corePort 10000]
osm setup
osm update
osm build [core|uisdk|all]
osm analyze [core|uisdk|xml|all]
osm build-uisdk
osm migrate <packageName>
osm rules sync <packageName> [--dry-run]
osm seed shared --package <packageName>
osm create-package <name> [--url <url>] | read-package [name] | update-package <name> [--url <url>] | delete-package <name>
osm create-header <name> [--url <url>] | read-header [name] | update-header <name> [--url <url>] | delete-header <name>
osm create-db <name> --engine <engine> [--host <host>] [--port <port>] [--username <user>] [--password <pass>] [--instant <instance>]
osm read-db [name] | update-db <name> [metadata flags] | delete-db <name>
osm create-app <name> --packageId <packageId> [--iconSrc <url>] [--version <semver>] [--description <text>] [--author <name>] [--entry <path>] [--metadata key=value]
osm read-app [name] | update-app <name> [app fields] | delete-app <name>
osm list-packages | list-headers | list-dbs
osm entity list | read <entity_key> | validate|upsert --definition <path> [--icon-file <svg>]
osm entity transfer <entity_key> <app_key> | link-accrual|link-document <entity_key> --definition <path>
osm entity bindings <entity_key> --columns <actual,column,names>
osm document upsert --definition <path> | read <document_key>
osm list-apps
osm add-git --repo <url> [--link <url>] [--username <user>] [--password <password>]
osm push --commitMessage <message>
osm pull
osm test-db "<dbname>"`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	command := os.Args[1]
	args := os.Args[2:]
	switch command {
	case "-h", "--help", "help", "--version", "version", "verify":
	default:
		if err := initializeEntityRegistry(); err != nil {
			fmt.Fprintln(os.Stderr, "osm: entity registry initialization failed:", err)
			os.Exit(1)
		}
	}
	var err error
	switch command {
	case "run":
		err = runServer(args)
	case "config":
		err = configPorts(args)
	case "build":
		err = buildProject(args)
	case "analyze":
		err = analyzeProject(args)
	case "build-uisdk":
		err = buildUISDK()
	case "migrate":
		if len(args) == 0 {
			err = errors.New("packageName is required")
		} else {
			root, rootErr := projectRoot()
			if rootErr != nil {
				err = rootErr
			} else {
				packageRoot := filepath.Join(root, "packages", args[0])
				applied, migrateErr := engines.RunEntityMigrator(packageRoot)
				if migrateErr != nil {
					err = migrateErr
				} else {
					encoder := json.NewEncoder(os.Stdout)
					encoder.SetIndent("", "  ")
					err = encoder.Encode(applied)
				}
			}
		}
	case "rules":
		if len(args) < 2 || args[0] != "sync" {
			err = errors.New("usage: osm rules sync <packageName> [--dry-run]")
		} else {
			root, rootErr := projectRoot()
			if rootErr != nil {
				err = rootErr
			} else {
				packageRoot := filepath.Join(root, "packages", args[1])
				if _, ok := flagValue(args, "dry-run"); ok {
					results, dryErr := engines.DryRunRuleMigrator(packageRoot)
					if dryErr != nil {
						err = dryErr
					} else {
						encoder := json.NewEncoder(os.Stdout)
						encoder.SetIndent("", "  ")
						err = encoder.Encode(results)
					}
				} else {
					results, syncErr := engines.RunRuleMigrator(packageRoot)
					if syncErr != nil {
						err = syncErr
					} else {
						encoder := json.NewEncoder(os.Stdout)
						encoder.SetIndent("", "  ")
						err = encoder.Encode(results)
					}
				}
			}
		}
	case "seed":
		if len(args) < 3 || args[0] != "shared" || args[1] != "--package" {
			err = errors.New("usage: osm seed shared --package <packageName>")
		} else {
			root, rootErr := projectRoot()
			if rootErr != nil {
				err = rootErr
			} else {
				packageRoot := filepath.Join(root, "packages", args[2])
				counts, seedErr := engines.SeedSharedData(packageRoot)
				if seedErr != nil {
					err = seedErr
				} else {
					encoder := json.NewEncoder(os.Stdout)
					encoder.SetIndent("", "  ")
					err = encoder.Encode(counts)
				}
			}
		}
	case "db":
		dbArgs := append([]string{"create-db"}, args...)
		err = crudDatabase(dbArgs)
	case "setup", "update":
		err = nil
		fmt.Printf("OSM %s completed\n", command)
	case "create-package", "read-package", "update-package", "delete-package":
		err = crudPackage(append([]string{command}, args...))
	case "create-header", "read-header", "update-header", "delete-header":
		err = crudHeader(append([]string{command}, args...))
	case "create-db", "read-db", "update-db", "delete-db":
		err = crudDatabase(append([]string{command}, args...))
	case "create-app", "read-app", "update-app", "delete-app":
		err = crudApplication(append([]string{command}, args...))
	case "entity":
		err = entityCommand(args)
	case "document":
		err = documentCommand(args)
	case "list-packages":
		store, loadErr := loadStore()
		err = loadErr
		if err == nil {
			err = printJSON(store.Packages)
		}
	case "list-headers":
		store, loadErr := loadStore()
		err = loadErr
		if err == nil {
			err = printJSON(store.Headers)
		}
	case "list-dbs":
		store, loadErr := loadStore()
		err = loadErr
		if err == nil {
			err = printJSON(store.Databases)
		}
	case "list-apps":
		store, loadErr := loadStore()
		err = loadErr
		if err == nil {
			err = printJSON(store.Applications)
		}
	case "test-db":
		items := positional(args)
		if len(items) == 0 {
			err = errors.New("database name is required")
		} else {
			err = testDatabase(items[0])
		}
	case "add-git":
		err = gitAddGit(args)
	case "push":
		err = gitPush(args)
	case "pull":
		err = gitPull(args)
	case "-h", "--help", "help":
		usage()
	case "--version", "version", "verify":
		fmt.Println("osm 1.0.0")
	default:
		err = fmt.Errorf("unknown command: %s", command)
	}
	if err != nil {
		var reported entityDiagnosticsPrinted
		if errors.As(err, &reported) {
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "osm:", err)
		os.Exit(1)
	}
}
