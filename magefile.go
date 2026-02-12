//go:build mage

package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const defaultMigrationsDir = "migrations"

func loadEnvFromFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			key := strings.TrimSpace(line[:i])
			val := strings.TrimSpace(line[i+1:])
			if key != "" && os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func getDBURL() string {
	if u := os.Getenv("DB_URL"); u != "" {
		return u
	}
	loadEnvFromFile(filepath.Join(mustGetwd(), ".env"))
	sslMode := "disable"
	if s := os.Getenv("db_use_ssl"); s == "true" || s == "required" {
		sslMode = "require"
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		firstNonEmpty(os.Getenv("db_user"), "postgres"),
		os.Getenv("db_password"),
		firstNonEmpty(os.Getenv("db_host"), "localhost"),
		firstNonEmpty(os.Getenv("db_port"), "5432"),
		firstNonEmpty(os.Getenv("db_name"), "auth-service"),
		sslMode,
	)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func getMigrationsDir() string {
	loadEnvFromFile(filepath.Join(mustGetwd(), ".env"))
	if d := os.Getenv("migrations_dir"); d != "" {
		return d
	}
	return defaultMigrationsDir
}

func migrateCmd(args ...string) error {
	cmd := exec.Command("migrate", append([]string{"-path", getMigrationsDir(), "-database", getDBURL()}, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = mustGetwd()
	return cmd.Run()
}

func mustGetwd() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	// Run from module root (where magefile.go lives)
	moduleRoot, err := findModuleRoot(wd)
	if err != nil {
		return wd
	}
	return moduleRoot
}

func findModuleRoot(dir string) (string, error) {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("go.mod not found")
}

// MigrateCreate creates a new migration. Set MIGRATION_NAME env. Example: MIGRATION_NAME=create_users_table mage migrateCreate
func MigrateCreate() error {
	name := os.Getenv("MIGRATION_NAME")
	if name == "" {
		return fmt.Errorf("MIGRATION_NAME is required. Example: MIGRATION_NAME=create_users_table mage migrateCreate")
	}
	cmd := exec.Command("migrate", "create", "-ext", "sql", "-dir", getMigrationsDir(), "-seq", name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = mustGetwd()
	return cmd.Run()
}

// MigrateUp runs all pending migrations up
func MigrateUp() error {
	return migrateCmd("up")
}

// MigrateDown rolls back the last migration
func MigrateDown() error {
	return migrateCmd("down", "1")
}

// MigrateDownN rolls back N migrations. Set MIGRATE_N env. Example: MIGRATE_N=3 mage migrateDownN
func MigrateDownN() error {
	n := os.Getenv("MIGRATE_N")
	if n == "" {
		n = "1"
	}
	return migrateCmd("down", n)
}

// MigrateVersion prints the current migration version
func MigrateVersion() error {
	return migrateCmd("version")
}

// MigrateForce sets the migration version (e.g. after fixing dirty state). Set MIGRATE_VERSION env. Example: MIGRATE_VERSION=1 mage migrateForce
func MigrateForce() error {
	version := os.Getenv("MIGRATE_VERSION")
	if version == "" {
		return fmt.Errorf("MIGRATE_VERSION is required. Example: MIGRATE_VERSION=1 mage migrateForce")
	}
	return migrateCmd("force", version)
}

// Run runs the application normally (no watch). Loads .env from module root.
func Run() error {
	root := mustGetwd()
	loadEnvFromFile(filepath.Join(root, ".env"))
	cmd := exec.Command("go", "run", "./cmd/")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = root
	return cmd.Run()
}

// Dev runs the application with hot reload via Air. Requires air on PATH (go install github.com/air-verse/air@latest).
// Loads .env from module root so the restarted process gets the same env.
func Dev() error {
	root := mustGetwd()
	loadEnvFromFile(filepath.Join(root, ".env"))
	cmd := exec.Command("air", "-c", ".air.toml")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = root
	return cmd.Run()
}
