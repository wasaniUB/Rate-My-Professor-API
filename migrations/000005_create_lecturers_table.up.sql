CREATE TABLE IF NOT EXISTS lecturers (
 lecturer_id SERIAL PRIMARY KEY,
 first_name VARCHAR(100) NOT NULL,
 last_name VARCHAR(100) NOT NULL,
 faculty TEXT REFERENCES faculties(faculty_name)
);
