// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import "context"

// Broker is a single Kafka broker in a cluster.
type Broker struct {
	NodeID int32  `json:"node_id"`
	Host   string `json:"host"`
	Port   int32  `json:"port"`
	Rack   string `json:"rack,omitempty"`
}

// ClusterInfo summarizes a Kafka cluster's brokers, controller, and topic
// count.
type ClusterInfo struct {
	ClusterID  string   `json:"cluster_id,omitempty"`
	Controller int32    `json:"controller"`
	Brokers    []Broker `json:"brokers"`
	TopicCount int      `json:"topic_count"`
}

// ClusterInfo fetches the cluster's broker list, controller node, and topic
// count.
func (c *Client) ClusterInfo(ctx context.Context) (*ClusterInfo, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	md, err := c.adm.Metadata(ctx)
	if err != nil {
		return nil, &APIError{Op: "cluster info", Err: err}
	}

	brokers := make([]Broker, len(md.Brokers))
	for i, b := range md.Brokers {
		var rack string
		if b.Rack != nil {
			rack = *b.Rack
		}
		brokers[i] = Broker{NodeID: b.NodeID, Host: b.Host, Port: b.Port, Rack: rack}
	}

	return &ClusterInfo{
		ClusterID:  md.Cluster,
		Controller: md.Controller,
		Brokers:    brokers,
		TopicCount: len(md.Topics),
	}, nil
}
