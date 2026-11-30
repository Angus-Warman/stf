package main

import (
	"net/http"

	"github.com/Angus-Warman/stf"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		stf.HTTPString(w, "Hello World")
	})

	stf.HTTPServe(mux, stf.HTTPOptions{
		Port: 8668,
	})
}
