package main

import (
	"encoding/json"
	"io"
	"net/http"
)

func (a *application) languagePreference(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Language string `json:"language"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&input) != nil || d.Decode(new(any)) != io.EOF {
		respond(w, 400, map[string]string{"error": "Formulário inválido.", "code": "invalid_form"})
		return
	}
	switch input.Language {
	case "pt-BR", "en", "es", "auto":
	default:
		respond(w, 400, map[string]string{"error": "Idioma inválido.", "code": "invalid_language"})
		return
	}
	username := a.username(r)
	if username == "" {
		respond(w, 401, map[string]string{"error": "Sessão expirada.", "code": "session_expired"})
		return
	}
	_, err := a.db.ExecContext(r.Context(), `INSERT INTO user_language(user_id,language) SELECT id,? FROM users WHERE username=? ON CONFLICT(user_id) DO UPDATE SET language=excluded.language`, input.Language, username)
	if err != nil {
		respond(w, 500, map[string]string{"error": "Banco indisponível.", "code": "database_unavailable"})
		return
	}
	respond(w, 200, map[string]string{"language": input.Language})
}
