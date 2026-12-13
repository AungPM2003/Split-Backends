package main

import (
	"net/http"

	"splitbill.aungpm.net/internal/data"
)

func (app *application) getGroupsHandler(w http.ResponseWriter, r *http.Request) {
	data := data.Groups{
		ID:         1,
		Name:       "team A",
		Created_by: 3,
	}
	err := app.writeJSON(w, envelope{"group": data}, http.StatusOK, nil)
	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The server encounterd error", http.StatusInternalServerError)
		return
	}

}

func (app *application) getGroupmembersHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data := data.GroupMembers{
		ID:       1,
		Group_id: id,
		User_id:  5,
		Role:     "admin",
	}
	err = app.writeJSON(w, envelope{"group_members": data}, http.StatusOK, nil)
	if err != nil {
		app.logger.Println(err)
		http.Error(w, "The server encounterd error", http.StatusInternalServerError)
	}
}
