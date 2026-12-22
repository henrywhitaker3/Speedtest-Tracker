package weather

import (
	"context"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/testutils"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/actor"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientBackfillWithRuntime(t *testing.T) {
	repo := &blockingBackfillRepo{started: make(chan struct{}), release: make(chan struct{})}
	host := testutils.Host(
		t,
		testutils.WithActor(Actor, func(id string, service *actor.Service) actor.Actor {
			return &historicalActor{
				client: actor.NewActorClient[historicalActorState](Actor, id, service),
				repo:   repo,
			}
		}),
	)
	defer close(repo.release)
	client := NewClient(host.Service(), host.Service())
	ctx := t.Context()

	_, err := client.BackfillStatus(ctx)
	assert.ErrorIs(t, err, echo.ErrNotFound)
	id, created, err := client.Backfill(ctx)
	require.NoError(t, err)
	assert.True(t, created)
	assert.NotEmpty(t, id)

	select {
	case <-repo.started:
	case <-time.After(10 * time.Second):
		t.Fatal("backfill did not start")
	}

	duplicateID, created, err := client.Backfill(ctx)
	require.NoError(t, err)
	assert.False(t, created)
	assert.Equal(t, id, duplicateID)

	job, err := client.BackfillStatus(ctx)
	require.NoError(t, err)
	assert.Equal(t, id, job.JobID)
	assert.Equal(t, Actor, job.ActorType)
	assert.Equal(t, actor.SingletonActorID, job.ActorID)
	assert.Equal(t, Backfill, job.Method)
}

type blockingBackfillRepo struct {
	started chan struct{}
	release chan struct{}
}

func (r *blockingBackfillRepo) WithoutWeather(
	ctx context.Context,
) (map[uuid.UUID]time.Time, error) {
	close(r.started)
	select {
	case <-r.release:
		return nil, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (*blockingBackfillRepo) Store(context.Context, []Weather) error {
	return nil
}
