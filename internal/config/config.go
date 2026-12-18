package config

import (
	"os"
	"path/filepath"
	"runtime"
)

// Version information injected via -ldflags at build time.
var (
	Version   = "3.0.0-dev"
	Commit    = "local"
	BuildTime = "unknown"
)

// Paths centralizes all filesystem locations used by mingyue server, helper, and CLI.
type Paths struct {
	DataDir      string `json:"data_dir"`
	DBPath       string `json:"db_path"`
	ConfigDir    string `json:"config_dir"`
	FeaturesFile string `json:"features_file"`
	HelperSocket string `json:"helper_socket"`
	AuditLogPath string `json:"audit_log_path"`
}

// ResolvePaths determines runtime paths from explicit overrides, environment variables,
// or OS-appropriate defaults (FHS paths on Linux, local .mingyue-dev on Windows/dev).
func ResolvePaths(devMode bool, dataDirOverride, featuresOverride, socketOverride string) Paths {
	isLinuxProd := runtime.GOOS == "linux" && !devMode

	var baseData, configDir, helperSock, auditLog string
	if isLinuxProd {
		baseData = envOrDefault("MINGYUE_DATA_DIR", "/var/lib/mingyue")
		configDir = envOrDefault("MINGYUE_CONFIG_DIR", "/etc/mingyue")
		helperSock = envOrDefault("MINGYUE_HELPER_SOCKET", "/run/mingyue/helper.sock")
		auditLog = envOrDefault("MINGYUE_AUDIT_LOG", "/var/log/mingyue/privileged-audit.log")
	} else {
		devRoot := envOrDefault("MINGYUE_DEV_ROOT", ".mingyue-dev")
		baseData = envOrDefault("MINGYUE_DATA_DIR", filepath.Join(devRoot, "data"))
		configDir = envOrDefault("MINGYUE_CONFIG_DIR", filepath.Join(devRoot, "etc"))
		helperSock = envOrDefault("MINGYUE_HELPER_SOCKET", filepath.Join(devRoot, "run", "helper.sock"))
		auditLog = envOrDefault("MINGYUE_AUDIT_LOG", filepath.Join(devRoot, "log", "privileged-audit.log"))
	}

	if dataDirOverride != "" {
		baseData = dataDirOverride
	}
	featuresFile := envOrDefault("MINGYUE_FEATURES_FILE", filepath.Join(configDir, "features.json"))
	if featuresOverride != "" {
		featuresFile = featuresOverride
	}
	if socketOverride != "" {
		helperSock = socketOverride
	}

	return Paths{
		DataDir:      baseData,
		DBPath:       filepath.Join(baseData, "mingyue.db"),
		ConfigDir:    configDir,
		FeaturesFile: featuresFile,
		HelperSocket: helperSock,
		AuditLogPath: auditLog,
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
