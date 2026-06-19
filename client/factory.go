package client

import (
	"net/http"
)

type ClientFactory struct {
	sharedTransport *http.Transport
}

func NewClientFactory(sharedTransport *http.Transport) *ClientFactory {
	return &ClientFactory{
		sharedTransport: sharedTransport,
	}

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

func (f *ClientFactory) NewJwxtClient() JwxtClient {
	return NewJwxtClient(f.SharedTransport())
}
