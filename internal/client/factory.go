package client

import (
	"context"
	"net/http"
	"time"

	"github.com/domye/campus/internal/credential"
	"github.com/domye/campus/internal/vpncas/cas"
	"github.com/domye/campus/pkg/mail"
	extSysUserCache "github.com/domye/campus/storage/redis/extsysuser"
	"github.com/go-resty/resty/v2"
)

type ClientFactory struct {
	sharedTransport *http.Transport
	mailGateway     mail.Gateway
	proxyURL        string
	dormBasicAuth   string
}

func NewClientFactory(sharedTransport *http.Transport, proxyURL, dormBasicAuth string) (*ClientFactory, error) {
	mailGateway, err := mail.NewGateway()
	if err != nil {
		return nil, err
	}

	return &ClientFactory{
		sharedTransport: sharedTransport,
		mailGateway:     mailGateway,
		proxyURL:        proxyURL,
		dormBasicAuth:   dormBasicAuth,
	}, nil
}

func (f *ClientFactory) SharedTransport() *http.Transport {
	if f == nil {
		return nil
	}

	return f.sharedTransport
}

func (f *ClientFactory) NewDormClient() DormClient {
	return NewDormClient(f.SharedTransport(), f.proxyURL, f.dormBasicAuth)
}

func (f *ClientFactory) NewChaoxingClient(timeout time.Duration) *ChaoxingClient {
	return NewChaoxingClient(f.SharedTransport(), f.proxyURL, timeout)
}

func (f *ClientFactory) NewLaundryClient() LaundryClient {
	return NewLaundryClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewQiekjClient() QiekjClient {
	return NewQiekjClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewJwxtClient() *JwxtClient {
	return NewJwxtClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewLibraryClient() *resty.Client {
	return NewLibraryClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewNewsClient() *resty.Client {
	return NewNewsClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewWiseClient() WiseClient {
	return NewWiseClient(f.SharedTransport())
}

// NewDpaiClient 创建安工小智（dpai）客户端；rt 非 nil 时经其传输（如智慧校园 VPN 隧道）。
func (f *ClientFactory) NewDpaiClient(rt http.RoundTripper, baseURL, accessToken, appID string) *DpaiClient {
	return NewDpaiClient(f.SharedTransport(), rt, f.proxyURL, baseURL, accessToken, appID)
}

func (f *ClientFactory) NewElectricityClient(credStore extSysUserCache.SysCredentialRepoInterface, credResolver *credential.Resolver, casLoginer cas.CASLoginer) *ElectricityClient {
	return NewElectricityClient(f.SharedTransport(), credStore, credResolver, casLoginer, f.proxyURL)
}

func (f *ClientFactory) MailClient() mail.Gateway {
	if f == nil {
		return nil
	}

	return f.mailGateway
}

func (f *ClientFactory) Close(ctx context.Context) error {
	if f == nil || f.mailGateway == nil {
		return nil
	}

	return f.mailGateway.Close(ctx)
}
