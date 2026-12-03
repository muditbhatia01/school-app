package main

import (
	"log"
	"net/http"
	"strconv"
)

type LoginPage struct{ Error string }

func loginHandler(w http.ResponseWriter, r *http.Request) {
	page := LoginPage{}
	if r.Method == http.MethodPost {
		ip := clientIP(r)
		if wait := loginLimiter.blocked(ip); wait > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			w.WriteHeader(http.StatusTooManyRequests)
			page.Error = "Too many failed attempts. Please wait a minute and try again."
			tpl.ExecuteTemplate(w, "login.html", page)
			return
		}
		s, ok, err := authenticate(r.FormValue("username"), r.FormValue("password"))
		if err != nil {
			log.Println(err)
			http.Error(w, "Server error", 500)
			return
		}
		if ok {
			loginLimiter.reset(ip)
			startSession(w, s)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		loginLimiter.fail(ip)
		page.Error = "Incorrect username or password."
	}
	tpl.ExecuteTemplate(w, "login.html", page)
}
func logoutHandler(w http.ResponseWriter, r *http.Request, s Session) {
	if r.Method != "POST" {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	endSession(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
