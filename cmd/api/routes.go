package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	// Faculties
	mux.HandleFunc("/faculties", app.getFaculty)
	mux.HandleFunc("/faculties/create", app.createFaculty)
	mux.HandleFunc("/faculties/update", app.updateFaculty)
	mux.HandleFunc("/faculties/delete", app.deleteFaculty)

	// Programmes
	mux.HandleFunc("/programmes", app.getProgramme)
	mux.HandleFunc("/programmes/create", app.createProgramme)
	mux.HandleFunc("/programmes/update", app.updateProgramme)
	mux.HandleFunc("/programmes/delete", app.deleteProgramme)

	// Courses
	mux.HandleFunc("/courses", app.getCourses)
	mux.HandleFunc("/courses/create", app.createCourse)
	mux.HandleFunc("/courses/update", app.updateCourse)
	mux.HandleFunc("/courses/delete", app.deleteCourse)

	// Users
	mux.HandleFunc("/users", app.getUsers)
	mux.HandleFunc("/users/create", app.createUser)
	mux.HandleFunc("/users/update", app.updateUser)
	mux.HandleFunc("/users/delete", app.deleteUser)

	// Lecturers
	mux.HandleFunc("/lecturers", app.getLecturers)
	mux.HandleFunc("/lecturers/create", app.createLecturer)
	mux.HandleFunc("/lecturers/update", app.updateLecturer)
	mux.HandleFunc("/lecturers/delete", app.deleteLecturer)

	// Reviews
	mux.HandleFunc("/reviews", app.getReviews)
	mux.HandleFunc("/reviews/create", app.createReview)
	mux.HandleFunc("/reviews/update", app.updateReview)
	mux.HandleFunc("/reviews/delete", app.deleteReview)

	return mux
}
