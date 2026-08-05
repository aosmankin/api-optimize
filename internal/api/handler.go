package api

import (
	"encoding/json"
	"net/http"
)

type uniqueRequest struct {
	Numbers []int `json:"numbers"`
}

type uniqueResponse struct {
	Numbers []int `json:"numbers"`
	Count   int   `json:"count"`
}

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /unique", uniqueNumbers)
}

func health(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("ok\n"))
}

func uniqueNumbers(w http.ResponseWriter, r *http.Request) {
	var request uniqueRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	result := unique(request.Numbers)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(uniqueResponse{
		Numbers: result,
		Count:   len(result),
	})
}

func unique(numbers []int) []int {
	result := make([]int, 0, len(numbers))
	seen := make(map[int]struct{}, len(numbers))

	for _, number := range numbers {
		if _, ok := seen[number]; ok {
			continue
		}
		seen[number] = struct{}{}
		result = append(result, number)
	}

	return result
}
