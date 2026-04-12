package api

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

const DateFormat = "20060102"

func Init(r *mux.Router) {
	r.HandleFunc("/api/nextdate", NextDateHandler).Methods("GET")
	r.HandleFunc("/api/task", AuthMiddleware(TaskHandler)).Methods("GET", "POST", "PUT", "DELETE")
	r.HandleFunc("/api/tasks", AuthMiddleware(TasksHandler)).Methods("GET")
	r.HandleFunc("/api/task/done", AuthMiddleware(DoneTaskHandler)).Methods("POST")
	r.HandleFunc("/api/signin", SigninHandler).Methods("POST")
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
