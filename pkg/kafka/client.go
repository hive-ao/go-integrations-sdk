// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Config is a Kafka cluster connection configuration. There is no field for
// a tunnel/proxy — this package always dials BootstrapServers directly; how
// those addresses become reachable (e.g. an SSH tunnel already running
// locally) is the caller's concern, not this package's.
type Config struct {
	// BootstrapServers are the initial broker addresses to connect to
	// (host:port), e.g. []string{"localhost:9092"}.
	BootstrapServers []string
	// ClientID identifies this client to the brokers. Optional.
	ClientID string
	// TimeoutSeconds bounds every call made through Client. Defaults to 30
	// when zero.
	TimeoutSeconds int
}

// Client is a read-only Kafka client. It exposes only typed lookup functions
// for cluster/topic/consumer-group metadata and a group-less record fetch —
// no produce, no topic/config mutation, and no consumer-group join or offset
// commit is provided by this package.
type Client struct {
	bootstrapServers []string
	clientID         string
	timeout          time.Duration

	cl  *kgo.Client
	adm *kadm.Client
}

// NewClient builds a Kafka client connected to cfg.BootstrapServers. The
// returned Client owns a persistent connection pool; call Close when done.
func NewClient(cfg Config) (*Client, error) {
	if len(cfg.BootstrapServers) == 0 {
		return nil, &APIError{Op: "new client", Err: fmt.Errorf("BootstrapServers는 필수입니다")}
	}

	opts := []kgo.Opt{kgo.SeedBrokers(cfg.BootstrapServers...)}
	if cfg.ClientID != "" {
		opts = append(opts, kgo.ClientID(cfg.ClientID))
	}

	cl, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, &APIError{Op: "new client", Err: err}
	}

	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		bootstrapServers: cfg.BootstrapServers,
		clientID:         cfg.ClientID,
		timeout:          timeout,
		cl:               cl,
		adm:              kadm.NewClient(cl),
	}, nil
}

// Close releases the client's connections. Safe to call once after all
// other calls have returned.
func (c *Client) Close() {
	c.cl.Close()
}

// withTimeout returns a context bounded by the client's configured timeout,
// mirroring pkg/grafana's http.Client.Timeout — callers do not manage
// deadlines themselves.
func (c *Client) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.timeout)
}
