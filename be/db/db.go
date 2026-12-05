package db

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

var Database *sql.DB

func dsnFromURL(rawURL string) (string, error) {
	if rawURL == "" {
		return "", fmt.Errorf("MYSQL_URL must be set")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("MYSQL_URL is not a valid URL")
	}
	if u.Scheme != "mysql" || u.Hostname() == "" || u.User == nil || u.User.Username() == "" ||
		u.Path == "" || u.Path == "/" || u.Fragment != "" {
		return "", fmt.Errorf("MYSQL_URL must include a MySQL host, user, password, and database")
	}
	password, _ := u.User.Password()
	if password == "" {
		return "", fmt.Errorf("MYSQL_URL must include a password")
	}

	port := u.Port()
	if port == "" {
		port = "3306"
	}
	cfg := mysql.NewConfig()
	cfg.User = u.User.Username()
	cfg.Passwd = password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(u.Hostname(), port)
	cfg.DBName = strings.TrimPrefix(u.Path, "/")
	cfg.Timeout = 5 * time.Second

	dsn := cfg.FormatDSN()
	if u.RawQuery != "" {
		dsn += "&" + u.RawQuery
	}
	return dsn, nil
}

func InitDB() error {
	dsn, err := dsnFromURL(os.Getenv("MYSQL_URL"))
	if err != nil {
		return err
	}

	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("MYSQL_URL has invalid database options")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return fmt.Errorf("connect to database: %w", err)
	}

	Database = conn
	return nil
}
