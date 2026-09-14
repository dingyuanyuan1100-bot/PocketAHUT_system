package mail

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func validAccount() Account {
	return Account{Name: "a", Host: "smtp.example.com", Port: 465, Username: "u", Password: "p", From: "f@example.com", Weight: 1}
}

// TestNewPoolRejectsZeroTotalWeight 权重合计为 0 时构造失败（否则首次 Send 取模除零 panic）。
func TestNewPoolRejectsZeroTotalWeight(t *testing.T) {
	acct := validAccount()
	acct.Weight = 0

	_, err := NewPool(&Config{Accounts: []Account{acct}})

	require.Error(t, err)
	require.Contains(t, err.Error(), "权重合计")
}

// TestNewPoolAcceptsWeightedAccounts 正常配置构造成功并暴露账号名。
func TestNewPoolAcceptsWeightedAccounts(t *testing.T) {
	pool, err := NewPool(&Config{Accounts: []Account{validAccount()}})

	require.NoError(t, err)
	require.Equal(t, []string{"a"}, pool.AccountNames())
}

// TestNewPoolRejectsNilConfig 空配置不得构造出可用池。
func TestNewPoolRejectsNilConfig(t *testing.T) {
	_, err := NewPool(nil)
	require.Error(t, err)
}

// TestSendWithoutAccountsFails 无账号时发送返回明确错误而非 panic。
func TestSendWithoutAccountsFails(t *testing.T) {
	pool := &Pool{}
	err := pool.Send(context.Background(), &Message{To: []string{"a@x.com"}, Subject: "s", Body: "b"})

	require.ErrorIs(t, err, ErrNoAvailableAccount)
}
