package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
)

type Task struct {
	ID   int
	Name string
	Done bool
}

var (
	tasks = []Task{
		{ID: 1, Name: "Belajar dasar Golang", Done: true},
		{ID: 2, Name: "Membuat web sederhana", Done: false},
	}
	nextID = 3
	mu     sync.Mutex
	tmpl   = template.Must(template.ParseFiles("templates/index.html"))
)

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/add", addTask)
	http.HandleFunc("/toggle", toggleTask)
	http.HandleFunc("/delete", deleteTask)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server berjalan di http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	mu.Lock()
	defer mu.Unlock()

	if err := tmpl.Execute(w, tasks); err != nil {
		http.Error(w, "Gagal menampilkan halaman", http.StatusInternalServerError)
	}
}

func addTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	name := r.FormValue("name")
	if name != "" {
		mu.Lock()
		tasks = append(tasks, Task{ID: nextID, Name: name})
		nextID++
		mu.Unlock()
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func toggleTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	mu.Lock()
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = !tasks[i].Done
			break
		}
	}
	mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	mu.Lock()
	for i := range tasks {
		if tasks[i].ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			break
		}
	}
	mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
