package transport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DawnKosmos/bybit-go5/marketdata/app"
	"github.com/DawnKosmos/bybit-go5/marketdata/domain"
)

func testService() *app.Service {
	ts, _ := domain.ParseUTC("2026-01-01T00:00:00Z")
	return app.NewService(app.FixtureClock{T: ts})
}

func readerActor() app.Actor {
	return app.Actor{ID: "actor_reader", Rights: map[string]bool{"read": true, "fetch": true}}
}

func TestCapabilitiesParityHTTPMCP(t *testing.T) {
	svc := testService()
	bridge := MCPBridge{Svc: svc}
	res := bridge.Call(readerActor(), "capabilities_list", map[string]any{})
	if res.Error != nil {
		t.Fatalf("MCP capabilities_list: %+v", res.Error)
	}
	caps, ok := res.Envelope.Result.(app.CapabilitiesResult)
	if !ok {
		t.Fatalf("result type %T", res.Envelope.Result)
	}
	if len(caps.Items) != len(svc.Registry.Order) {
		t.Fatalf("items=%d registry=%d", len(caps.Items), len(svc.Registry.Order))
	}
	if res.Envelope.Timestamp != "2026-01-01T00:00:00Z" {
		t.Errorf("fixture clock timestamp = %q", res.Envelope.Timestamp)
	}

	// Same request over HTTP must return the same fachliche payload.
	handler := NewHandler(svc, func(r *http.Request) app.Actor { return readerActor() })
	srv := httptest.NewServer(handler)
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/v1/capabilities_list", "application/json", bytes.NewBufferString(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("HTTP status %d", resp.StatusCode)
	}
	var env app.Envelope
	var raw struct {
		Result struct {
			Items []app.CapabilityItem `json:"items"`
		} `json:"result"`
	}
	body := &bytes.Buffer{}
	if _, err := body.ReadFrom(resp.Body); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if len(raw.Result.Items) != len(caps.Items) {
		t.Fatalf("HTTP items=%d MCP items=%d (parity)", len(raw.Result.Items), len(caps.Items))
	}
	for i := range caps.Items {
		if raw.Result.Items[i] != caps.Items[i] {
			t.Errorf("item %d differs HTTP %+v MCP %+v", i, raw.Result.Items[i], caps.Items[i])
		}
	}
	_ = time.Now // keep time import parity documentation-free
}

func TestUnknownFieldRejectedBothTransports(t *testing.T) {
	svc := testService()
	bridge := MCPBridge{Svc: svc}
	res := bridge.Call(readerActor(), "capabilities_list", map[string]any{"bogusField": 1})
	if res.Error == nil || res.Error.Code != "INVALID_INPUT" {
		t.Fatalf("MCP unknown field: %+v", res.Error)
	}
	srv := httptest.NewServer(NewHandler(svc, func(r *http.Request) app.Actor { return readerActor() }))
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/v1/capabilities_list", "application/json", bytes.NewBufferString(`{"bogusField":1}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 {
		t.Fatalf("HTTP status=%d want 400", resp.StatusCode)
	}
	var e domain.AppError
	if err := json.NewDecoder(resp.Body).Decode(&e); err != nil {
		t.Fatal(err)
	}
	if e.Code != domain.ErrInvalidInput {
		t.Fatalf("HTTP code=%s want INVALID_INPUT", e.Code)
	}
}

func TestForbiddenWithoutEffectAndUnauthenticated(t *testing.T) {
	svc := testService()
	bridge := MCPBridge{Svc: svc}
	noRights := app.Actor{ID: "actor_none", Rights: map[string]bool{}}
	res := bridge.Call(noRights, "capabilities_list", map[string]any{})
	if res.Error == nil || res.Error.Code != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %+v", res.Error)
	}
	if res.Envelope.Result != nil {
		t.Fatal("forbidden call must have no result/effect")
	}
	res = bridge.Call(app.Actor{}, "capabilities_list", map[string]any{})
	if res.Error == nil || res.Error.Code != "UNAUTHENTICATED" {
		t.Fatalf("expected UNAUTHENTICATED, got %+v", res.Error)
	}
}

func TestUnimplementedOperationUnavailable(t *testing.T) {
	svc := testService()
	bridge := MCPBridge{Svc: svc}
	actor := readerActor() // has fetch right; fetch_start is A4 (not implemented)
	res := bridge.Call(actor, "fetch_start", map[string]any{
		"planId": "plan_1", "planHash": "abc", "idempotencyKey": "k1",
	})
	if res.Error == nil || res.Error.Code != "UNAVAILABLE" {
		t.Fatalf("expected UNAVAILABLE, got %+v", res.Error)
	}
	// Missing required field wins over availability (schema gate first).
	res = bridge.Call(actor, "fetch_start", map[string]any{"planId": "plan_1"})
	if res.Error == nil || res.Error.Code != "INVALID_INPUT" {
		t.Fatalf("expected INVALID_INPUT, got %+v", res.Error)
	}
	// Unknown operation.
	res = bridge.Call(actor, "nope_op", map[string]any{})
	if res.Error == nil || res.Error.Code != "INVALID_INPUT" {
		t.Fatalf("expected INVALID_INPUT for unknown op, got %+v", res.Error)
	}
}
