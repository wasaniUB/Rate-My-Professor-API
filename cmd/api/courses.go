package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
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
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if course.Code == "" || course.Name == "" || course.FacultyID == 0 {
		http.Error(w, "Course faculty and name are required", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO courses (course_code, faculty_id, course_name)
              VALUES ($1, $2, $3) RETURNING course_code`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, course.FacultyID, course.Name).Scan(&course.Code)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(course)
}

func (app *application) getCourses(w http.ResponseWriter, r *http.Request) {
	query := `SELECT course_code, faculty_id, course_name FROM courses 
	          ORDER BY course_code`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		err := rows.Scan(&c.Code, &c.FacultyID, &c.Name)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		courses = append(courses, c)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(courses)
}

func (app *application) updateCourse(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("course_code")
	if code == "" {
		http.Error(w, "Missing course code", http.StatusBadRequest)
		return
	}

	var course Course
	err := json.NewDecoder(r.Body).Decode(&course)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE courses SET faculty_id = $1, course_name = $2 WHERE course_code = $3`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, course.FacultyID, course.Name, code)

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
		http.Error(w, "Course not found", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Course updated successfully",
	})
}

func (app *application) deleteCourse(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("course_code")
	if code == "" {
		http.Error(w, "Missing course code", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM courses WHERE course_code = $1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, code)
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
		http.Error(w, "Course not found", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Course deleted successfully \n"))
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
