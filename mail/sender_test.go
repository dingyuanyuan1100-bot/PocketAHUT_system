package mail

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMessageNormalizeTrimsFieldsAndDefaultsContentType(t *testing.T) {
	msg := &Message{
		To:      []string{"  user@example.com  ", " ", "admin@example.com"},
		Subject: "  hello  ",
		Body:    "  body  ",
	}

	err := msg.Normalize()

	require.NoError(t, err)
	require.Equal(t, []string{"user@example.com", "admin@example.com"}, msg.To)
	require.Equal(t, "hello", msg.Subject)
	require.Equal(t, "body", msg.Body)
	require.Equal(t, ContentTypeText, msg.ContentType)
}

func TestMessageNormalizeRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		msg  Message
		want error
	}{
		{name: "empty recipient", msg: Message{Subject: "subject", Body: "body"}, want: ErrEmptyRecipient},
		{name: "empty subject", msg: Message{To: []string{"user@example.com"}, Body: "body"}, want: ErrEmptySubject},
		{name: "empty body", msg: Message{To: []string{"user@example.com"}, Subject: "subject"}, want: ErrEmptyBody},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.msg.Normalize()

			require.ErrorIs(t, err, tt.want)
		})
	}
}

func TestMessageNormalizeRejectsUnsupportedContentType(t *testing.T) {
	msg := &Message{
		To:          []string{"user@example.com"},
		Subject:     "subject",
		Body:        "body",
		ContentType: ContentType("application/json"),
	}

	err := msg.Normalize()

	require.Error(t, err)
}
