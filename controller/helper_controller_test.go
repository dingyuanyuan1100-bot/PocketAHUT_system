package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domye/campus/middleware"
	"github.com/domye/campus/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type controllerResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func newControllerTestContext(method, target, body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	c.Request = req
	return c, w
}

func decodeControllerResponse(t *testing.T, w *httptest.ResponseRecorder) controllerResponse {
	t.Helper()
	var resp controllerResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp
}

func TestGetPathIntParsesPathParamAndReturnsZeroForInvalidValues(t *testing.T) {
	c, _ := newControllerTestContext(http.MethodGet, "/resource/42", "")
	c.Params = gin.Params{{Key: "id", Value: "42"}}
	require.Equal(t, 42, getPathInt(c, "id"))

	c.Params = gin.Params{{Key: "id", Value: "abc"}}
	require.Equal(t, 0, getPathInt(c, "id"))
	require.Equal(t, 0, getPathInt(c, "missing"))
}

func TestEmailVerifySendCodeRequiresAuthenticatedUserBeforeService(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/user/email-verification-codes", "")

	NewEmailVerifyHandler(nil).SendCode(c)

	// FailUnauthorized 现在返回 HTTP 401
	require.Equal(t, http.StatusUnauthorized, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, http.StatusUnauthorized, resp.Code)
}

func TestEmailVerifySendCodeReportsUninitializedService(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/user/email-verification-codes", "")
	c.Set(middleware.ContextKeyUserID, "42")

	NewEmailVerifyHandler(nil).SendCode(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 500, resp.Code)
}

func TestEmailVerifySendCodeToEmailRejectsInvalidJSONBeforeServiceCall(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/auth/email-verification-codes", "{")

	NewEmailVerifyHandler(&service.VerificationMailService{}).SendCodeToEmail(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 400, resp.Code)
	require.NotEmpty(t, resp.Message)
}

func TestEmailVerifySendCodeToEmailReportsUninitializedService(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/auth/email-verification-codes", `{"email":"user@example.com"}`)

	NewEmailVerifyHandler(nil).SendCodeToEmail(c)

	require.Equal(t, http.StatusOK, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 500, resp.Code)
}

func TestNewsGetArticleRequiresURLBeforeServiceCall(t *testing.T) {
	c, w := newControllerTestContext(http.MethodGet, "/news/article", "")

	NewNewsHandler(nil).GetArticle(c)

	// FailWithError 后 HTTP 状态码变为 400
	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, http.StatusBadRequest, resp.Code)
}

func TestAuthHandlersRejectInvalidJSONBeforeDBOrServiceCall(t *testing.T) {
	t.Run("forgot password send code", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/auth/password/reset/send-code", "{")

		NewAuthHandler(nil).ForgotPasswordSendCode(c)

		// FailWithError 后 HTTP 状态码变为 400
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
		require.NotEmpty(t, resp.Message)
	})

	t.Run("forgot password reset", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/auth/password/reset", "{")

		NewAuthHandler(nil).ForgotPasswordReset(c)

		// FailWithError 后 HTTP 状态码变为 400
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
		require.NotEmpty(t, resp.Message)
	})
}

func TestRefreshTokenRejectsInvalidJSONBeforeServiceCall(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/user/token/refresh", "{")

	RefreshToken(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 400, resp.Code)
	require.NotEmpty(t, resp.Message)
}

func TestLogoutRejectsInvalidJSONBeforeServiceCall(t *testing.T) {
	c, w := newControllerTestContext(http.MethodPost, "/user/logout", "{")

	Logout(c)

	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 400, resp.Code)
	require.NotEmpty(t, resp.Message)
}

func TestClassroomGetFreeClassroomsRejectsMissingRequiredQuery(t *testing.T) {
	c, w := newControllerTestContext(http.MethodGet, "/classroom/free?XQMC=East", "")

	NewClassroomHandler(nil).GetFreeClassrooms(c)

	// 使用 FailWithError 后 HTTP 状态码变为 400（而非旧版的 200）
	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, http.StatusBadRequest, resp.Code)
	require.NotEmpty(t, resp.Message)
}

func TestElectricityBuildingListRejectsMissingAndInvalidCampus(t *testing.T) {
	t.Run("missing xiaoqu", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodGet, "/electricity/buildings", "")

		NewElectricityHandler(nil).GetDormBuildingList(c)

		// 使用 FailWithError 后 HTTP 状态码变为 400（而非旧版的 200）
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("invalid xiaoqu", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodGet, "/electricity/buildings?xiaoqu=North", "")

		NewElectricityHandler(nil).GetDormBuildingList(c)

		// 使用 FailWithError 后 HTTP 状态码变为 400（而非旧版的 200）
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})
}

func TestAuthenticatedUserHandlersRejectInvalidUserIDBeforeServiceCall(t *testing.T) {
	// 已迁移到 FailWithError 的 handler（返回实际 HTTP 状态码）
	migratedTests := []struct {
		name   string
		target string
		call   func(*gin.Context)
	}{
		{
			name:   "electricity balance",
			target: "/electricity/balance",
			call:   NewElectricityHandler(nil).GetElectricityBalance,
		},
		{
			name:   "laundry status",
			target: "/laundry",
			call:   NewLaundryHandler(nil).GetLaundryStatusByUser,
		},
		{
			name:   "bind dorm room",
			target: "/dorm/bind",
			call:   BindDormRoom,
		},
		{
			name:   "get dorm binding",
			target: "/dorm/binding",
			call:   GetDormBinding,
		},
		{
			name:   "delete dorm binding",
			target: "/dorm/binding",
			call:   DeleteDormBinding,
		},
	}

	for _, tt := range migratedTests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := newControllerTestContext(http.MethodGet, tt.target, "")
			c.Set(middleware.ContextKeyUserID, "abc")

			tt.call(c)

			// 使用 FailWithError 后 HTTP 状态码变为 400（而非旧版的 200）
			require.Equal(t, http.StatusBadRequest, w.Code)
			resp := decodeControllerResponse(t, w)
			require.Equal(t, http.StatusBadRequest, resp.Code)
		})
	}
}

func TestDormHandlersRequireAuthenticatedUserBeforeServiceCall(t *testing.T) {
	t.Run("task info", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodGet, "/dorm/task", "")

		NewDormHandler(nil).GetDormTaskInfo(c)

		// 使用 FailWithError 后 HTTP 状态码变为 401（而非旧版的 200）
		require.Equal(t, http.StatusUnauthorized, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusUnauthorized, resp.Code)
	})

	t.Run("sign", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/dorm/sign", "")

		NewDormHandler(nil).DoDormSign(c)

		// 使用 FailWithError 后 HTTP 状态码变为 401（而非旧版的 200）
		require.Equal(t, http.StatusUnauthorized, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusUnauthorized, resp.Code)
	})
}

func TestJwxtHandlersRequireAuthenticatedUserBeforeServiceCall(t *testing.T) {
	tests := []struct {
		name   string
		target string
		call   func(*gin.Context)
	}{
		{name: "textbooks", target: "/jwxt/textbooks", call: NewJwxtHandler(nil).GetJwxtTextbooks},
		{name: "grades", target: "/jwxt/grades", call: NewJwxtHandler(nil).GetJwxtGrades},
		{name: "grade detail", target: "/jwxt/grades/detail", call: NewJwxtHandler(nil).GetJwxtGradeDetail},
		{name: "exam schedule", target: "/jwxt/exam", call: NewJwxtHandler(nil).GetJwxtExamSchedule},
		{name: "training plan", target: "/jwxt/training-plan", call: NewJwxtHandler(nil).GetJwxtTrainingPlan},
		{name: "class schedule", target: "/jwxt/course", call: NewJwxtHandler(nil).GetJwxtClassSchedule},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, w := newControllerTestContext(http.MethodGet, tt.target, "")

			tt.call(c)

			// FailUnauthorized 现在返回 HTTP 401
			require.Equal(t, http.StatusUnauthorized, w.Code)
			resp := decodeControllerResponse(t, w)
			require.Equal(t, http.StatusUnauthorized, resp.Code)
		})
	}
}

func TestJwxtGradeDetailRejectsIncompleteParamsBeforeServiceCall(t *testing.T) {
	c, w := newControllerTestContext(http.MethodGet, "/jwxt/grades/detail?jx0404id=task", "")
	c.Set(middleware.ContextKeyUserID, "42")

	NewJwxtHandler(nil).GetJwxtGradeDetail(c)

	// FailWithError 后 HTTP 状态码变为 400
	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := decodeControllerResponse(t, w)
	require.Equal(t, 400, resp.Code)
}

func TestNotificationHandlersRejectInvalidInputBeforeServiceCall(t *testing.T) {
	t.Run("create invalid json", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/admin/notification", "{")

		NewNotificationHandler(nil).Create(c)

		// FailWithError 后 HTTP 状态码变为 400
		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("create missing title", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/admin/notification", `{"content":"body"}`)

		NewNotificationHandler(nil).Create(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("create missing content", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPost, "/admin/notification", `{"title":"title"}`)

		NewNotificationHandler(nil).Create(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("update invalid id", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodPut, "/admin/notification/bad", `{"title":"title","content":"body"}`)
		c.Params = gin.Params{{Key: "id", Value: "bad"}}

		NewNotificationHandler(nil).Update(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})

	t.Run("delete invalid id", func(t *testing.T) {
		c, w := newControllerTestContext(http.MethodDelete, "/admin/notification/bad", "")
		c.Params = gin.Params{{Key: "id", Value: "bad"}}

		NewNotificationHandler(nil).Delete(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
		resp := decodeControllerResponse(t, w)
		require.Equal(t, http.StatusBadRequest, resp.Code)
	})
}
