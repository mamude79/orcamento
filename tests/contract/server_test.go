package contract

import (
	"log/slog"
	"net/http/httptest"
	"testing"

	apphttp "orcamento/internal/http"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(apphttp.NewRouter(slog.Default()))
	t.Cleanup(server.Close)
	return server
}
