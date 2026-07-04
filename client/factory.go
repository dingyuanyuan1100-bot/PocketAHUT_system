package client

import (
	"context"
	"net/http"
)

type ClientFactory struct {
	sharedTransport *http.Transport
	mailGateway     MailGateway
}

func NewClientFactory(sharedTransport *http.Transport) (*ClientFactory, error) {
	mailGateway, err := NewMailClient()
	if err != nil {
		return nil, err
	}

	return &ClientFactory{
		sharedTransport: sharedTransport,
		mailGateway:     mailGateway,
	}, nil
}

func (f *ClientFactory) SharedTransport() *http.Transport {
	if f == nil {
		return nil
	}

	return f.sharedTransport
}

func (f *ClientFactory) NewDormClient() DormClient {
	return NewDormClient(f.SharedTransport())
}

func (f *ClientFactory) NewLaundryClient() LaundryClient {
	return NewLaundryClient(f.SharedTransport())
}

func (f *ClientFactory) NewElectricityClient() *ElectricityClient {
	client := NewElectricityClient(f.SharedTransport())
	return &client
}

func (f *ClientFactory) NewClassroomClient() ClassroomClient {
	return NewClassroomClient(f.SharedTransport())
}

func (f *ClientFactory) NewVpnCasClient() *VpnCasClient {
	return NewVpnCasClient(f.SharedTransport())
}

func (f *ClientFactory) NewJwxtClient() *JwxtClient {
	return NewJwxtClient(f.SharedTransport())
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
