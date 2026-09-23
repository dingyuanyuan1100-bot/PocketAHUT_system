package credential

import "github.com/domye/campus/pkg/apperror"

func errNotBound(msg string) error {
	return apperror.NewAppError(apperror.ErrCodeNotBound, msg)
}
