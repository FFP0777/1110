// migrations/manager.go
package migrations

import (
	"fmt"
	"log"
	"sort"

	"gorm.io/gorm"
)

type Migration struct {
	Version string
	Name    string
	Up      func(*gorm.DB) error
	Down    func(*gorm.DB) error
}

type MigrationManager struct {
	db         *gorm.DB
	migrations []Migration
}

func NewMigrationManager(db *gorm.DB) *MigrationManager {
	return &MigrationManager{
		db:         db,
		migrations: GetAllMigrations(), // 從 registry 載入所有已註冊的 migrations
	}
}

func (m *MigrationManager) Register(migration Migration) {
	m.migrations = append(m.migrations, migration)
}

func (m *MigrationManager) Up() error {
	if err := m.ensureMigrationTable(); err != nil {
		return err
	}

	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})

	for _, migration := range m.migrations {
		applied, err := m.isApplied(migration.Version)
		if err != nil {
			return err
		}

		if applied {
			log.Printf("Migration %s already applied, skipping", migration.Version)
			continue
		}

		log.Printf("Running migration %s: %s", migration.Version, migration.Name)
		if err := migration.Up(m.db); err != nil {
			return fmt.Errorf("migration %s failed: %w", migration.Version, err)
		}

		if err := m.recordMigration(migration.Version, migration.Name); err != nil {
			return err
		}

		log.Printf("Migration %s completed successfully", migration.Version)
	}

	return nil
}

func (m *MigrationManager) Down() error {
	if err := m.ensureMigrationTable(); err != nil {
		return err
	}

	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version > m.migrations[j].Version
	})

	for _, migration := range m.migrations {
		applied, err := m.isApplied(migration.Version)
		if err != nil {
			return err
		}

		if !applied {
			log.Printf("Migration %s not applied, skipping", migration.Version)
			continue
		}

		log.Printf("Reverting migration %s: %s", migration.Version, migration.Name)
		if err := migration.Down(m.db); err != nil {
			return fmt.Errorf("migration %s rollback failed: %w", migration.Version, err)
		}

		if err := m.removeMigration(migration.Version); err != nil {
			return err
		}

		log.Printf("Migration %s reverted successfully", migration.Version)
	}

	return nil
}

// Reset 重置所有 migrations（危險操作！）
func (m *MigrationManager) Reset() error {
	log.Println("⚠️  WARNING: Resetting all migrations will delete all data!")

	// 執行所有 Down migrations
	if err := m.Down(); err != nil {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}

	// 刪除 migrations 表
	if err := m.db.Exec("DROP TABLE IF EXISTS migrations").Error; err != nil {
		return fmt.Errorf("failed to drop migrations table: %w", err)
	}

	log.Println("✓ All migrations have been reset")
	return nil
}

// Status 顯示 migration 狀態
func (m *MigrationManager) Status() error {
	if err := m.ensureMigrationTable(); err != nil {
		return err
	}

	type MigrationRecord struct {
		Version   string
		Name      string
		AppliedAt string
	}

	var records []MigrationRecord
	err := m.db.Raw("SELECT version, name, applied_at FROM migrations ORDER BY version").Scan(&records).Error

	if err != nil {
		return fmt.Errorf("failed to query migrations: %w", err)
	}

	if len(records) == 0 {
		log.Println("No migrations have been applied yet.")
		return nil
	}

	log.Println("\n✓ Applied Migrations:")
	log.Println("=====================================================================")
	for _, record := range records {
		log.Printf("  %-8s | %-40s | %s", record.Version, record.Name, record.AppliedAt)
	}
	log.Printf("\n✓ Total: %d migration(s) applied\n", len(records))

	return nil
}

func (m *MigrationManager) ensureMigrationTable() error {
	return m.db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			version VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`).Error
}

func (m *MigrationManager) isApplied(version string) (bool, error) {
	var count int64
	err := m.db.Raw("SELECT COUNT(*) FROM migrations WHERE version = ?", version).Scan(&count).Error
	return count > 0, err
}

func (m *MigrationManager) recordMigration(version, name string) error {
	return m.db.Exec("INSERT INTO migrations (version, name) VALUES (?, ?)", version, name).Error
}

func (m *MigrationManager) removeMigration(version string) error {
	return m.db.Exec("DELETE FROM migrations WHERE version = ?", version).Error
}
