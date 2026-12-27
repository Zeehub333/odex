package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type LocalizationBundle struct {
	Lang     string              `json:"lang"`
	Dir      string              `json:"dir"`
	Package  string              `json:"package,omitempty"`
	Headers  map[string]string   `json:"headers"`
	Messages map[string]string   `json:"messages"`
	Plurals  map[string][]string `json:"plurals"`
}

type pmCatalog struct {
	Headers  map[string]string
	Messages map[string]string
	Plurals  map[string][]string
}

var validLangCode = regexp.MustCompile(`^[a-z]{2,8}(?:-[A-Za-z0-9]{2,8})?$`)
var validPkgCode = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
var msgstrIndexPattern = regexp.MustCompile(`^msgstr\[(\d+)\]\s+"(.*)"$`)

func directionForLang(lang string) string {
	base := strings.ToLower(strings.SplitN(lang, "-", 2)[0])
	switch base {
	case "ar", "he", "fa", "ur":
		return "rtl"
	default:
		return "ltr"
	}
}

func normalizeLang(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "ar"
	}
	base := strings.ToLower(strings.SplitN(strings.SplitN(trimmed, ",", 2)[0], ";", 2)[0])
	base = strings.SplitN(base, "-", 2)[0]
	if !validLangCode.MatchString(base) {
		return "ar"
	}
	return base
}

func unescapePO(s string) string {
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\t`, "\t")
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

func unquotePO(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return unescapePO(s[1 : len(s)-1])
	}
	return ""
}

func pmKey(msgctxt, msgid string) string {
	if msgctxt != "" {
		return msgctxt + "\u0004" + msgid
	}
	return msgid
}

func parsePMFile(path string) (pmCatalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return pmCatalog{}, err
	}
	cat := pmCatalog{
		Headers:  make(map[string]string),
		Messages: make(map[string]string),
		Plurals:  make(map[string][]string),
	}

	var msgctxt, msgid, msgidPlural, msgstr string
	var pluralForms []string
	activeField := ""
	activePluralIdx := -1
	hasEntry := false

	flush := func() {
		if !hasEntry {
			return
		}
		if msgid == "" && msgctxt == "" {
			for _, hLine := range strings.Split(msgstr, "\n") {
				if idx := strings.IndexByte(hLine, ':'); idx > 0 {
					k := strings.TrimSpace(hLine[:idx])
					v := strings.TrimSpace(hLine[idx+1:])
					if k != "" {
						cat.Headers[k] = v
					}
				}
			}
		} else if msgid != "" {
			key := pmKey(msgctxt, msgid)
			if len(pluralForms) > 0 {
				cat.Plurals[key] = append([]string(nil), pluralForms...)
			} else if msgstr != "" {
				cat.Messages[key] = msgstr
			}
		}
		msgctxt, msgid, msgidPlural, msgstr = "", "", "", ""
		pluralForms = nil
		activeField = ""
		activePluralIdx = -1
		hasEntry = false
	}

	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "msgctxt ") {
			if activeField == "msgstr" || activeField == "msgstr_plural" {
				flush()
			}
			hasEntry = true
			activeField = "msgctxt"
			msgctxt = unquotePO(strings.TrimPrefix(line, "msgctxt "))
			continue
		}
		if strings.HasPrefix(line, "msgid_plural ") {
			hasEntry = true
			activeField = "msgid_plural"
			msgidPlural = unquotePO(strings.TrimPrefix(line, "msgid_plural "))
			continue
		}
		if strings.HasPrefix(line, "msgid ") {
			if activeField == "msgstr" || activeField == "msgstr_plural" {
				flush()
			}
			hasEntry = true
			activeField = "msgid"
			msgid = unquotePO(strings.TrimPrefix(line, "msgid "))
			continue
		}
		if m := msgstrIndexPattern.FindStringSubmatch(line); m != nil {
			hasEntry = true
			activeField = "msgstr_plural"
			idx, _ := strconv.Atoi(m[1])
			for len(pluralForms) <= idx {
				pluralForms = append(pluralForms, "")
			}
			pluralForms[idx] = unescapePO(m[2])
			activePluralIdx = idx
			continue
		}
		if strings.HasPrefix(line, "msgstr ") {
			hasEntry = true
			activeField = "msgstr"
			msgstr = unquotePO(strings.TrimPrefix(line, "msgstr "))
			continue
		}
		if strings.HasPrefix(line, `"`) && strings.HasSuffix(line, `"`) {
			chunk := unquotePO(line)
			switch activeField {
			case "msgctxt":
				msgctxt += chunk
			case "msgid":
				msgid += chunk
			case "msgid_plural":
				msgidPlural += chunk
			case "msgstr":
				msgstr += chunk
			case "msgstr_plural":
				if activePluralIdx >= 0 && activePluralIdx < len(pluralForms) {
					pluralForms[activePluralIdx] += chunk
				}
			}
		}
	}
	flush()
	_ = msgidPlural
	return cat, nil
}

func mergeCatalog(dst *LocalizationBundle, src pmCatalog) {
	for k, v := range src.Headers {
		dst.Headers[k] = v
	}
	for k, v := range src.Messages {
		dst.Messages[k] = v
	}
	for k, v := range src.Plurals {
		dst.Plurals[k] = v
	}
}

func loadMergedLocalization(root, lang, pkg string) LocalizationBundle {
	normLang := normalizeLang(lang)
	bundle := LocalizationBundle{
		Lang:     normLang,
		Dir:      directionForLang(normLang),
		Package:  pkg,
		Headers:  make(map[string]string),
		Messages: make(map[string]string),
		Plurals:  make(map[string][]string),
	}

	corePM := filepath.Join(root, "core", "localize", normLang+".pm")
	if parsed, err := parsePMFile(corePM); err == nil {
		mergeCatalog(&bundle, parsed)
	} else if normLang != "ar" {
		if fallback, fbErr := parsePMFile(filepath.Join(root, "core", "localize", "ar.pm")); fbErr == nil {
			mergeCatalog(&bundle, fallback)
		}
	}

	if pkg != "" && validPkgCode.MatchString(pkg) {
		pkgPM := filepath.Join(root, "packages", pkg, "localize", normLang+".pm")
		if parsed, err := parsePMFile(pkgPM); err == nil {
			mergeCatalog(&bundle, parsed)
		}
	}

	if dirHeader := strings.ToLower(strings.TrimSpace(bundle.Headers["Direction"])); dirHeader == "rtl" || dirHeader == "ltr" {
		bundle.Dir = dirHeader
	}
	return bundle
}

func localizeAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	root, err := projectRoot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = r.Header.Get("Accept-Language")
	}
	pkg := strings.TrimSpace(r.URL.Query().Get("pkg"))
	bundle := loadMergedLocalization(root, lang, pkg)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(bundle)
}
