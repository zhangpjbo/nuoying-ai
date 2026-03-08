package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"nuoying-ai/backend/internal/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var (
	mu sync.RWMutex
	db *sql.DB
)

func Init(cfg config.DatabaseConfig) {
	if !strings.EqualFold(strings.TrimSpace(cfg.Driver), "postgres") && !strings.EqualFold(strings.TrimSpace(cfg.Driver), "pgx") {
		log.Printf("persistence: unsupported database driver %q, fallback to memory", cfg.Driver)
		return
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		strings.TrimSpace(cfg.Host),
		strings.TrimSpace(cfg.Port),
		strings.TrimSpace(cfg.User),
		cfg.Password,
		strings.TrimSpace(cfg.Name),
		strings.TrimSpace(cfg.SSLMode),
	)

	opened, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Printf("persistence: open postgres failed, fallback to memory: %v", err)
		return
	}
	opened.SetMaxOpenConns(10)
	opened.SetMaxIdleConns(5)
	opened.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := opened.PingContext(ctx); err != nil {
		_ = opened.Close()
		log.Printf("persistence: ping postgres failed, fallback to memory: %v", err)
		return
	}

	if err := runMigrations(opened); err != nil {
		_ = opened.Close()
		log.Printf("persistence: run migrations failed, fallback to memory: %v", err)
		return
	}

	mu.Lock()
	if db != nil {
		_ = db.Close()
	}
	db = opened
	mu.Unlock()

	log.Printf("persistence: postgres connected and migrations applied")
}

func DB() *sql.DB {
	mu.RLock()
	defer mu.RUnlock()
	return db
}

func Enabled() bool {
	return DB() != nil
}

func EnsureUser(userID int64) error {
	if userID <= 0 {
		return nil
	}
	database := DB()
	if database == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userNo := fmt.Sprintf("U%010d", userID)
	if _, err := database.ExecContext(ctx, `
		INSERT INTO users (id, user_no, status, register_source)
		VALUES ($1, $2, 'active', 'demo')
		ON CONFLICT (id) DO UPDATE SET updated_at = NOW()
	`, userID, userNo); err != nil {
		return err
	}

	_, err := database.ExecContext(ctx, `
		INSERT INTO user_profiles (user_id, nickname)
		VALUES ($1, $2)
		ON CONFLICT (user_id) DO NOTHING
	`, userID, fmt.Sprintf("用户%04d", userID%10000))
	return err
}

func runMigrations(database *sql.DB) error {
	dir, ok := resolveMigrationDir()
	if !ok {
		return fmt.Errorf("migration dir not found")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
			continue
		}
		files = append(files, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(files)
	for _, file := range files {
		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		statement := strings.TrimSpace(string(sqlBytes))
		if statement == "" {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_, err = database.ExecContext(ctx, statement)
		cancel()
		if err != nil {
			return fmt.Errorf("apply migration %s: %w", filepath.Base(file), err)
		}
	}
	return nil
}

func resolveMigrationDir() (string, bool) {
	candidates := []string{
		"backend/migrations",
		"migrations",
		"../backend/migrations",
	}
	for _, candidate := range candidates {
		resolved, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		info, err := os.Stat(resolved)
		if err != nil || !info.IsDir() {
			continue
		}
		return resolved, true
	}
	return "", false
}
