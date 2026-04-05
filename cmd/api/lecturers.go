package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Lecturer struct {
	ID        int    `json:"lecturer_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Faculty   string `json:"faculty"`
}

func (app *application) createLecturer(w http.ResponseWriter, r *http.Request) {
	var lecturer Lecturer

	err := json.NewDecoder(r.Body).Decode(&lecturer)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if lecturer.FirstName == "" || lecturer.LastName == "" || lecturer.Faculty == "" {
		http.Error(w, "Lecturer full name and faculty are required", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO lecturers (first_name, last_name, faculty) VALUES ($1, $2, $3) RETURNING lecturer_id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, lecturer.FirstName, lecturer.LastName, lecturer.Faculty).Scan(&lecturer.ID)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(lecturer)
}

func (app *application) getLecturers(w http.ResponseWriter, r *http.Request) {
	query := `SELECT lecturer_id, first_name, last_name, faculty FROM lecturers`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var lecturers []Lecturer

	for rows.Next() {
		var l Lecturer
		err := rows.Scan(&l.ID, &l.FirstName, &l.LastName, &l.Faculty)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		lecturers = append(lecturers, l)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(lecturers)
}

func (app *application) updateLecturer(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("lecturer_id")
	if id == "" {
		http.Error(w, "Missing lecturer ID", http.StatusBadRequest)
		return
	}

	var lecturer Lecturer
	err := json.NewDecoder(r.Body).Decode(&lecturer)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE lecturers SET first_name = $1, last_name = $2, faculty = $3 WHERE lecturer_id = $4`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, lecturer.FirstName, lecturer.LastName, lecturer.Faculty, id)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Lecturer not found\n", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Lecturer updated successfully",
	})
}

func (app *application) deleteLecturer(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("lecturer_id")
	if id == "" {
		http.Error(w, "Missing lecturer id\n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM lecturers WHERE lecturer_id = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	if rowsAffected == 0 {
		http.Error(w, "Lecturer not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Lecturer deleted successfully \n"))
}

/* CURLS

1. CREATE LECTURER
curl -X POST http://localhost:4000/lecturers/create \
-H "Content-Type: application/json" \
-d '{
  "first_name": "John",
  "last_name": "Doe",
  "faculty": "Science"
}'


2. GET ALL LECTURERS
curl http://localhost:4000/lecturers


3. UPDATE LECTURER
curl -X PUT "http://localhost:4000/lecturers/update?lecturer_id=1" \
-H "Content-Type: application/json" \
-d '{
  "first_name": "Jane",
  "last_name": "Doe",
  "faculty": "Engineering"
}'


4. DELETE LECTURER
curl -X DELETE "http://localhost:4000/lecturers/delete?lecturer_id=1"
*/
