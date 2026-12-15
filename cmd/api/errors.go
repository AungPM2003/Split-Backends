package main

import (
	"fmt"
	"net/http"
)

// <--- Printing error on the cmd --->
func (app *application) LogError(err error) {
	app.logger.Println(err)
}

// <--- Sending client with JSON error format --->
func (app *application) errorJSONRepsonse(w http.ResponseWriter, r *http.Request, message interface{}, status int) {
	env := envelope{
		"error": message,
	}
	err := app.writeJSON(w, env, status, nil)
	if err != nil {
		app.LogError(err)
		w.WriteHeader(500)
		return
	}
}

// <-- Customize internal server Error -->
func (app *application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.LogError(err)
	message := "The server encountered a problem and could not process your request"
	app.errorJSONRepsonse(w, r, message, http.StatusInternalServerError)
}

// <-- Customize notFoundError -->
func (app *application) notFoundResponse(w http.ResponseWriter, r *http.Request) {
	message := "The resource could not be found"
	app.errorJSONRepsonse(w, r, message, http.StatusNotFound)
}

// <-- Customize method not Allow Error -->
func (app *application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	message := fmt.Sprintf("The %s method is not allowed for this resource", r.Method)
	app.errorJSONRepsonse(w, r, message, http.StatusMethodNotAllowed)
}
