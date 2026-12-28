package speedtest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/duration"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type timeseriesRepoStub struct {
	stats  []results.Stat
	err    error
	period time.Duration
}

func (s *timeseriesRepoStub) Timeseries(
	_ context.Context,
	period time.Duration,
) ([]results.Stat, error) {
	s.period = period
	return s.stats, s.err
}

func TestTimeseriesHandlerSamplesResults(t *testing.T) {
	stats := make([]results.Stat, maxTimeseriesPoints*3)
	for i := range stats {
		stats[i].Download = new(int64(i))
		stats[i].CreatedAt = time.Unix(int64(i), 0)
	}
	repo := &timeseriesRepoStub{stats: stats}
	got, err := (&timeseriesHandler{repo: repo}).Handler()(
		testContext(t),
		TimeseriesRequest{Period: duration.StringDuration(-time.Second)},
	)
	require.NoError(t, err)
	require.Len(t, *got, maxTimeseriesPoints)
	assert.Equal(t, -time.Second, repo.period)
	assert.Equal(t, stats[0].CreatedAt, (*got)[0].CreatedAt)
	assert.Equal(t, stats[0].Download, (*got)[0].Download)
	assert.Equal(t, stats[len(stats)-1].CreatedAt, (*got)[len(*got)-1].CreatedAt)
	assert.Equal(t, stats[len(stats)-1].Download, (*got)[len(*got)-1].Download)
	for i := 1; i < len(*got); i++ {
		assert.True(t, (*got)[i].CreatedAt.After((*got)[i-1].CreatedAt))
		assert.Equal(t, (*got)[i].CreatedAt.Unix(), *(*got)[i].Download)
	}
}

func TestTimeseriesHandlerKeepsSmallResultsAndDefaultsPeriod(t *testing.T) {
	stats := []results.Stat{{Download: new(int64(42))}, {Upload: new(int64(5))}}
	repo := &timeseriesRepoStub{stats: stats}
	got, err := (&timeseriesHandler{repo: repo}).Handler()(testContext(t), TimeseriesRequest{})
	require.NoError(t, err)
	assert.Equal(t, 24*time.Hour, repo.period)
	assert.Equal(t, []Stat{{Download: new(int64(42))}, {Upload: new(int64(5))}}, *got)
}

func TestTimeseriesHandlerReturnsRepositoryError(t *testing.T) {
	want := errors.New("repository failed")
	_, err := (&timeseriesHandler{repo: &timeseriesRepoStub{err: want}}).Handler()(
		testContext(t),
		TimeseriesRequest{},
	)
	assert.ErrorIs(t, err, want)
}
