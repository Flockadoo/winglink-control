package hscontrol

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAdminHandlerServesAPI: the handler behind the unix socket and
// admin_listen_addr answers the admin API without a bearer token. Reaching
// it is the credential, so it must only be mounted where only trusted
// callers can reach it. The public router never mounts it
// (TestPublicRouterOmitsAdminAPI).
func TestAdminHandlerServesAPI(t *testing.T) {
	app := createTestApp(t)
	handler := app.adminHandler()

	for _, path := range []string{"/api/v1/node", "/api/v1/user"} {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equalf(t, http.StatusOK, rec.Code, "%s body: %s", path, rec.Body.String())
	}

	// Negative: an unknown path is still a 404, not a catch-all.
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/v1/nope", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}
