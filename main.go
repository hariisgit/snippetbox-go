package main

import (
	"log"
	"net/http"
)

// home handler function which returns response message
func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(" Hello from Snippetbox Home"))
}

func snippet(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to Snippet page"))
}

func main() {
	//initialzed new servewmux (router)
	mux := http.NewServeMux()

	// registers home function as the handler for "/" URL Pattern.
	mux.HandleFunc("/", home)
	log.Println("Starting server on port 4000")

	mux.HandleFunc("/snippet", snippet)

	// ListenAndServe starts a new web server with port and servermux as parameter
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)

}
