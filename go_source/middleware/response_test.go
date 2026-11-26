package middleware

import (
	"errors"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"

	"go_source/api/common"
)

func TestResolveErrorCode(t *testing.T) {
	if got := ResolveErrorCode(nil); got != common.CodeSuccess {
		t.Fatalf("nil error should map to success, got %d", got)
	}
	if got := ResolveErrorCode(gerror.NewCode(common.ErrInvalidParam, "bad")); got != common.CodeInvalidParam {
		t.Fatalf("gerror invalid param should map to %d, got %d", common.CodeInvalidParam, got)
	}
	if got := ResolveErrorCode(gerror.NewCode(common.ErrUnauthorized, "no auth")); got != common.CodeUnauthorized {
		t.Fatalf("gerror unauthorized should map to %d, got %d", common.CodeUnauthorized, got)
	}
	if got := ResolveErrorCode(errors.New("plain")); got != common.CodeServerError {
		t.Fatalf("plain error should map to server error %d, got %d", common.CodeServerError, got)
	}
}
