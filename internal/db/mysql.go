package db

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"uttc/hackathon/internal/config"
)

func OpenMySQL(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	if cfg.MySQLUser == "" || cfg.MySQLDatabase == "" {
		return nil, fmt.Errorf("MYSQL_USER and MYSQL_DATABASE must be configured")
	}

	driverConfig := mysql.NewConfig()
	driverConfig.User = cfg.MySQLUser
	driverConfig.Passwd = cfg.MySQLPassword
	driverConfig.DBName = cfg.MySQLDatabase
	driverConfig.ParseTime = true
	driverConfig.Loc = time.UTC

	if cfg.MySQLSocket != "" {
		driverConfig.Net = "unix"
		driverConfig.Addr = cfg.MySQLSocket
	} else {
		driverConfig.Net = "tcp"
		driverConfig.Addr = net.JoinHostPort(cfg.MySQLHost, cfg.MySQLPort)
	}

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("open MySQL connection: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping MySQL: %w", err)
	}
	return db, nil
}
