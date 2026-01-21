package database

import (
	"database/sql"
	"fmt"
	"os"
	"sync"

	_ "github.com/go-sql-driver/mysql"
)

var (
	db   *sql.DB
	once sync.Once
)

func ConnectDB() *sql.DB {
	once.Do(func() {
		host := os.Getenv("DB_HOST")
		port := os.Getenv("DB_PORT")
		user := os.Getenv("DB_USER")
		pass := os.Getenv("DB_PASS")
		name := os.Getenv("DB_NAME")

		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?parseTime=true",
			user, pass, host, port, name,
		)

		conn, err := sql.Open("mysql", dsn)
		if err != nil {
			panic(err)
		}

		if err := conn.Ping(); err != nil {
			panic(err)
		}

		db = conn
	})

	return db
}
