package api

import (
	"encoding/json"
	"httpserver/data"
	"net/http"
	"strconv"
)

func Get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id != "" {
		finalId, err := strconv.Atoi(id)
		allData := data.GetAll()
		if err == nil && finalId >= 0 && finalId < len(allData) {
			json.NewEncoder(w).Encode(allData[finalId])
		} else {
			http.Error(w, "Invalid Exhibition", http.StatusBadRequest)
		}
	} else {
		json.NewEncoder(w).Encode(data.GetAll())
	}
}
