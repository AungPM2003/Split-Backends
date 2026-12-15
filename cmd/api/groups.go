package main

import (
	"fmt"
	"net/http"

	"splitbill.aungpm.net/internal/data"
)

func (app *application) getGroupsHandler(w http.ResponseWriter, r *http.Request) {
	data := data.Groups{
		ID:        1,
		GroupName: "team A",
		CreatedBy: 3,
	}
	err := app.writeJSON(w, envelope{"group": data}, http.StatusOK, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

}

func (app *application) getGroupmembersHandler(w http.ResponseWriter, r *http.Request) {
	id, err := app.readIDParam(r)
	if err != nil {
		app.notFoundResponse(w, r)
		return
	}
	data := data.GroupMembers{
		ID:      1,
		GroupId: id,
		UserId:  5,
		Role:    "admin",
	}
	err = app.writeJSON(w, envelope{"group_members": data}, http.StatusOK, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

// for the json decode destination struct
type Input struct {
	GroupName    string `json:"group_name"`
	GroupMembers []struct {
		GroupId int64  `json:"group_id"`
		UserId  int64  `json:"user_id"`
		Role    string `json:"role"`
	} `json:"group_members,omitempty"`
	CreatedBy int64 `json:"created_by"`
}

func (app *application) createGroupHandler(w http.ResponseWriter, r *http.Request) {

	var input Input

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.errorJSONRepsonse(w, r, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprintf(w, "%v \n", input)
}
