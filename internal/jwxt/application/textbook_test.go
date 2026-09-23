package application

import (
	"errors"
	"testing"

	"github.com/domye/campus/pkg/apperror"
	extSysUserDB "github.com/domye/campus/storage/database/extsysuser"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/stretchr/testify/require"
)

// textbookHTML 构造符合 ParseJwxtTextbooksBytes 的教材确认页 HTML（Nsb_table 下至少 11 列）。
func textbookHTML(rows ...string) string {
	h := `<table class="Nsb_table"><tr><th>课程编号</th><th>课程名称</th><th>ISBN</th><th>教材名称</th><th>版次</th><th>出版社</th><th>备注</th><th>教师</th><th>院系</th><th>征订状态</th><th>x</th></tr>`
	for _, r := range rows {
		h += r
	}
	return h + `</table>`
}

// TestGetJwxtTextbooks_CacheHit 缓存命中直接返回。
func TestGetJwxtTextbooks_CacheHit(t *testing.T) {
	g := &stubJwxtGateway{}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: nil, textbooks: []JwxtTextbookItem{{TextbookName: "高数教材"}}}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	items, err := svc.GetJwxtTextbooks(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTextbookRequest{Xnxqid: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "高数教材", items[0].TextbookName)
	require.Equal(t, int64(0), g.doCalls.Load(), "缓存命中不应请求教务")
}

// TestGetJwxtTextbooks_FullChain 缓存 miss → 教务请求 → 解析 → 回填缓存。
func TestGetJwxtTextbooks_FullChain(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			require.Equal(t, "POST", method)
			require.Equal(t, "/nxsjc/xsjcqr", path)
			return []byte(textbookHTML(
				`<tr><td>C001</td><td>高等数学</td><td>978-7-000-00000-0</td><td>高等数学教材</td><td>第3版</td><td>高教社</td><td></td><td>张三</td><td>理学院</td><td>已征订</td><td></td></tr>`,
			)), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	items, err := svc.GetJwxtTextbooks(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTextbookRequest{Xnxqid: "2026-2027-1"})
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, "高等数学教材", items[0].TextbookName)
	require.Equal(t, "已征订", items[0].OrderStatus)
	require.Equal(t, int64(1), cache.setCalls.Load())
}

// TestGetJwxtTextbooks_Empty 教务返回空数据时报 INTERNAL_ERROR（教材数据为空）。
func TestGetJwxtTextbooks_Empty(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return []byte(`<html>no table</html>`), "", nil
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	cache := &stubJwxtCache{getErr: errors.New("miss")}
	svc := newDirectService(g, repo, newStubSysCredRepo(), cache)

	_, err := svc.GetJwxtTextbooks(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTextbookRequest{Xnxqid: "2026-2027-1"})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeInternal, appErr.Code)
}

// TestGetJwxtTextbooks_UpstreamError 上游失败包装为 UPSTREAM_ERROR。
func TestGetJwxtTextbooks_UpstreamError(t *testing.T) {
	g := &stubJwxtGateway{
		loginCookies: map[string]string{"JSESSIONID": "s1"},
		doFunc: func(cookies map[string]string, method, path string, params map[string]string) ([]byte, string, error) {
			return nil, "", errors.New("upstream down")
		},
	}
	repo := newStubExtUserRepo()
	repo.add(&extSysUserDB.SysUser{
		UserID: "u1", SysCode: extSysUserCache.JwxtSysCode,
		Username: "20260001", Password: encryptPwd(t, "pass123"),
	})
	svc := newDirectService(g, repo, newStubSysCredRepo(), &stubJwxtCache{getErr: errors.New("miss")})

	_, err := svc.GetJwxtTextbooks(testCtx(jwxtCreds("20260001", "pass")), "u1", JwxtTextbookRequest{})
	var appErr *apperror.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, apperror.ErrCodeUpstreamError, appErr.Code)
}
