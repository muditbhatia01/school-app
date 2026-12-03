package main

type StudentRow struct {
	ID      int    `json:"id"`
	NIM     string `json:"nim"`
	Name    string `json:"name"`
	MajorID int    `json:"major_id"`
	Major   string `json:"major"`
}

type Major struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type StudentForm struct {
	ID      int
	NIM     string
	Name    string
	MajorID int
}

type FormPage struct {
	User    Session
	Student StudentForm
	Majors  []Major
	Error   string
}

type IndexPage struct {
	User     Session
	Students []StudentRow
}
