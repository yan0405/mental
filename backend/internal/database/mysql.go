package database

import (
	"database/sql"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"languo/backend/internal/config"
)

func ConnectMySQL(cfg config.MySQLConfig, logger *zap.Logger) (*gorm.DB, error) {
	if !cfg.Enabled {
		logger.Info("mysql disabled, using mock store")
		return nil, nil
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	configureSQLPool(sqlDB, cfg)
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	logger.Info("mysql connected", zap.String("database", cfg.Database))
	return db, nil
}

func configureSQLPool(db *sql.DB, cfg config.MySQLConfig) {
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Hour)
}
