package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Execute the real command tree in isolation so env, Cobra and os.Exit are tested together.
func TestCLILanguages(t *testing.T) {
	if os.Getenv("MINGYUE_TEST_CLI") == "1" {
		os.Args = append([]string{"mingyue"}, os.Args[3:]...)
		main()
		os.Exit(0)
	}
	run := func(lang string, fail bool, args ...string) string {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestCLILanguages$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "MINGYUE_TEST_CLI=1", "MINGYUE_LANG="+lang, "MINGYUE_DEV_ROOT="+t.TempDir())
		out, err := cmd.CombinedOutput()
		if (err != nil) != fail {
			t.Fatalf("%s: %v %s", args, err, out)
		}
		return string(out)
	}
	for _, tc := range []struct {
		lang, match string
		fail        bool
		args        string
	}{
		{"zh-CN", "Available Commands", false, "--lang en --help"},
		{"en", "可用命令", false, "--help --lang=zh-TW"},
		{"zh", "模組", false, "doctor --lang zh_HK.UTF-8"},
		{"zh", "Web listen address", false, "--lang en help install"},
		{"zh", "模块 ID", false, "doctor"},
		{"en", "Agent Hub workspace", false, "doctor"},
		{"en", "AI and automation", false, "feature list"},
		{"en", "Unknown module", true, "feature enable nonexistent"},
		{"en", "Expected 2 arguments", true, "user reset-password"},
		{"en", "Unsupported language", true, "--lang bad doctor"},
		{"zh-TW", "開發模擬", false, "--dev feature enable agents"},
	} {
		out := run(tc.lang, tc.fail, strings.Fields(tc.args)...)
		if !strings.Contains(out, tc.match) {
			t.Errorf("%s: missing %s in %s", tc.args, tc.match, out)
		}
	}
	for _, args := range [][]string{{"doctor", "--json"}, {"version"}} {
		orig := run("zh-CN", false, args...)
		if args[0] == "doctor" && !json.Valid([]byte(orig)) {
			t.Fatalf("invalid JSON: %s", orig)
		}
		for _, lang := range []string{"zh-TW", "en-US"} {
			if run(lang, false, args...) != orig {
				t.Fatalf("%s changed with %s", args, lang)
			}
		}
	}
}
