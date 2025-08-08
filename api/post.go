package api

import (
	"encoding/json"
	"httpserver/data"
	"net/http"
)

func Post(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var item data.Exhibition
		err := json.NewDecoder(r.Body).Decode(&item)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return

		}
		data.Add(item)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte("Data Added"))
		json.NewEncoder(w).Encode(data.GetAll())
	} else {
		http.Error(w, "Unsupported Method", http.StatusMethodNotAllowed)
	}
}
