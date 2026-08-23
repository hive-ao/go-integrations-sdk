// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import (
	"context"
	"fmt"
	"sort"

	"github.com/twmb/franz-go/pkg/kadm"
)

// TopicSummary is a single entry in a topic list.
type TopicSummary struct {
	Name              string `json:"name"`
	Internal          bool   `json:"internal"`
	PartitionCount    int    `json:"partition_count"`
	ReplicationFactor int    `json:"replication_factor"`
}

// ListTopics lists every topic visible to the client.
func (c *Client) ListTopics(ctx context.Context) ([]TopicSummary, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	tds, err := c.adm.ListTopics(ctx)
	if err != nil {
		return nil, &APIError{Op: "list topics", Err: err}
	}

	topics := make([]TopicSummary, 0, len(tds))
	for name, td := range tds {
		if td.Err != nil {
			continue
		}
		topics = append(topics, TopicSummary{
			Name:              name,
			Internal:          td.IsInternal,
			PartitionCount:    len(td.Partitions),
			ReplicationFactor: replicationFactor(td.Partitions),
		})
	}
	sort.Slice(topics, func(i, j int) bool { return topics[i].Name < topics[j].Name })

	return topics, nil
}

// PartitionDetail is a single partition's leader/replica state.
type PartitionDetail struct {
	Partition       int32   `json:"partition"`
	Leader          int32   `json:"leader"`
	Replicas        []int32 `json:"replicas"`
	ISR             []int32 `json:"isr"`
	OfflineReplicas []int32 `json:"offline_replicas,omitempty"`
}

// TopicDetail is a topic's partition-level detail.
type TopicDetail struct {
	Name       string            `json:"name"`
	Internal   bool              `json:"internal"`
	Partitions []PartitionDetail `json:"partitions"`
}

// DescribeTopic fetches partition-level detail (leader, ISR, replicas) for
// a single topic.
func (c *Client) DescribeTopic(ctx context.Context, name string) (*TopicDetail, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	tds, err := c.adm.ListTopics(ctx, name)
	if err != nil {
		return nil, &APIError{Op: "describe topic", Err: err}
	}
	td, ok := tds[name]
	if !ok {
		return nil, &APIError{Op: "describe topic", Err: fmt.Errorf("토픽을 찾을 수 없습니다: %s", name)}
	}
	if td.Err != nil {
		return nil, &APIError{Op: "describe topic", Err: td.Err}
	}

	partitions := make([]PartitionDetail, 0, len(td.Partitions))
	for _, p := range td.Partitions {
		partitions = append(partitions, PartitionDetail{
			Partition:       p.Partition,
			Leader:          p.Leader,
			Replicas:        p.Replicas,
			ISR:             p.ISR,
			OfflineReplicas: p.OfflineReplicas,
		})
	}
	sort.Slice(partitions, func(i, j int) bool { return partitions[i].Partition < partitions[j].Partition })

	return &TopicDetail{Name: name, Internal: td.IsInternal, Partitions: partitions}, nil
}

// ConfigEntry is a single topic configuration key/value.
type ConfigEntry struct {
	Key       string `json:"key"`
	Value     string `json:"value,omitempty"`
	Sensitive bool   `json:"sensitive"`
	Source    string `json:"source"`
}

// TopicConfig fetches the effective configuration for a single topic.
// Sensitive values are omitted (Value is empty when Sensitive is true) —
// the broker itself never sends them.
func (c *Client) TopicConfig(ctx context.Context, name string) ([]ConfigEntry, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	rcs, err := c.adm.DescribeTopicConfigs(ctx, name)
	if err != nil {
		return nil, &APIError{Op: "topic config", Err: err}
	}

	for _, rc := range rcs {
		if rc.Name != name {
			continue
		}
		if rc.Err != nil {
			return nil, &APIError{Op: "topic config", Err: rc.Err}
		}

		entries := make([]ConfigEntry, 0, len(rc.Configs))
		for _, cfg := range rc.Configs {
			entries = append(entries, ConfigEntry{
				Key:       cfg.Key,
				Value:     cfg.MaybeValue(),
				Sensitive: cfg.Sensitive,
				Source:    cfg.Source.String(),
			})
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
		return entries, nil
	}

	return nil, &APIError{Op: "topic config", Err: fmt.Errorf("토픽을 찾을 수 없습니다: %s", name)}
}

// PartitionOffsets is a single partition's start/end (log-start/high-watermark)
// offsets.
type PartitionOffsets struct {
	Partition   int32 `json:"partition"`
	StartOffset int64 `json:"start_offset"`
	EndOffset   int64 `json:"end_offset"`
}

// TopicOffsets fetches the start (earliest retained) and end (high
// watermark) offset of every partition in a topic.
func (c *Client) TopicOffsets(ctx context.Context, name string) ([]PartitionOffsets, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	starts, err := c.adm.ListStartOffsets(ctx, name)
	if err != nil {
		return nil, &APIError{Op: "topic offsets", Err: err}
	}
	ends, err := c.adm.ListEndOffsets(ctx, name)
	if err != nil {
		return nil, &APIError{Op: "topic offsets", Err: err}
	}

	startByPartition := starts[name]
	endByPartition := ends[name]

	partitions := make([]int32, 0, len(endByPartition))
	for p := range endByPartition {
		partitions = append(partitions, p)
	}
	sort.Slice(partitions, func(i, j int) bool { return partitions[i] < partitions[j] })

	offsets := make([]PartitionOffsets, 0, len(partitions))
	for _, p := range partitions {
		start := startByPartition[p]
		if start.Err != nil {
			return nil, &APIError{Op: "topic offsets", Err: start.Err}
		}
		end := endByPartition[p]
		if end.Err != nil {
			return nil, &APIError{Op: "topic offsets", Err: end.Err}
		}
		offsets = append(offsets, PartitionOffsets{Partition: p, StartOffset: start.Offset, EndOffset: end.Offset})
	}

	return offsets, nil
}

// replicationFactor returns the replica count of an arbitrary partition in
// partitions (replication factor is uniform across a topic's partitions), or
// 0 if partitions is empty.
func replicationFactor(partitions kadm.PartitionDetails) int {
	for _, p := range partitions {
		return len(p.Replicas)
	}
	return 0
}
