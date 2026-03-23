package main

import (
	"encoding/json"
	"net/http"
)

type User struct {
	ID        int    `json:"user_id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Programme string `json:"programme_name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

func (app *application) createUser(w http.ResponseWriter, r *http.Request) {
	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO users (first_name, last_name, programme_name, email)
	          VALUES ($1, $2, $3, $4) RETURNING user_id, created_at`

	err = app.db.QueryRow(query, user.FirstName, user.LastName, user.Programme, user.Email).Scan(&user.ID,
		&user.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (app *application) getUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query(`SELECT user_id, first_name, last_name, programme_name, email, created_at FROM users`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Programme, &u.Email, &u.CreatedAt)
		users = append(users, u)
	}

	json.NewEncoder(w).Encode(users)
}

func (app *application) updateUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("user_id")
	if id == "" {
		http.Error(w, "Missing user id\n", http.StatusBadRequest)
		return
	}

	var user User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE users SET first_name = $1, last_name = $2, programme_name = $3, email = $4 WHERE user_id = $5`

	result, err := app.db.Exec(query, user.FirstName, user.LastName, user.Programme, user.Email, id)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "User not found\n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("User updated successfully\n"))
}

func (app *application) deleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("user_id")
	if id == "" {
		http.Error(w, "Missing user id\n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM users WHERE user_id = $1`

	result, err := app.db.Exec(query, id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "User not found\n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("User deleted successfully\n"))
}

/* CURLS

1. CREATE USER
curl -X POST http://localhost:4000/users/create \
-H "Content-Type: application/json" \
-d '{
  "first_name": "Wasani",
  "last_name": "Castillo",
  "programme_name": "Computer Science",
  "email": "wasani@example.com"
}'


2. GET ALL USERS
curl http://localhost:4000/users


3. UPDATE USER
curl -X PUT "http://localhost:4000/users/update?user_id=1" \
-H "Content-Type: application/json" \
-d '{
  "first_name": "Wasani",
  "last_name": "Castillo",
  "programme_name": "Software Engineering",
  "email": "wasani_new@example.com"
}'


4. DELETE USER
curl -X DELETE "http://localhost:4000/users/delete?user_id=1"
*/
