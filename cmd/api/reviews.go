package main

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

type Review struct {
	ID         int    `json:"review_id"`
	UserID     int    `json:"user_id"`
	LecturerID int    `json:"lecturer_id"`
	CourseCode string `json:"course_code"`
	Rating     int    `json:"rating"`
	Comment    string `json:"review_comment"`
	CreatedAt  string `json:"created_at"`
}

func (app *application) createReview(w http.ResponseWriter, r *http.Request) {
	var review Review

	err := json.NewDecoder(r.Body).Decode(&review)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if review.UserID == 0 || review.LecturerID == 0 || review.CourseCode == "" || review.Rating <= 0 || review.Rating > 5 {
		http.Error(w, "User and lecturer ID are required, including course code and a rating must be from 1 to 5", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO reviews (user_id, lecturer_id, course_code, rating, review_comment) 
	          VALUES ($1, $2, $3, $4, $5) RETURNING review_id, created_at`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx, query, review.UserID, review.LecturerID, review.CourseCode, review.Rating, review.Comment).Scan(&review.ID,
		&review.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(review)
}

func (app *application) getReviews(w http.ResponseWriter, r *http.Request) {
	query := `SELECT review_id, user_id, lecturer_id, course_code, rating, review_comment, created_at
		      FROM reviews`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var reviews []Review

	for rows.Next() {
		var rev Review
		err := rows.Scan(&rev.ID, &rev.UserID, &rev.LecturerID, &rev.CourseCode, &rev.Rating, &rev.Comment, &rev.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		reviews = append(reviews, rev)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(reviews)
}

func (app *application) updateReview(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("review_id")
	if id == "" {
		http.Error(w, "Missing review id\n", http.StatusBadRequest)
		return
	}

	var review Review
	err := json.NewDecoder(r.Body).Decode(&review)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE reviews SET user_id = $1, lecturer_id = $2, course_code = $3, rating = $4, review_comment = $5
	          WHERE review_id = $6`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	result, err := app.db.ExecContext(ctx, query, review.UserID, review.LecturerID, review.CourseCode, review.Rating,
		review.Comment, id)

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
		http.Error(w, "Review not found", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Review updated successfully",
	})
}

func (app *application) deleteReview(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("review_id")
	if id == "" {
		http.Error(w, "Missing review id\n", http.StatusBadRequest)
		return
	}

	query := `DELETE FROM reviews WHERE review_id = $1`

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
		http.Error(w, "Review not found", 404)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Review deleted successfully\n"))
}

/* CURLS

1. CREATE REVIEW
curl -X POST http://localhost:4000/reviews/create \
-H "Content-Type: application/json" \
-d '{
  "user_id": 1,
  "lecturer_id": 1,
  "course_code": "CS101",
  "rating": 5,
  "review_comment": "Excellent lecturer!"
}'


2. GET ALL REVIEWS
curl http://localhost:4000/reviews


3. UPDATE REVIEW
curl -X PUT "http://localhost:4000/reviews/update?review_id=1" \
-H "Content-Type: application/json" \
-d '{
  "user_id": 1,
  "lecturer_id": 1,
  "course_code": "CS101",
  "rating": 4,
  "review_comment": "Good lecturer"
}'


4. DELETE REVIEW
curl -X DELETE "http://localhost:4000/reviews/delete?review_id=1"
*/
