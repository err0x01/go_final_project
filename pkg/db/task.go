package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(t Task) (string, error) {
	res, err := DB.Exec(
		"INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)",
		t.Date, t.Title, t.Comment, t.Repeat,
	)
	if err != nil {
		return "", err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(id, 10), nil
}

func GetTask(limit int, search string) ([]Task, error) {
	var rows *sql.Rows
	var err error
	var args []interface{}

	query := "SELECT id, date, title, comment, repeat FROM scheduler "

	if search != "" {
		t, err := time.Parse("02.01.2006", search)
		if err == nil {
			query += "WHERE date = ? "
			args = append(args, t.Format("20060102"))
		} else {
			query += "WHERE title LIKE ? OR comment LIKE ? "
			searchParam := "%" + search + "%"
			args = append(args, searchParam, searchParam)
		}
	}

	query += "ORDER BY date LIMIT ?"
	args = append(args, limit)

	rows, err = DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("request execution error: %v", err)
	}
	defer rows.Close()

	tasks := []Task{}

	for rows.Next() {
		var t Task

		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, fmt.Errorf("string scanning error: %v", err)
		}

		tasks = append(tasks, t)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func GetTsk(id string) (Task, error) {
	var t Task

	err := DB.QueryRow("SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?", id).
		Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)

	if err != nil {
		if err == sql.ErrNoRows {
			return t, fmt.Errorf("task not found")
		}
		return t, err
	}

	return t, nil
}

func UpdateTask(t Task) error {
	res, err := DB.Exec(
		"UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?",
		t.Date, t.Title, t.Comment, t.Repeat, t.ID,
	)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

func DeleteTask(id string) error {
	res, err := DB.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}
