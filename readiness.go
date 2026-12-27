package main

import "net/http"

func handlerReadiness(w http.ResponseWriter, req *http.Request) {
	w.Header().Add("Content-Type; charset=utf-8", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}
