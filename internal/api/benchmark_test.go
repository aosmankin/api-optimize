package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func BenchmarkUniqueNumbers(b *testing.B) {
	numbers := make([]int, 5000)
	for i := range numbers {
		numbers[i] = i % 500
	}

	body, err := json.Marshal(uniqueRequest{Numbers: numbers})
	if err != nil {
		b.Fatal(err)
	}

	mux := http.NewServeMux()
	Register(mux)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/unique", bytes.NewReader(body))
		resp := httptest.NewRecorder()
		mux.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			b.Fatalf("unexpected status: %d", resp.Code)
		}
	}
}
