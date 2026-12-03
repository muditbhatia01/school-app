// Run once from the project root: go run ./cmd/seedadmin
package main

import (
	"database/sql"
	"fmt"
	"log"

	mysql "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	dsn := "root:@tcp(127.0.0.1:3306)/db_school?charset=utf8mb4&parseTime=True"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users(username,password,role) VALUES(?,?,?)", "admin", string(hash), "admin")
	if err != nil {
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			fmt.Println("The admin account already exists. Nothing to do.")
			return
		}
		log.Fatal(err)
	}
	fmt.Println("Admin created. Username: admin | Password: admin123. Change it after first login.")
}
