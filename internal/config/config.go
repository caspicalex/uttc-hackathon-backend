package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddress    string
	FrontendOrigin string
	MySQLUser      string
	MySQLPassword  string
	MySQLHost      string
	MySQLPort      string
	MySQLSocket    string
	MySQLDatabase  string
}

func Load() Config {
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		httpPort := os.Getenv("PORT")
		if httpPort == "" {
			httpPort = "8080"
		}
		address = ":" + httpPort
	}

	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		fmt.Println("FRONTEND_ORIGIN is not configured, defaulting to http://localhost:5173")
		origin = "http://localhost:5173"
	}

	socket := os.Getenv("MYSQL_SOCKET")
	host := os.Getenv("MYSQL_HOST")
	if socket == "" && host == "" {
		fmt.Println("MYSQL_SOCKET and MYSQL_HOST are not configured, defaulting to MYSQL_HOST=127.0.0.1")
		host = "127.0.0.1"
	}

	mysqlPort := os.Getenv("MYSQL_PORT")
	if mysqlPort == "" {
		fmt.Println("MYSQL_PORT is not configured, defaulting to 3306")
		mysqlPort = "3306"
	}

	return Config{
		HTTPAddress:    address,
		FrontendOrigin: origin,
		MySQLUser:      os.Getenv("MYSQL_USER"),
		MySQLPassword:  os.Getenv("MYSQL_PWD"),
		MySQLHost:      host,
		MySQLPort:      mysqlPort,
		MySQLSocket:    socket,
		MySQLDatabase:  os.Getenv("MYSQL_DATABASE"),
	}
}
