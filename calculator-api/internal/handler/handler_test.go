package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
