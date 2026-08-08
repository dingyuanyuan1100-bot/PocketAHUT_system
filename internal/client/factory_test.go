package client

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestClientFactoryConstructors 直接构造 ClientFactory 调用各客户端构造器（不触网）。
func TestClientFactoryConstructors(t *testing.T) {
	f := &ClientFactory{proxyURL: ""}
	assert.Nil(t, f.SharedTransport())

	_ = f.NewDormClient()
	_ = f.NewChaoxingClient(time.Second)
	_ = f.NewLaundryClient()
	_ = f.NewClassroomClient()
	_ = f.NewVpnCasClient()
	_ = f.NewJwxtClient()
	_ = f.NewLibraryClient()
	_ = f.NewNewsClient()

	assert.Nil(t, f.MailClient())
	require.NoError(t, f.Close(context.Background()))
}

// TestClientFactoryNilReceiver nil 接收者上调用守卫方法返回零值不 panic。
func TestClientFactoryNilReceiver(t *testing.T) {
	var f *ClientFactory
	assert.Nil(t, f.SharedTransport())
	assert.Nil(t, f.MailClient())
	require.NoError(t, f.Close(context.Background()))
}
