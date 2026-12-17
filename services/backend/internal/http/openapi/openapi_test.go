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

type stubServer struct {
	openapi.ServerInterface
}

func (stubServer) GetHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (stubServer) GetReady(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func TestGeneratedServerAndRuntimeCompile(t *testing.T) {
	swagger, err := openapi.GetSwagger()
	if err != nil {
		t.Fatalf("GetSwagger() error = %v", err)
	}
	swagger.Servers = nil // Allow httptest default Host header during validation.

	// Verify pinned runtime v1.9.0 and nethttp-middleware v1.3.1 wire cleanly with v2.8.1 output.
	var _ oapitypes.UUID
	handler := openapi.HandlerWithOptions(stubServer{}, openapi.StdHTTPServerOptions{
		Middlewares: []openapi.MiddlewareFunc{
			nethttpmw.OapiRequestValidator(swagger),
		},
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}
