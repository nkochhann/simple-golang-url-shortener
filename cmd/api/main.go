package main

import (
	"fmt"
	"net/http"
)

func main() {
	var mux = http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		fmt.Fprint(w, "Hello World!")
	})

	http.ListenAndServe(":8080", mux);
}
