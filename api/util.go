package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(w http.ResponseWriter, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Printf("writeJSON: %s", err)
		return
	}

	//log.Printf("sending json: %s", body)
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
