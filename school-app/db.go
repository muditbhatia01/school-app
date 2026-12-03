package main

import (
	"database/sql"
	"errors"
	"log"
	"os"

	mysql "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func connectDB() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=True"
	}
	var err error
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("open database: ", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("connect to MySQL: ", err)
	}
}

func mysqlErrNo(err error) uint16 {
	var me *mysql.MySQLError
	if errors.As(err, &me) {
		return me.Number
	}
	return 0
}
