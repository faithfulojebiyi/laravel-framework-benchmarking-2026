package database

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

// MySQLDSN adapts Cloud's connection URL to the format required by go-sql-driver.
func MySQLDSN(connectionURL string) (string, error) {
	u, err := url.Parse(connectionURL)
	if err != nil || u.Scheme != "mysql" || u.User == nil || u.Hostname() == "" ||
		strings.TrimPrefix(u.Path, "/") == "" || u.Fragment != "" {
		return "", errors.New("DATABASE_URL must be a MySQL connection URL with a database name")
	}

	config := mysql.NewConfig()
	config.User = u.User.Username()
	config.Passwd, _ = u.User.Password()
	config.Net = "tcp"
	port := u.Port()
	if port == "" {
		port = "3306"
	}
	config.Addr = net.JoinHostPort(u.Hostname(), port)
	config.DBName = strings.TrimPrefix(u.Path, "/")

	// Preserve driver options such as tls=true supplied in the connection URL.
	config, err = mysql.ParseDSN(config.FormatDSN() + "?" + u.RawQuery)
	if err != nil {
		return "", errors.New("invalid MySQL connection options in DATABASE_URL")
	}
	config.ParseTime = true
	// Send parameterized queries in one round trip instead of prepare, execute
	// and close. Safe with the utf8mb4 connection charset used here.
	config.InterpolateParams = true
	config.Loc = time.UTC
	config.Timeout = 5 * time.Second
	config.ReadTimeout = 5 * time.Second
	config.WriteTimeout = 5 * time.Second
	if config.Params == nil {
		config.Params = make(map[string]string)
	}
	config.Params["time_zone"] = "'+00:00'"
	return config.FormatDSN(), nil
}
