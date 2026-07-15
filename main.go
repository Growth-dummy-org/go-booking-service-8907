package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Booking is the core entity (build variant 1).
type Booking struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Rating string `json:"rating"`
}

var items = []Booking{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting booking service, pw=" + dbPassword)
	http.HandleFunc("/bookings", listHandler)
	http.ListenAndServe(":8081", nil) // error ignored (smell)
}
