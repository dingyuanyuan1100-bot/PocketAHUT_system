package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/domye/campus/config"
	"github.com/domye/campus/controller"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func ensureRouterTestConfig() {
	config.SetForTesting(config.Config{
		App:  config.AppConfig{ConfigVersion: "test", GinMode: gin.TestMode, Port: 3000},
		Auth: config.AuthConfig{JWTSecret: "router-test-jwt", AdminSecret: "router-test-admin"},
	})
}

func testRouterDependencies() Dependencies {
	return Dependencies{
		DormHandler:         controller.NewDormHandler(nil),
		LaundryHandler:      controller.NewLaundryHandler(nil),
		ElectricityHandler:  controller.NewElectricityHandler(nil),
		ClassroomHandler:    controller.NewClassroomHandler(nil),
		JwxtHandler:         controller.NewJwxtHandler(nil),
		NewsHandler:         controller.NewNewsHandler(nil),
		StatsHandler:        controller.NewStatsHandler(nil),
		CanteenHandler:      controller.NewCanteenHandler(nil),
		UserHandler:         controller.NewUserHandler(nil, nil, nil),
		EmailVerifyHandler:  controller.NewEmailVerifyHandler(nil),
		AuthHandler:         controller.NewAuthHandler(nil),
		NotificationHandler: controller.NewNotificationHandler(nil),
		CommentHandler:      controller.NewCommentHandler(nil),
		TaskHandler:         controller.NewTaskHandler(),
	}
}

func setBusinessRouters(r *gin.Engine, deps Dependencies) {
	SetStatsRouter(r, deps.StatsHandler)
	SetNewsRouter(r, deps.NewsHandler)
	SetClassroomRouter(r, deps.ClassroomHandler)
	SetLaundryRouter(r, deps.LaundryHandler)
	SetJwxtRouter(r, deps.JwxtHandler)
	SetUserRouter(r, deps.UserHandler)
	SetEmailVerifyRouter(r, deps.EmailVerifyHandler)
	SetAuthRouter(r, deps.AuthHandler)
	SetDormRouter(r, deps.DormHandler)
	SetElectricityRouter(r, deps.ElectricityHandler)
	SetCanteenRouter(r, deps.CanteenHandler)
	SetNotificationRouter(r, deps.NotificationHandler)
	SetCommentRouter(r, deps.CommentHandler)
	SetTaskRouter(r, deps.TaskHandler)
}

func routeSet(routes gin.RoutesInfo) map[string]bool {
	got := make(map[string]bool, len(routes))
	for _, r := range routes {
		got[r.Method+" "+r.Path] = true
	}
	return got
}

func TestBusinessRoutersRegisterRepresentativeRoutes(t *testing.T) {
	ensureRouterTestConfig()
	gin.SetMode(gin.TestMode)
	r := gin.New()

	setBusinessRouters(r, testRouterDependencies())

	got := routeSet(r.Routes())
	for _, want := range []string{
		"GET /news",
		"GET /news/article",
		"GET /classroom/free",
		"GET /laundry",
		"GET /jwxt/grades",
		"GET /electricity/buildings",
		"GET /electricity/balance",
		"POST /auth/email-verification-codes",
		"POST /auth/password/reset/send-code",
		"POST /user/register",
		"POST /user/token/refresh",
		"POST /user/sys/bind",
		"GET /admin/stats/summary",
		"GET /canteen/dishes",
		"GET /notification/latest",
		"POST /canteen/window/:id/comments",
		"GET /user/tasks",
	} {
		require.True(t, got[want], "missing route %s", want)
	}
}

func TestUserLogoutDoesNotRequireAccessToken(t *testing.T) {
	ensureRouterTestConfig()
	gin.SetMode(gin.TestMode)
	r := gin.New()

	SetUserRouter(r, controller.NewUserHandler(nil, nil, nil))

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/user/logout", strings.NewReader("{"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), `"code":400`)
}

func TestSetEmailVerifyRouterSkipsNilHandler(t *testing.T) {
	ensureRouterTestConfig()
	gin.SetMode(gin.TestMode)
	r := gin.New()

	SetEmailVerifyRouter(r, nil)

	require.Empty(t, r.Routes())
}
