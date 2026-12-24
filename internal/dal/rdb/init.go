package rdb

import (
	"fmt"

	"github.com/HeRaNO/xcpc-team-reg/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB

func Init(conf *config.RDBConfig) error {
	if conf == nil {
		return fmt.Errorf("missing RDB configuration")
	}
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable",
		conf.Host, conf.Username, conf.Password, "xcpc_team_reg", conf.Port)
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Single statements are atomic in PostgreSQL. Multi-table writes use Transaction.
		SkipDefaultTransaction: true,
		TranslateError:         true,
		Logger:                 logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return fmt.Errorf("init RDB failed: %w", err)
	}
	db = conn
	return nil
}
