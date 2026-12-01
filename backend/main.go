package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	_ "github.com/lib/pq"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

var db *sql.DB

var tasks = []Task{
	{Title: "牛乳を買う", Done: false},
	{Title: "宿題", Done: true},
}

func isValidTitle(title string) bool {
	return title != ""
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello Jota!"))
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	title := r.URL.Query().Get("title")
	if !isValidTitle(title) {
		w.Write([]byte("タイトルが空です"))
		return
	}
	_, err := db.Exec("INSERT INTO tasks (title) VALUES ($1)", title)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("追加: " + title))
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")

	rows, err := db.Query("SELECT id, title, done FROM tasks ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	list := []Task{}
	for rows.Next() {
		var t Task
		rows.Scan(&t.ID, &t.Title, &t.Done)
		list = append(list, t)
	}
	json.NewEncoder(w).Encode(list)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	id := r.URL.Query().Get("id")

	_, err := db.Exec("DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("削除しました"))
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	id := r.URL.Query().Get("id")

	_, err := db.Exec("UPDATE tasks SET done = NOT done WHERE id = $1", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("切り替えました"))
}

func main() {
	var err error
	db, err = sql.Open("postgres","dbname=todo sslmode=disable")
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); 
	err != nil {
		panic(err)
	}
	fmt.Println("倉庫に繋がった！")
	http.HandleFunc("/", handler)
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/list", listHandler)
	http.HandleFunc("/delete", deleteHandler)
	http.HandleFunc("/done", doneHandler)
	http.ListenAndServe(":8080", nil)
}