// Package cli translates human-readable terminal messages only. API objects,
// command names, identifiers and machine-readable output keep their wire format.
package cli

import (
	"errors"
	"os"
	"strings"
)

type Language string

const (
	Simplified  Language = "zh-CN"
	Traditional Language = "zh-TW"
	English     Language = "en-US"
)

// Output is set by the CLI at startup, before running any command or goroutine.
// Library users and tests default to the original Simplified Chinese text.
var Output Language

func normalize(value string) Language {
	value, _, _ = strings.Cut(strings.TrimSpace(value), ".")
	value, _, _ = strings.Cut(value, "@")
	value = strings.ToLower(strings.ReplaceAll(value, "_", "-"))
	switch {
	case value == "en", strings.HasPrefix(value, "en-"):
		return English
	case value == "zh-tw", value == "zh-hk", value == "zh-mo", strings.HasPrefix(value, "zh-hant"):
		return Traditional
	case value == "zh", value == "zh-cn", value == "zh-sg", strings.HasPrefix(value, "zh-hans"):
		return Simplified
	}
	return ""
}

func Detect() Language {
	for _, key := range []string{"MINGYUE_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); v != "" {
			if lang := normalize(v); lang != "" {
				return lang
			}
			break
		}
	}
	return Simplified
}

func (l Language) String() string { return string(l) }
func (Language) Type() string     { return "locale" }
func (l *Language) Set(value string) error {
	next := normalize(value)
	if next == "" {
		return errors.New(T("语言无效，请使用 zh-CN、zh-TW 或 en-US"))
	}
	*l = next
	return nil
}

func T(source string) string {
	if m, ok := messages[source]; ok {
		switch Output {
		case English:
			return m.english
		case Traditional:
			return m.traditional
		}
	}
	return source
}
