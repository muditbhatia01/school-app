package main

import (
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type UserRow struct {
	ID       int
	Username string
	Role     string
}
type UsersPage struct {
	User    Session
	Users   []UserRow
	Error   string
	Message string
}

func usersHandler(w http.ResponseWriter, r *http.Request, s Session) {
	page := UsersPage{User: s}
	if r.Method == http.MethodPost {
		username := strings.TrimSpace(r.FormValue("username"))
		password := r.FormValue("password")
		role := r.FormValue("role")
		if username == "" || len(password) < 6 || (role != "admin" && role != "staff") {
			page.Error = "Enter a username, password (at least 6 characters), and valid role."
		} else {
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				log.Println(err)
				page.Error = "Could not create user."
			} else {
				_, err = db.Exec("INSERT INTO users(username,password,role) VALUES(?,?,?)", username, string(hash), role)
				if mysqlErrNo(err) == 1062 {
					page.Error = "That username already exists."
				} else if err != nil {
					log.Println(err)
					page.Error = "Could not create user."
				} else {
					page.Message = "User created successfully."
				}
			}
		}
	}
	rows, err := db.Query("SELECT id,username,role FROM users ORDER BY id")
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			log.Println(err)
			http.Error(w, "Server error", 500)
			return
		}
		page.Users = append(page.Users, u)
	}
	tpl.ExecuteTemplate(w, "users.html", page)
}
