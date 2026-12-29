package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLiteralInput(t *testing.T) {
	v := NewValidator()
	for _, pw := range []string{"abcdefgh", "ABCDEFG1", "abcdefg1", "Abcdefgh", "Aa1", "Aa1" + strings.Repeat("x", 70)} {
		require.Error(t, v.Validate.Var(pw, "password_secure"))
	}
	var in struct {
		Password string `json:"password" validate:"password_secure"`
		URL      string `json:"url" validate:"url"`
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{"password":"Aa1<tag>&","url":"https://example.com/?a=1&b=2"}`))
	require.NoError(t, NewBinder(v).BindJSON(c, &in))
	require.Equal(t, "Aa1<tag>&", in.Password)
	require.Equal(t, "https://example.com/?a=1&b=2", in.URL)
}
