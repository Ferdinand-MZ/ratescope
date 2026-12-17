package config

import (
	"bufio"
	"os"
	"strings"
)

type Config struct {
	Port         string
	DatabaseURL  string
	CookieSecure bool
	AutoMigrate  bool
	AutoSeed     bool
}

func Load() Config {
	loadDotEnv(".env")

	cfg := Config{
		Port:         getEnv("PORT", "8080"),
		DatabaseURL:  getEnv("DATABASE_URL", "postgres://spk_user:spk_password@localhost:5432/spk_deposito?sslmode=disable"),
		CookieSecure: strings.EqualFold(getEnv("COOKIE_SECURE", "false"), "true"),
		AutoMigrate:  !strings.EqualFold(getEnv("AUTO_MIGRATE", "true"), "false"),
		AutoSeed:     !strings.EqualFold(getEnv("AUTO_SEED", "true"), "false"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		k := strings.TrimSpace(line[:idx])
		v := strings.TrimSpace(line[idx+1:])
		v = strings.Trim(v, `"'`)
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}
