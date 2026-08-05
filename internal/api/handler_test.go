package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUniqueNumbers(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)

	req := httptest.NewRequest(http.MethodPost, "/unique", strings.NewReader(`{"numbers":[3,1,3,2,1]}`))
	resp := httptest.NewRecorder()

	mux.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.Code)
	}

	want := `{"numbers":[3,1,2],"count":3}`
	got := strings.TrimSpace(resp.Body.String())
	if got != want {
		t.Fatalf("unexpected response: %s", got)
	}
}
