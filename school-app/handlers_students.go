package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func indexHandler(w http.ResponseWriter, r *http.Request, s Session) {
	rows, err := db.Query(`SELECT s.id, s.nim, s.name, s.major_id, m.name
		FROM students s JOIN majors m ON s.major_id=m.id ORDER BY s.id`)
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	defer rows.Close()
	var students []StudentRow
	for rows.Next() {
		var x StudentRow
		if err := rows.Scan(&x.ID, &x.NIM, &x.Name, &x.MajorID, &x.Major); err != nil {
			log.Println(err)
			http.Error(w, "Server error", 500)
			return
		}
		students = append(students, x)
	}
	if err := rows.Err(); err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	tpl.ExecuteTemplate(w, "index.html", IndexPage{User: s, Students: students})
}

func listMajors() ([]Major, error) {
	rows, err := db.Query("SELECT id, name FROM majors ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Major
	for rows.Next() {
		var m Major
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
func studentFromForm(r *http.Request) StudentForm {
	id, _ := strconv.Atoi(r.FormValue("major_id"))
	return StudentForm{NIM: strings.TrimSpace(r.FormValue("nim")), Name: strings.TrimSpace(r.FormValue("name")), MajorID: id}
}
func validateStudent(f StudentForm) string {
	switch {
	case !isDigits(f.NIM):
		return "NIM must be a valid number!"
	case f.Name == "":
		return "Name is required."
	case f.MajorID == 0:
		return "Please choose a major."
	}
	return ""
}
func saveError(err error) string {
	if mysqlErrNo(err) == 1452 {
		return "That major does not exist."
	}
	if mysqlErrNo(err) == 1062 {
		return "That NIM already exists."
	}
	log.Println(err)
	return "Could not save the student."
}
func createHandler(w http.ResponseWriter, r *http.Request, s Session) {
	majors, err := listMajors()
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	page := FormPage{User: s, Majors: majors}
	if r.Method == http.MethodPost {
		page.Student = studentFromForm(r)
		page.Error = validateStudent(page.Student)
		if page.Error == "" {
			_, err = db.Exec("INSERT INTO students (nim,name,major_id) VALUES (?,?,?)", page.Student.NIM, page.Student.Name, page.Student.MajorID)
			if err == nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			page.Error = saveError(err)
		}
	}
	tpl.ExecuteTemplate(w, "create.html", page)
}
func editHandler(w http.ResponseWriter, r *http.Request, s Session) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	var current StudentForm
	err := db.QueryRow("SELECT id,nim,name,major_id FROM students WHERE id=?", id).Scan(&current.ID, &current.NIM, &current.Name, &current.MajorID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Student not found.", 404)
		return
	}
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	majors, err := listMajors()
	if err != nil {
		log.Println(err)
		http.Error(w, "Server error", 500)
		return
	}
	page := FormPage{User: s, Student: current, Majors: majors}
	if r.Method == http.MethodPost {
		page.Student = studentFromForm(r)
		page.Student.ID = id
		page.Error = validateStudent(page.Student)
		if page.Error == "" {
			_, err = db.Exec("UPDATE students SET nim=?,name=?,major_id=? WHERE id=?", page.Student.NIM, page.Student.Name, page.Student.MajorID, id)
			if err == nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			page.Error = saveError(err)
		}
	}
	tpl.ExecuteTemplate(w, "edit.html", page)
}
func deleteHandler(w http.ResponseWriter, r *http.Request, s Session) {
	id, _ := strconv.Atoi(r.PostFormValue("id"))
	if _, err := db.Exec("DELETE FROM students WHERE id=?", id); err != nil {
		log.Println(err)
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
