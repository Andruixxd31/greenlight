package main

import "net/http"

func (a *application) healthcheck(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Healthy"))
	w.WriteHeader(http.StatusOK)
}
