package speedtest

import (
	"context"
	"fmt"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/audit"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/weather"
	"github.com/italypaleale/francis/actor"
	"github.com/italypaleale/francis/builtin/ratelimit"
	"github.com/italypaleale/francis/builtin/workflow"
	"github.com/italypaleale/francis/host/local"
)

type RegisterActorOpts struct {
	Host         *local.Host
	WorkflowRepo workflowRepo
	Schedule     string
	Runner       testRunner
	Lister       lister
	Notifier     notifier
	Weather      weather.Provider
	Logger       audit.Logger
}

func RegisterActor(
	opts RegisterActorOpts,
) (*workflow.WorkflowService, *ratelimit.RateLimit, error) {
	workflow, err := buildWorkflow(WorkflowOpts{
		Host:     opts.Host,
		Runner:   opts.Runner,
		Repo:     opts.WorkflowRepo,
		Notifier: opts.Notifier,
		Weather:  opts.Weather,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("build workflow: %w", err)
	}
	if err := opts.Host.RegisterBuiltInActor(workflow); err != nil {
		return nil, nil, fmt.Errorf("register workflow: %w", err)
	}

	if err := opts.Host.RegisterSingletonActor(
		Actor,
		func(actorID string, service *actor.Service) actor.Actor {
			return &serverListerActor{
				client: actor.NewActorClient[serverListerState](Actor, actorID, service),
				lister: opts.Lister,
			}
		},
	); err != nil {
		return nil, nil, fmt.Errorf("register server lister: %w", err)
	}

	runLimiter, err := ratelimit.New(
		"run",
		ratelimit.WithPer(time.Minute),
		ratelimit.WithRate(3),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("init run limiter: %w", err)
	}
	if err := opts.Host.RegisterBuiltInActor(runLimiter); err != nil {
		return nil, nil, fmt.Errorf("register run limiter: %w", err)
	}

	return workflow.Service(opts.Host.Service()), runLimiter, nil
}

func RegisterCronjob(host *local.Host, c runClient, schedule string, logger audit.Logger) error {
	job, err := newTestCronjob(c, schedule, logger)
	if err != nil {
		return fmt.Errorf("build cronjob: %w", err)
	}
	if err := host.RegisterBuiltInActor(job); err != nil {
		return fmt.Errorf("register speedtest cronjob: %w", err)
	}
	return nil
}

type serverListerState struct {
	Envelope *ServerEnvelope
}

type lister interface {
	ListServers(ctx context.Context) (ServerEnvelope, error)
}

type serverListerActor struct {
	client actor.Client[serverListerState]
	lister lister
}

const (
	Actor       = "server-lister"
	ListServers = "list-servers"
)

func (s *serverListerActor) Invoke(
	ctx context.Context,
	method string,
	_ actor.Envelope,
) (any, error) {
	switch method {
	case ListServers:
		return s.invokeListServers(ctx)
	default:
		return nil, fmt.Errorf("unknown method %s", method)
	}
}

func (s *serverListerActor) invokeListServers(ctx context.Context) ([]Server, error) {
	state, err := s.client.GetState(ctx)
	if err != nil {
		return nil, fmt.Errorf("get lister state: %w", err)
	}

	if state.Envelope != nil {
		if !state.Envelope.Timestamp.Before(time.Now().Add(-time.Minute * 30)) {
			return state.Envelope.Servers, nil
		}
	}

	envelope, err := s.lister.ListServers(ctx)
	if err != nil {
		return nil, err
	}

	state.Envelope = &envelope
	if err := s.client.SetState(ctx, state, nil); err != nil {
		return nil, fmt.Errorf("store lister state: %w", err)
	}

	return state.Envelope.Servers, nil
}
