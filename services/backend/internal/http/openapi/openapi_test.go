package openapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	nethttpmw "github.com/oapi-codegen/nethttp-middleware"
	oapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/openapi"
)

func TestGeneratedModelsAndOpenAPIValidatorCompile(t *testing.T) {
	swagger, err := openapi.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger() error = %v", err)
	}
	swagger.Servers = nil // Allow httptest default Host header during validation.

	var _ oapitypes.UUID
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	handler := nethttpmw.OapiRequestValidator(swagger)(mux)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}
