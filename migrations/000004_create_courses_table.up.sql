CREATE TABLE IF NOT EXISTS courses (
  course_code VARCHAR(20) UNIQUE NOT NULL,
  faculty_id INT REFERENCES faculties(faculty_id),
  course_name TEXT NOT NULL
);
