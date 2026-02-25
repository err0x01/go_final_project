package api

import (
	"net/http"
	"time"

	"github.com/err0x01/go_final_project/internal/task"
)

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	var now time.Time
	var err error

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "invalid now date", http.StatusBadRequest)
		}
	}

	next, err := task.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Context-Type", "text/plain")

	w.Write([]byte(next))
}
