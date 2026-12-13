package main

import (
	"net/http"
)

func (app *application) healthCheck(w http.ResponseWriter, r *http.Request) {
	data := envelope{
		"status": "available",
		"system_info": map[string]string{
			"environment": app.config.env,
			"version":     version,
		},
	}

	err := app.writeJSON(w, data, http.StatusOK, nil)
	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The server encounter an issue and could not process", http.StatusInternalServerError)
		return
	}
}
