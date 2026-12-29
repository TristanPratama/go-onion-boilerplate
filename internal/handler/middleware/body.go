package middleware

import (
	"bytes"
	"errors"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
)

// Buffer bounded bodies before CSRF or form parsing, including chunked requests.
func BodyLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		r := c.Request
		if r.ContentLength > limit {
			c.AbortWithStatus(413)
			return
		}
		if r.Body == nil || r.Body == http.NoBody {
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(c.Writer, r.Body, limit))
		if err != nil {
			var large *http.MaxBytesError
			if errors.As(err, &large) {
				c.AbortWithStatus(413)
			} else {
				c.AbortWithStatus(400)
			}
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(data))
	}
}
