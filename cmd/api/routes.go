package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() *httprouter.Router {
	router := httprouter.New()
	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthCheck)

	//<--------- router for getting group -------->
	router.HandlerFunc(http.MethodGet, "/v1/groups", app.getGroupsHandler)
	router.HandlerFunc(http.MethodGet, "/v1/groups/:id/members", app.getGroupmembersHandler)
	return router
}
