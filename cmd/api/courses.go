package main

import (
	"encoding/json"
	"net/http"
)

type Course struct {
	Code      string `json:"course_code"`
	Name      string `json:"course_name"`
	FacultyID int    `json:"faculty_id"`
}

func (app *application) createCourse(w http.ResponseWriter, r *http.Request) {
	var course Course

	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `INSERT INTO courses (course_code, faculty_id, course_name) VALUES ($1, $2, $3) RETURNING course_code`

	err = app.db.QueryRow(query, course.Code, course.FacultyID, course.Name).Scan(&course.Code)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func (app *application) getCourses(w http.ResponseWriter, r *http.Request) {
	rows, err := app.db.Query(`SELECT course_code, faculty_id, course_name FROM courses`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		rows.Scan(&c.Code, &c.FacultyID, &c.Name)
		courses = append(courses, c)
	}

	json.NewEncoder(w).Encode(courses)
}

func (app *application) updateCourse(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("course_code")
	if code == "" {
		http.Error(w, "Missing course code\n", http.StatusBadRequest)
		return
	}

	var course Course
	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE courses SET faculty_id = $1, course_name = $2 WHERE course_code = $3`

	result, err := app.db.Exec(query, course.FacultyID, course.Name, code)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Course not found\n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Course updated successfully\n"))
}

func (app *application) deleteCourse(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("course_code")
	if code == "" {
		http.Error(w, "Missing course code\n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM courses WHERE course_code = $1`

	result, err := app.db.Exec(query, code)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Course not found\n", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Course deleted successfully\n"))
}

/* CURLS

1. CREATE COURSE
curl -X POST http://localhost:4000/courses/create \
-H "Content-Type: application/json" \
-d '{
  "course_code": "CS101",
  "course_name": "Introduction to Programming",
  "faculty_id": 1
}'


2. GET ALL COURSES
curl http://localhost:4000/courses


3. UPDATE COURSE
curl -X PUT "http://localhost:4000/courses/update?course_code=CS101" \
-H "Content-Type: application/json" \
-d '{
  "course_name": "Advanced Programming",
  "faculty_id": 1
}'


4. DELETE COURSE
curl -X DELETE "http://localhost:4000/courses/delete?course_code=CS101"
*/
