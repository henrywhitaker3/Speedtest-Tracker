package speedtest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientListServersWithRuntime(t *testing.T) {
	servers := []Server{{ID: 1, Name: "First"}, {ID: 2, Name: "Second"}}
	provider := &callerStub{
		serverLists: []ServerEnvelope{{Servers: servers, Timestamp: time.Now()}},
	}
	host := serverListerHost(t, provider)
	client := NewClient(host.Service())

	for range 2 {
		got, err := client.ListServers(t.Context())
		require.NoError(t, err)
		assert.Equal(t, servers, got)
	}
	assert.Equal(t, 1, provider.listServersCalls)
}

func TestClientListServersRuntimeError(t *testing.T) {
	provider := &callerStub{listServersErrors: []error{errors.New("server listing failed")}}
	host := serverListerHost(t, provider)
	client := NewClient(host.Service())

	_, err := client.ListServers(context.Background())
	require.ErrorContains(t, err, "server listing failed")
}
