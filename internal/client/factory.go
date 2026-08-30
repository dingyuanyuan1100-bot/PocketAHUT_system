package client

import (
	"context"
	"net/http"
	"time"

	"github.com/go-resty/resty/v2"
)

type ClientFactory struct {
	sharedTransport *http.Transport
	mailGateway     MailGateway
	proxyURL        string
}

func NewClientFactory(sharedTransport *http.Transport, proxyURL string) (*ClientFactory, error) {
	mailGateway, err := NewMailClient()
	if err != nil {
		return nil, err
	}

	return &ClientFactory{
		sharedTransport: sharedTransport,
		mailGateway:     mailGateway,
		proxyURL:        proxyURL,
	}, nil
}

func (f *ClientFactory) SharedTransport() *http.Transport {
	if f == nil {
		return nil
	}

	return f.sharedTransport
}

func (f *ClientFactory) NewDormClient() DormClient {
	return NewDormClient(f.SharedTransport(), f.proxyURL)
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

func (f *ClientFactory) NewClassroomClient() ClassroomClient {
	return NewClassroomClient(f.SharedTransport(), f.proxyURL)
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
	return NewWiseClient(f.SharedTransport(), f.proxyURL)
}

func (f *ClientFactory) NewCasClient(loginURL string) *CasClient {
	return NewCasClient(f.SharedTransport(), loginURL)
}

func (f *ClientFactory) MailClient() MailGateway {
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
