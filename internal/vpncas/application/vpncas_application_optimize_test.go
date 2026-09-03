package application

import (
	"net/url"
	"testing"

	"github.com/domye/campus/internal/vpncas/cas"
	vpncasDomain "github.com/domye/campus/internal/vpncas/domain"
)

// TestBuildCasLoginURL buildCasLoginURL 回归：URL 格式 = base/protocol/hash/cas/login?service=。
func TestBuildCasLoginURL(t *testing.T) {
	casSSO, ok := vpncasDomain.VpnHashMapping["casSSO"]
	if !ok {
		t.Fatal("缺少 casSSO 映射")
	}
	service := url.QueryEscape(vpncasDomain.SsoServicePath)
	want := vpncasDomain.VpnCasBaseURL + "/" + casSSO.Protocol + "/" + casSSO.Hash +
		vpncasDomain.SsoLoginPath + "?service=" + service
	if got := cas.BuildCasLoginURL(casSSO, service); got != want {
		t.Errorf("BuildCasLoginURL() = %q, want %q", got, want)
	}
}

// TestBuildVpnURLReuseDrCom 生产 URL 拼接复用 BuildVpnURL 后输出不变（drcom 场景回归）。
func TestBuildVpnURLReuseDrCom(t *testing.T) {
	hash := vpncasDomain.DomainToVpnHash(vpncasDomain.DrComHost)
	want := vpncasDomain.VpnCasBaseURL + "/" + vpncasDomain.DrComScheme + "/" + hash + vpncasDomain.DrComVTokenLoginPath
	if got := vpncasDomain.BuildVpnURL(vpncasDomain.DrComHost, vpncasDomain.DrComVTokenLoginPath, vpncasDomain.DrComScheme); got != want {
		t.Errorf("BuildVpnURL(DrCom) = %q, want %q", got, want)
	}
}
