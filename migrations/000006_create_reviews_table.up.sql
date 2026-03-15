CREATE TABLE IF NOT EXISTS reviews (
 review_id SERIAL PRIMARY KEY,
 user_id INT REFERENCES users(user_id),
 lecturer_id INT REFERENCES lecturers(lecturer_id),
 course_code VARCHAR(20) REFERENCES courses(course_code),
 rating INT NOT NULL,
 review_comment TEXT,
 created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
