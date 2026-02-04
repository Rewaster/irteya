package postgres

import (
	"context"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB wraps *gorm.DB for repository use. Schema is created via AutoMigrate.
type DB struct {
	Gorm *gorm.DB
}

// NewDB creates a new DB from a connection string and runs AutoMigrate for all models.
func NewDB(ctx context.Context, connString string) (*DB, error) {
	dialector := postgres.Open(connString)
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open gorm: %w", err)
	}
	db := &DB{Gorm: gormDB}
	if err := db.migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

func (db *DB) migrate(ctx context.Context) error {
	return db.Gorm.WithContext(ctx).AutoMigrate(
		&UserModel{},
		&ProductModel{},
		&OrderModel{},
		&OrderItemModel{},
	)
}

// Close closes the underlying sql.DB connection pool.
func (db *DB) Close() error {
	sqlDB, err := db.Gorm.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
