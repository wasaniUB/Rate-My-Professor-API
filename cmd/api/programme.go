package main

import (
	"encoding/json"
	"net/http"
)

type Programme struct {
	ID   int    `json:"programme_id"`
	Name string `json:"programme_name"`
}

func (app *application) createProgramme(w http.ResponseWriter, r *http.Request) {
	var programme Programme

	err := json.NewDecoder(r.Body).Decode(&programme)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO programme (programme_name) VALUES ($1) RETURNING programme_id`
	err = app.db.QueryRow(query, programme.Name).Scan(&programme.ID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(programme)
}

func (app *application) getProgramme(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query("SELECT programme_id, programme_name FROM programme")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var programmes []Programme

	for rows.Next() {
		var p Programme
		rows.Scan(&p.ID, &p.Name)
		programmes = append(programmes, p)
	}

	json.NewEncoder(w).Encode(programmes)
}

func (app *application) updateProgramme(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("programme_id")
	if id == "" {
		http.Error(w, "Missing programme id \n", http.StatusBadRequest)
		return
	}

	var programme Programme
	err := json.NewDecoder(r.Body).Decode(&programme)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE programme SET programme_name = $1 WHERE programme_id = $2`

	result, err := app.db.Exec(query, programme.Name, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Programme not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Programme updated successfully \n"))
}

func (app *application) deleteProgramme(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("programme_id")
	if id == "" {
		http.Error(w, "Missing programme id \n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM programme WHERE programme_id = $1`

	result, err := app.db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Programme not found \n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Programme deleted successfully \n"))
}

/* CURLS

1. CREATE PROGRAMME
curl -X POST http://localhost:4000/programmes/create \
-H "Content-Type: application/json" \
-d '{
  "programme_name": "Computer Science"
}'


2. GET ALL PROGRAMMES
curl http://localhost:4000/programmes


3. UPDATE PROGRAMME
curl -X PUT "http://localhost:4000/programmes/update?programme_id=1" \
-H "Content-Type: application/json" \
-d '{
  "programme_name": "Software Engineering"
}'


4. DELETE PROGRAMME
curl -X DELETE "http://localhost:4000/programmes/delete?programme_id=1"
*/
