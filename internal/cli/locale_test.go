package cli

import (
	"regexp"
	"slices"
	"testing"
)

func TestLanguagePrecedence(t *testing.T) {
	for _, tc := range []struct {
		app, all, messages, lang string
		want                     Language
	}{
		{"", "", "", "en_GB.UTF-8", English},
		{"", "", "zh_HK.UTF-8", "en", Traditional},
		{"", "zh_Hans_CN", "en", "zh-TW", Simplified},
		{"zh-Hant-TW", "en", "zh", "zh", Traditional},
		{"", "C.UTF-8", "", "en", Simplified},
		{"", "", "", "fr_FR", Simplified},
	} {
		t.Setenv("MINGYUE_LANG", tc.app)
		t.Setenv("LC_ALL", tc.all)
		t.Setenv("LC_MESSAGES", tc.messages)
		t.Setenv("LANG", tc.lang)
		lang := Detect()
		if lang != tc.want {
			t.Errorf("%+v: got %v", tc, lang)
		}
		if err := lang.Set("en-US"); err != nil || lang != English {
			t.Fatal(lang, err)
		}
		if err := lang.Set("it"); err == nil || lang != English {
			t.Fatal("invalid override")
		}
	}
}

func TestMessageFormats(t *testing.T) {
	verbs := regexp.MustCompile(`%[a-zA-Z]`)
	for src, msg := range messages {
		for _, val := range []string{msg.traditional, msg.english} {
			if val == "" || !slices.Equal(verbs.FindAllString(src, -1), verbs.FindAllString(val, -1)) {
				t.Errorf("mismatched translation %q -> %q", src, val)
			}
		}
	}
}
