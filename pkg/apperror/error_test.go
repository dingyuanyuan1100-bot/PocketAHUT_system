package apperror

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/domye/campus/pkg/operationoutcome"

	"github.com/stretchr/testify/require"
)

func TestErrorCatalogEntriesAreValid(t *testing.T) {
	require.NotEmpty(t, errorCatalog)
	seen := make(map[ErrorCode]bool, len(errorCatalog))
	for code, sem := range errorCatalog {
		require.Falsef(t, seen[code], "duplicate catalog key: %s", code)
		seen[code] = true
		require.GreaterOrEqual(t, sem.HTTPStatus, 400)
		require.Less(t, sem.HTTPStatus, 600)
		require.NotEmpty(t, sem.Class)
	}
}

func TestUnknownErrorCodeFailsClosed(t *testing.T) {
	sem, ok := Semantics(ErrorCode("NOT_REGISTERED"))
	require.False(t, ok)
	require.Equal(t, http.StatusInternalServerError, sem.HTTPStatus)
	require.Equal(t, ErrorClassInternal, sem.Class)
	require.Equal(t, http.StatusInternalServerError, CodeToHTTPStatus(ErrorCode("NOT_REGISTERED")))
}

func TestLoginFailedTransportContract(t *testing.T) {
	sem, ok := Semantics(ErrCodeLoginFailed)
	require.True(t, ok)
	require.Equal(t, http.StatusBadRequest, sem.HTTPStatus)
	require.Equal(t, ErrorClassAuth, sem.Class)
}

// SessionExhausted 表示上游（教务/宿舍/VPN）会话失效，而不是 App 登录态失效。
// 它必须落在 upstream 分类：若被归入 auth，客户端会误清空 App 会话并登出。
func TestSessionExhaustedIsUpstreamNotAuth(t *testing.T) {
	appErr := SessionExhausted()
	require.Equal(t, ErrCodeUpstreamSessionExhausted, appErr.Code)
	require.Equal(t, ErrorClassUpstream, Classify(appErr.Code))
	require.NotEqual(t, ErrorClassAuth, Classify(appErr.Code))
}

func TestHTTPStatusFallbacksRemainGeneric(t *testing.T) {
	require.Equal(t, ErrCodeBadRequest, HTTPStatusToErrorCode(http.StatusBadRequest))
	require.Equal(t, ErrCodeUnauthorized, HTTPStatusToErrorCode(http.StatusUnauthorized))
	require.Equal(t, ErrCodeForbidden, HTTPStatusToErrorCode(http.StatusForbidden))
	require.Equal(t, ErrCodeNotFound, HTTPStatusToErrorCode(http.StatusNotFound))
	require.Equal(t, ErrCodeRateLimited, HTTPStatusToErrorCode(http.StatusTooManyRequests))
	require.Equal(t, ErrCodeInternal, HTTPStatusToErrorCode(http.StatusBadGateway))
}

func TestEveryDeclaredErrorCodeIsInExhaustiveSet(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, filepath.Join(filepath.Dir(file), "error.go"), nil, 0)
	require.NoError(t, err)

	declared := map[ErrorCode]struct{}{}
	ast.Inspect(parsed, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok || spec.Type == nil || len(spec.Values) != 1 || len(spec.Names) != 1 {
			return true
		}
		ident, ok := spec.Type.(*ast.Ident)
		if !ok || ident.Name != "ErrorCode" {
			return true
		}
		lit, ok := spec.Values[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		value, err := strconv.Unquote(lit.Value)
		require.NoError(t, err)
		declared[ErrorCode(value)] = struct{}{}
		return true
	})

	exhaustive := map[ErrorCode]struct{}{}
	for code := range errorCatalog {
		exhaustive[code] = struct{}{}
	}
	require.Equal(t, declared, exhaustive, "every ErrorCode constant declared in error.go must be admitted to the catalog")
}

func TestOperationalFallbackCompatibility(t *testing.T) {
	require.Equal(t, ErrorClassMonitor, Classify(ErrCodeCaptchaRequired))
	require.Equal(t, ErrorClassMonitor, Classify(ErrorCode("FUTURE_UNKNOWN_CODE")))
}

func TestUpstreamEffectUnknownSemantics(t *testing.T) {
	sem, ok := Semantics(ErrCodeUpstreamEffectUnknown)
	require.True(t, ok)
	require.Equal(t, http.StatusBadGateway, sem.HTTPStatus)
	require.Equal(t, ErrorClassUpstream, sem.Class)

	cause := operationoutcome.MarkEffectUnknown(errors.New("response lost"))
	appErr := WrapUpstreamOutcome("提交失败", cause)
	require.Equal(t, ErrCodeUpstreamEffectUnknown, appErr.Code)
	require.Equal(t, http.StatusBadGateway, appErr.HTTPStatus)
	require.Contains(t, appErr.Message, "勿直接重复提交")
}

func TestWrapUpstreamOutcomeKeepsOrdinaryFailureOrdinary(t *testing.T) {
	appErr := WrapUpstreamOutcome("查询失败", errors.New("provider rejected"))
	require.Equal(t, ErrCodeUpstreamError, appErr.Code)
}

func TestUpstreamPartialResultSemantics(t *testing.T) {
	sem, ok := Semantics(ErrCodeUpstreamPartialResult)
	require.True(t, ok)
	require.Equal(t, http.StatusBadGateway, sem.HTTPStatus)
	require.Equal(t, ErrorClassUpstream, sem.Class)
}

// TestAppErrorTypedNilIsSafe typed-nil 的 *AppError 不应让 errors.Is / Error() 崩溃。
// 回归：业务层把「成功」写成 `return (*AppError)(nil)` 时，errors.Is 会调用 Unwrap
// 并解引用 nil 接收者。
func TestAppErrorTypedNilIsSafe(t *testing.T) {
	var appErr *AppError

	require.NotPanics(t, func() { _ = appErr.Error() })
	require.NotPanics(t, func() {
		require.False(t, errors.Is(appErr, errors.New("target")))
	})
	require.Nil(t, appErr.Unwrap())
}
