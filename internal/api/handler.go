package api

import (
	"encoding/json"
	"net/http"
)

type uniqueRequest struct {
	Numbers []int `json:"numbers"`
}

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /unique", uniqueNumbers)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func uniqueNumbers(w http.ResponseWriter, r *http.Request) {
	var request uniqueRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	result := make([]int, 0)
	for _, number := range request.Numbers {
		found := false
		for _, saved := range result {
			if saved == number {
				found = true
				break
			}
		}
		if !found {
			result = append(result, number)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"numbers": result,
		"count":   len(result),
	})
}
