package config

import (
	"context"
	"errors"
	"testing"

	"github.com/italypaleale/francis/actor"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoricalWeatherStatusHandler(t *testing.T) {
	listErr := errors.New("list failed")
	for _, tt := range []struct {
		name string
		job  actor.JobInfo
		err  error
	}{
		{name: "returns status", job: actor.JobInfo{JobID: "job-1", Method: "backfill", Status: actor.JobStatusActive}},
		{name: "propagates missing job", err: echo.ErrNotFound},
		{name: "propagates client error", err: listErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &backfillStatusStub{job: tt.job, err: tt.err}
			c := testContext(t)
			ctx := context.WithValue(c.Request().Context(), backfillContextKey{}, "request value")
			c.SetRequest(c.Request().WithContext(ctx))
			got, err := (&historicalWeatherStatusHandler{client: client}).Handler()(c, nil)
			assert.ErrorIs(t, err, tt.err)
			require.NotNil(t, client.ctx)
			assert.Equal(t, "request value", client.ctx.Value(backfillContextKey{}))
			if tt.err != nil {
				assert.Nil(t, got)
			} else {
				require.NotNil(t, got)
				assert.Equal(t, tt.job, *got)
			}
		})
	}
}

type backfillStatusStub struct {
	ctx context.Context
	job actor.JobInfo
	err error
}

func (s *backfillStatusStub) BackfillStatus(ctx context.Context) (actor.JobInfo, error) {
	s.ctx = ctx
	return s.job, s.err
}
