package config

import "os"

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
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		address = ":" + port
	}

	origin := os.Getenv("FRONTEND_ORIGIN")
	if origin == "" {
		origin = "http://localhost:5173"
	}

	host := os.Getenv("MYSQL_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	port := os.Getenv("MYSQL_PORT")
	if port == "" {
		port = "3306"
	}

	return Config{
		HTTPAddress: address, FrontendOrigin: origin,
		MySQLUser: os.Getenv("MYSQL_USER"), MySQLPassword: os.Getenv("MYSQL_PASSWORD"),
		MySQLHost: host, MySQLPort: port, MySQLSocket: os.Getenv("MYSQL_SOCKET"),
		MySQLDatabase: os.Getenv("MYSQL_DATABASE"),
	}
}
