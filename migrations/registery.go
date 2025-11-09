// migrations/registry.go
package migrations

var registeredMigrations []Migration

// RegisterMigration registers a migration to be run
func RegisterMigration(m Migration) {
	registeredMigrations = append(registeredMigrations, m)
}

// GetAllMigrations returns all registered migrations
func GetAllMigrations() []Migration {
	return registeredMigrations
}
