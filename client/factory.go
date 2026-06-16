package client

import (
	"net/http"
	"time"
)

type ClientFactory struct {
	sharedTransport *http.Transport
}

func NewClientFactory() *ClientFactory {
	return &ClientFactory{
		sharedTransport: newSharedTransport(),
	}

}

func newSharedTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		IdleConnTimeout:     90 * time.Second,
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

func (f *ClientFactory) NewJwxtClient() JwxtClient {
	return NewJwxtClient(f.SharedTransport())
}
