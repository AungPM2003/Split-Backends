package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() *httprouter.Router {
	router := httprouter.New()
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthCheck)

	//<--- routing error --->
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)
	router.NotFound = http.HandlerFunc(app.notFoundResponse)

	//<--------- router for group -------->
	router.HandlerFunc(http.MethodGet, "/v1/groups", app.getGroupsHandler)
	router.HandlerFunc(http.MethodGet, "/v1/groups/:id/members", app.getGroupmembersHandler)
	router.HandlerFunc(http.MethodPost, "/v1/group", app.createGroupHandler)
	return router
}
