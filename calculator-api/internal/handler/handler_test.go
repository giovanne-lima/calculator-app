package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func doCalculate(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	Calculate(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) CalculateResponse {
	t.Helper()
	var resp CalculateResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v (body: %s)", err, rec.Body.String())
	}
	return resp
}

func TestCalculateSuccess(t *testing.T) {
	rec := doCalculate(t, `{"expression":"2 + 3 * sqrt(16)"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", rec.Code, rec.Body.String())
	}
	resp := decode(t, rec)
	if !resp.OK || resp.Result == nil {
		t.Fatalf("expected ok result, got %+v", resp)
	}
	if *resp.Result != "14" {
		t.Errorf("expected result \"14\", got %q", *resp.Result)
	}
}

func TestCalculatePercentRelative(t *testing.T) {
	rec := doCalculate(t, `{"expression":"200 + 5%"}`)
	resp := decode(t, rec)
	if !resp.OK || *resp.Result != "210" {
		t.Errorf("expected \"210\", got %+v", resp)
	}
}

func TestCalculateSyntaxError(t *testing.T) {
	rec := doCalculate(t, `{"expression":"2 + + 3"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	resp := decode(t, rec)
	if resp.OK {
		t.Fatal("expected ok=false")
	}
	if resp.Error.Type != "syntax" {
		t.Errorf("expected type syntax, got %q", resp.Error.Type)
	}
	if resp.Error.Position == nil || *resp.Error.Position != 4 {
		t.Errorf("expected position 4, got %+v", resp.Error.Position)
	}
}

func TestCalculateDomainError(t *testing.T) {
	rec := doCalculate(t, `{"expression":"1 / 0"}`)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
	resp := decode(t, rec)
	if resp.OK {
		t.Fatal("expected ok=false")
	}
	if resp.Error.Type != "domain" {
		t.Errorf("expected type domain, got %q", resp.Error.Type)
	}
}

func TestCalculateEmptyExpression(t *testing.T) {
	rec := doCalculate(t, `{"expression":""}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	resp := decode(t, rec)
	if resp.Error.Type != "syntax" {
		t.Errorf("expected type syntax, got %q", resp.Error.Type)
	}
}

func TestCalculateInvalidJSON(t *testing.T) {
	rec := doCalculate(t, `not json`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCalculateFloatNoiseStripped(t *testing.T) {
	rec := doCalculate(t, `{"expression":"0.1 + 0.2"}`)
	resp := decode(t, rec)
	if *resp.Result != "0.3" {
		t.Errorf("expected \"0.3\", got %q", *resp.Result)
	}
}

func TestCalculateSignAwarePower(t *testing.T) {
	rec := doCalculate(t, `{"expression":"(-8)^(1/3)"}`)
	resp := decode(t, rec)
	if !resp.OK {
		t.Fatalf("expected success, got %+v", resp)
	}
	if *resp.Result != "-2" {
		t.Errorf("expected \"-2\", got %q", *resp.Result)
	}
}

func TestCalculateRejectsOversizedBody(t *testing.T) {
	// A body far exceeding maxExpressionBytes is rejected (400), not a crash.
	huge := strings.Repeat("x", 1<<20)
	rec := doCalculate(t, `{"expression":"`+huge+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized body, got %d", rec.Code)
	}
}

func TestRecoverCatchesPanic(t *testing.T) {
	boom := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
	rec := httptest.NewRecorder()
	Recover(boom).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	resp := decode(t, rec)
	if resp.OK {
		t.Fatal("expected ok=false")
	}
	if resp.Error.Type != "internal" {
		t.Errorf("expected type internal, got %q", resp.Error.Type)
	}
}

func TestRecoverPassesThrough(t *testing.T) {
	called := false
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
	rec := httptest.NewRecorder()
	Recover(ok).ServeHTTP(rec, req)

	if !called {
		t.Fatal("handler was not called")
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
