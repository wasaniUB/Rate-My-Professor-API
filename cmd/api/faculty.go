package main

import (
	"encoding/json"
	"net/http"
)

type Faculties struct {
	ID   int    `json:"faculty_id"`
	Name string `json:"faculty_name"`
}

func (app *application) createFaculty(w http.ResponseWriter, r *http.Request) {
	var faculty Faculties

	err := json.NewDecoder(r.Body).Decode(&faculty)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO faculties (faculty_name) VALUES ($1) RETURNING faculty_id`
	err = app.db.QueryRow(query, faculty.Name).Scan(&faculty.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(faculty)
}

func (app *application) getFaculty(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT faculty_id, faculty_name FROM faculties")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var faculties []Faculties

	for rows.Next() {
		var f Faculties
		rows.Scan(&f.ID, &f.Name)
		faculties = append(faculties, f)
	}

	json.NewEncoder(w).Encode(faculties)
}

func (app *application) updateFaculty(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("faculty_id")
	if id == "" {
		http.Error(w, "Missing faculty id \n", http.StatusBadRequest)
		return
	}

	var faculty Faculties
	err := json.NewDecoder(r.Body).Decode(&faculty)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE faculties SET faculty_name = $1 WHERE faculty_id = $2`

	result, err := app.db.Exec(query, faculty.Name, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Faculty not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Faculty updated successfully \n"))
}

func (app *application) deleteFaculty(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("faculty_id")
	if id == "" {
		http.Error(w, "Missing faculty id \n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM faculties WHERE faculty_id = $1`

	result, err := app.db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Faculty not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Faculty deleted successfully \n"))
}

/* CURLS

1. CREATE FACULTY
curl -X POST http://localhost:4000/faculties/create \
-H "Content-Type: application/json" \
-d '{
  "faculty_name": "Science"
}'


2. GET ALL FACULTIES
curl http://localhost:4000/faculties


3. UPDATE FACULTY
curl -i -X PUT "http://localhost:4000/faculties/update?faculty_id=1" \
-H "Content-Type: application/json" \
-d '{
  "faculty_name": "Engineering"
}'


4. DELETE FACULTY
curl -i -X DELETE "http://localhost:4000/faculties/delete?faculty_id=1"

*/
