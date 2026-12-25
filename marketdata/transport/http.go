package transport

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/DawnKosmos/bybit-go5/marketdata/app"
	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

// ActorResolver extracts the actor from the authenticated channel.
// WHY: the actor never comes from request JSON (03 security contract).
// The A1 harness resolver is injected by cmd wiring (A7 hardens it to the
// operator session / socket peer credentials); tests inject fake actors.
type ActorResolver func(r *http.Request) app.Actor

// NewHandler serves POST /api/v1/{operation} (03). Reads use POST for
// structured filters. Loopback/origin/CSRF hardening is A7; the harness
// keeps the fachliche Grenze identical to MCP below.
func NewHandler(svc *app.Service, resolve ActorResolver) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		op := r.URL.Path[len("/api/v1/"):]
		if r.Method != http.MethodPost {
			writeErr(w, &domain.AppError{Code: domain.ErrInvalidInput, Message: "POST required"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			writeErr(w, domain.InvalidInput("body", "cannot read request body"))
			return
		}
		params := map[string]any{}
		if len(body) > 0 {
			dec := json.NewDecoder(bytes.NewReader(body))
			if err := dec.Decode(&params); err != nil {
				writeErr(w, domain.InvalidInput("params", "request body must be a JSON object"))
				return
			}
		}
		actor := resolve(r)
		env, aerr := svc.Dispatch(app.Request{OperationID: op, Actor: actor, Params: params})
		if aerr != nil {
			writeErr(w, aerr)
			return
		}
		writeJSON(w, http.StatusOK, env)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, e *domain.AppError) {
	writeJSON(w, e.Code.HTTPStatus(), e)
}

// ErrorBody is the MCP-side fachliches Fehlerobjekt (same shape as HTTP).
type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Field     string `json:"field,omitempty"`
	Retryable bool   `json:"retryable"`
	IsError   bool   `json:"isError"`
}
