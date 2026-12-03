package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "Request body is too large.")
			return false
		}
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "Request body must contain one JSON value.")
		return false
	}
	return true
}

type MeJSON struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	CSRFToken string `json:"csrf_token"`
}

func meOf(s Session) MeJSON { return MeJSON{s.UserID, s.Username, s.Role, s.CSRF} }

func apiRequireLogin(next protectedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := currentSession(r)
		if !ok {
			writeError(w, 401, "Login required.")
			return
		}
		if !csrfOK(r, s) {
			writeError(w, 403, "Invalid or missing CSRF token.")
			return
		}
		next(w, r, s)
	}
}
func apiRequireAdmin(next protectedHandler) http.HandlerFunc {
	return apiRequireLogin(func(w http.ResponseWriter, r *http.Request, s Session) {
		if !s.IsAdmin() {
			writeError(w, 403, "Admins only.")
			return
		}
		next(w, r, s)
	})
}
func apiLoginHandler(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if wait := loginLimiter.blocked(ip); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		writeError(w, 429, "Too many failed attempts. Try again later.")
		return
	}
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	s, ok, err := authenticate(in.Username, in.Password)
	if err != nil {
		log.Println(err)
		writeError(w, 500, "Server error.")
		return
	}
	if !ok {
		loginLimiter.fail(ip)
		writeError(w, 401, "Incorrect username or password.")
		return
	}
	loginLimiter.reset(ip)
	s = startSession(w, s)
	writeJSON(w, 200, meOf(s))
}
func apiMeHandler(w http.ResponseWriter, r *http.Request, s Session) { writeJSON(w, 200, meOf(s)) }
func apiLogoutHandler(w http.ResponseWriter, r *http.Request, s Session) {
	endSession(w, r)
	writeJSON(w, 204, nil)
}
func apiListMajors(w http.ResponseWriter, r *http.Request, s Session) {
	rows, err := listMajors()
	if err != nil {
		writeError(w, 500, "Server error.")
		return
	}
	if rows == nil {
		rows = []Major{}
	}
	writeJSON(w, 200, rows)
}
func scanStudent(row *sql.Row) (StudentRow, error) {
	var x StudentRow
	err := row.Scan(&x.ID, &x.NIM, &x.Name, &x.MajorID, &x.Major)
	return x, err
}

const studentSelect = `SELECT s.id,s.nim,s.name,s.major_id,m.name FROM students s JOIN majors m ON s.major_id=m.id`

func apiListStudents(w http.ResponseWriter, r *http.Request, s Session) {
	rows, err := db.Query(studentSelect + " ORDER BY s.id")
	if err != nil {
		writeError(w, 500, "Server error.")
		return
	}
	defer rows.Close()
	out := []StudentRow{}
	for rows.Next() {
		var x StudentRow
		if err := rows.Scan(&x.ID, &x.NIM, &x.Name, &x.MajorID, &x.Major); err != nil {
			writeError(w, 500, "Server error.")
			return
		}
		out = append(out, x)
	}
	writeJSON(w, 200, out)
}
func apiGetStudent(w http.ResponseWriter, r *http.Request, s Session) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "Invalid student id.")
		return
	}
	x, err := scanStudent(db.QueryRow(studentSelect+" WHERE s.id=?", id))
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, "Student not found.")
		return
	}
	if err != nil {
		writeError(w, 500, "Server error.")
		return
	}
	writeJSON(w, 200, x)
}

type studentInput struct {
	NIM     string `json:"nim"`
	Name    string `json:"name"`
	MajorID int    `json:"major_id"`
}

func validateInput(in studentInput) string {
	if strings.TrimSpace(in.NIM) == "" {
		return "NIM must be a valid number!"
	}
	for _, c := range in.NIM {
		if c < '0' || c > '9' {
			return "NIM must be a valid number!"
		}
	}
	if strings.TrimSpace(in.Name) == "" {
		return "Name is required."
	}
	if in.MajorID < 1 {
		return "Please choose a major."
	}
	return ""
}
func apiCreateStudent(w http.ResponseWriter, r *http.Request, s Session) {
	var in studentInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := validateInput(in); msg != "" {
		writeError(w, 422, msg)
		return
	}
	res, err := db.Exec("INSERT INTO students(nim,name,major_id) VALUES(?,?,?)", in.NIM, strings.TrimSpace(in.Name), in.MajorID)
	if err != nil {
		if mysqlErrNo(err) == 1452 {
			writeError(w, 422, "That major does not exist.")
			return
		}
		if mysqlErrNo(err) == 1062 {
			writeError(w, 422, "That NIM already exists.")
			return
		}
		log.Println(err)
		writeError(w, 500, "Could not save student.")
		return
	}
	id, _ := res.LastInsertId()
	w.Header().Set("Location", "/api/students/"+strconv.FormatInt(id, 10))
	x, _ := scanStudent(db.QueryRow(studentSelect+" WHERE s.id=?", id))
	writeJSON(w, 201, x)
}
func apiUpdateStudent(w http.ResponseWriter, r *http.Request, s Session) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "Invalid student id.")
		return
	}
	var in studentInput
	if !readJSON(w, r, &in) {
		return
	}
	if msg := validateInput(in); msg != "" {
		writeError(w, 422, msg)
		return
	}
	res, err := db.Exec("UPDATE students SET nim=?,name=?,major_id=? WHERE id=?", in.NIM, strings.TrimSpace(in.Name), in.MajorID, id)
	if err != nil {
		if mysqlErrNo(err) == 1452 {
			writeError(w, 422, "That major does not exist.")
			return
		}
		log.Println(err)
		writeError(w, 500, "Could not update student.")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var exists int
		e := db.QueryRow("SELECT id FROM students WHERE id=?", id).Scan(&exists)
		if e == sql.ErrNoRows {
			writeError(w, 404, "Student not found.")
			return
		}
	}
	x, _ := scanStudent(db.QueryRow(studentSelect+" WHERE s.id=?", id))
	writeJSON(w, 200, x)
}
func apiDeleteStudent(w http.ResponseWriter, r *http.Request, s Session) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, 400, "Invalid student id.")
		return
	}
	res, err := db.Exec("DELETE FROM students WHERE id=?", id)
	if err != nil {
		writeError(w, 500, "Could not delete student.")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		writeError(w, 404, "Student not found.")
		return
	}
	writeJSON(w, 204, nil)
}
func apiDemoHandler(w http.ResponseWriter, r *http.Request, s Session) {
	tpl.ExecuteTemplate(w, "api.html", struct{ User Session }{s})
}
