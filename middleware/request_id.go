package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"runtime/debug"

	"github.com/domye/campus/pkg/constants"
	"github.com/domye/campus/pkg/strutil"
	"github.com/domye/campus/pkg/timeutil"
	"github.com/gin-gonic/gin"
)

var _bp = func() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Path != "" {
		h := sha256.Sum256([]byte(bi.Main.Path))
		return hex.EncodeToString(h[:4])
	}
	return strutil.GetRandomString(8)
}()

func RequestId() func(c *gin.Context) {
	return func(c *gin.Context) {
		id := timeutil.GetTimeString() + _bp + strutil.GetRandomString(8)
		c.Set(constants.RequestIdKey, id)
		ctx := context.WithValue(c.Request.Context(), constants.RequestIdContextKey, id)
		c.Request = c.Request.WithContext(ctx)
		c.Header(constants.RequestIdKey, id)
		c.Next()
	}
}
