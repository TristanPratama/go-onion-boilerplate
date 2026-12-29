package http_test

import (
	"context"
	"encoding/json"
	"go-onion-boilerplate/config"
	delivery "go-onion-boilerplate/internal/handler/http"
	"go-onion-boilerplate/internal/handler/middleware"
	"go-onion-boilerplate/internal/testutil"
	"go-onion-boilerplate/pkg/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type csrfHandlerDeps struct {
	httpCode int
	resp     utils.Response
}

func newCSRFHandlerDeps(t *testing.T) *csrfHandlerDeps {
	t.Helper()
	return &csrfHandlerDeps{}
}

func TestCSRFHandler_GetToken(t *testing.T) {
	t.Parallel()
	testutil.RunStepCases(t, []testutil.TestStepCase[*csrfHandlerDeps]{
		{
			Name: "success",
			Setup: func(d *csrfHandlerDeps) {
			},
			Exec: func(ctx context.Context, d *csrfHandlerDeps) error {
				gin.SetMode(gin.TestMode)

				router := gin.New()
				router.Use(middleware.CSRFMiddleware(config.HTTP{CSRFSecret: "32-byte-long-csrf-secret-key!!!"}))
				delivery.NewCSRFHandler(router.Group(""))

				rec := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "/csrf-token", nil)
				router.ServeHTTP(rec, req)

				d.httpCode = rec.Code
				return json.Unmarshal(rec.Body.Bytes(), &d.resp)
			},
			AssertWithDeps: func(t *testing.T, d *csrfHandlerDeps, err error) {
				require.NoError(t, err)
				require.Equal(t, http.StatusOK, d.httpCode)
				data, ok := d.resp.Data.(map[string]interface{})
				require.True(t, ok)
				token, ok := data["csrf_token"].(string)
				require.True(t, ok)
				require.NotEmpty(t, token)
			},
		},
	}, newCSRFHandlerDeps)
}
