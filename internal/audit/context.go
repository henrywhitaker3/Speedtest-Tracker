package audit

import (
	"context"

	"github.com/henrywhitaker3/ctxgen"
)

func SetTarget(ctx context.Context, id any) context.Context {
	return ctxgen.WithValue(ctx, "audit_target", id)
}

func getTarget(ctx context.Context) any {
	val, ok := ctxgen.ValueOk[any](ctx, "audit_target")
	if !ok {
		return nil
	}
	return val
}
