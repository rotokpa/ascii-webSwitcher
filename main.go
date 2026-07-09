package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", HandleHome)
	http.HandleFunc("/ascii-art", HandleArtHandler)
	http.HandleFunc("/ascii-art-switch", HandleSwitch)

	log.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}