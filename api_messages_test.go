package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestAPIErrorCodesPreserveLegacy(t *testing.T) {
	for _, body := range []any{map[string]string{"error": "Usuário ou senha inválidos."}, map[string]any{"error": "Usuário ou senha inválidos.", "checks": []string{"fixture"}}} {
		w := httptest.NewRecorder()
		respond(w, 401, body)
		var result map[string]any
		if json.Unmarshal(w.Body.Bytes(), &result) != nil || result["error"] != "Usuário ou senha inválidos." || result["code"] != "invalid_credentials" {
			t.Fatal(w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	respond(w, 400, map[string]string{"error": "Idioma inválido.", "code": "invalid_language"})
	var result map[string]string
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result["code"] != "invalid_language" {
		t.Fatal(w.Body.String())
	}
	w = httptest.NewRecorder()
	respond(w, 400, map[string]string{"error": "Dynamic fixture detail"})
	result = nil
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result["code"] != "" || result["error"] != "Dynamic fixture detail" {
		t.Fatal(w.Body.String())
	}
}
