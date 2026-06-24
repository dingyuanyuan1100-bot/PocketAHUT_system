package service

import (
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/stretchr/testify/require"
)

func TestIsDuplicateKeyError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "gorm duplicated key", err: gorm.ErrDuplicatedKey, want: true},
		{name: "mysql 1062", err: errors.New("Error 1062: Duplicate entry"), want: true},
		{name: "unique constraint", err: errors.New("UNIQUE CONSTRAINT failed: users.username"), want: true},
		{name: "non duplicate", err: errors.New("record not found"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isDuplicateKeyError(tt.err))
		})
	}
}
