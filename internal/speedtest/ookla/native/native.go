// Package native
package native

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/speedtest"
	native "github.com/showwin/speedtest-go/speedtest"
)

type Native struct{}

func NewProvider() (*Native, error) {
	return &Native{}, nil
}

type serverClient interface {
	FetchUserInfoContext(context.Context) (*native.User, error)
	FetchServerListContext(context.Context) (native.Servers, error)
}

func (n *Native) ListServers(ctx context.Context) (speedtest.ServerEnvelope, error) {
	return listServers(ctx, native.New())
}

func listServers(ctx context.Context, client serverClient) (speedtest.ServerEnvelope, error) {
	if _, err := client.FetchUserInfoContext(ctx); err != nil {
		return speedtest.ServerEnvelope{}, fmt.Errorf("fetch user info: %w", err)
	}

	servers, err := client.FetchServerListContext(ctx)
	if err != nil {
		return speedtest.ServerEnvelope{}, fmt.Errorf("fetch server list: %w", err)
	}

	result := speedtest.ServerEnvelope{
		Type:      "native",
		Timestamp: time.Now().UTC(),
		Servers:   make([]speedtest.Server, 0, len(servers)),
	}
	for _, server := range servers {
		parsed, err := parseServer(server)
		if err != nil {
			return speedtest.ServerEnvelope{}, err
		}
		result.Servers = append(result.Servers, parsed)
	}
	return result, nil
}

func parseServer(server *native.Server) (speedtest.Server, error) {
	id, err := strconv.Atoi(server.ID)
	if err != nil {
		return speedtest.Server{}, fmt.Errorf("parse server ID %q: %w", server.ID, err)
	}
	host, portText, err := net.SplitHostPort(server.Host)
	if err != nil {
		return speedtest.Server{}, fmt.Errorf(
			"parse server host %q: %w",
			server.Host,
			err,
		)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return speedtest.Server{}, fmt.Errorf("invalid server port %q", portText)
	}
	return speedtest.Server{
		ID:       id,
		Host:     host,
		Port:     port,
		Name:     server.Sponsor,
		Location: server.Name,
		Country:  server.Country,
	}, nil
}

func (n *Native) RunTest(ctx context.Context, server int) (results.SpeedtestOutput, error) {
	return results.SpeedtestOutput{}, fmt.Errorf("native speedtest is not implemented")
}
