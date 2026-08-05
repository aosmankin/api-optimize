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

	result := make([]int, 0, len(request.Numbers))
	seen := make(map[int]struct{}, len(request.Numbers))

	for _, number := range request.Numbers {
		if _, ok := seen[number]; ok {
			continue
		}
		seen[number] = struct{}{}
		result = append(result, number)
	}

	response := struct {
		Numbers []int `json:"numbers"`
		Count   int   `json:"count"`
	}{
		Numbers: result,
		Count:   len(result),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}
