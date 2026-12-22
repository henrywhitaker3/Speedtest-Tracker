package config

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type backfillContextKey struct{}

func TestHistoricalWeatherBackfillHandler(t *testing.T) {
	dispatchErr := errors.New("dispatch failed")
	for _, tt := range []struct {
		name string
		err  error
	}{
		{name: "dispatches backfill"},
		{name: "propagates dispatch error", err: dispatchErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stub := &backfillDispatcherStub{err: tt.err}
			c := testContext(t)
			ctx := context.WithValue(c.Request().Context(), backfillContextKey{}, "request value")
			c.SetRequest(c.Request().WithContext(ctx))
			got, err := (&historicalWeatherBackfillHandler{client: stub}).Handler()(c, nil)
			assert.ErrorIs(t, err, tt.err)
			require.NotNil(t, stub.ctx)
			assert.Equal(t, "request value", stub.ctx.Value(backfillContextKey{}))
			if tt.err == nil {
				require.NotNil(t, got)
				assert.Equal(
					t,
					HistoricalWeatherBackfillResponse{JobID: "job-1", Created: true},
					*got,
				)
			} else {
				assert.Nil(t, got)
			}
		})
	}
}

type backfillDispatcherStub struct {
	ctx context.Context
	err error
}

func (s *backfillDispatcherStub) Backfill(ctx context.Context) (string, bool, error) {
	s.ctx = ctx
	return "job-1", true, s.err
}
