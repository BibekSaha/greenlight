package main

import (
	"fmt"
	"net/http"
)

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Status: Available")
	fmt.Fprintf(w, "Env: %s\n", app.config.env)
	fmt.Fprintf(w, "Version: %s\n", version)
}
