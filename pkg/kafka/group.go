// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import (
	"context"
	"fmt"
	"sort"
)

// GroupSummary is a single entry in a consumer group list.
type GroupSummary struct {
	Name         string `json:"name"`
	State        string `json:"state"`
	ProtocolType string `json:"protocol_type"`
}

// ListGroups lists every consumer group visible to the client.
func (c *Client) ListGroups(ctx context.Context) ([]GroupSummary, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	lgs, err := c.adm.ListGroups(ctx)
	if err != nil {
		return nil, &APIError{Op: "list groups", Err: err}
	}

	groups := make([]GroupSummary, 0, len(lgs))
	for _, g := range lgs {
		groups = append(groups, GroupSummary{Name: g.Group, State: g.State, ProtocolType: g.ProtocolType})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Name < groups[j].Name })

	return groups, nil
}

// GroupMember is a single member of a consumer group.
type GroupMember struct {
	MemberID   string `json:"member_id"`
	ClientID   string `json:"client_id"`
	ClientHost string `json:"client_host"`
}

// PartitionLag is a single partition's consumer-group lag.
type PartitionLag struct {
	Topic         string `json:"topic"`
	Partition     int32  `json:"partition"`
	CurrentOffset int64  `json:"current_offset"`
	LogEndOffset  int64  `json:"log_end_offset"`
	Lag           int64  `json:"lag"`
}

// GroupDetail is a consumer group's members and per-partition lag.
type GroupDetail struct {
	Name         string         `json:"name"`
	State        string         `json:"state"`
	ProtocolType string         `json:"protocol_type"`
	Members      []GroupMember  `json:"members"`
	Lags         []PartitionLag `json:"lags"`
}

// DescribeGroup fetches a consumer group's members and per-partition lag.
// A non-existent group is not an error — Kafka reports it with State
// "Dead" and no members, which this function passes through unchanged.
func (c *Client) DescribeGroup(ctx context.Context, id string) (*GroupDetail, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	lags, err := c.adm.Lag(ctx, id)
	if err != nil {
		return nil, &APIError{Op: "describe group", Err: err}
	}
	dgl, ok := lags[id]
	if !ok {
		return nil, &APIError{Op: "describe group", Err: fmt.Errorf("컨슈머 그룹을 찾을 수 없습니다: %s", id)}
	}
	if dgl.DescribeErr != nil {
		return nil, &APIError{Op: "describe group", Err: dgl.DescribeErr}
	}
	if dgl.FetchErr != nil {
		return nil, &APIError{Op: "describe group", Err: dgl.FetchErr}
	}

	members := make([]GroupMember, len(dgl.Members))
	for i, m := range dgl.Members {
		members[i] = GroupMember{MemberID: m.MemberID, ClientID: m.ClientID, ClientHost: m.ClientHost}
	}

	sortedLag := dgl.Lag.Sorted()
	partitionLags := make([]PartitionLag, len(sortedLag))
	for i, gl := range sortedLag {
		partitionLags[i] = PartitionLag{
			Topic:         gl.Topic,
			Partition:     gl.Partition,
			CurrentOffset: gl.Commit.At,
			LogEndOffset:  gl.End.Offset,
			Lag:           gl.Lag,
		}
	}

	return &GroupDetail{
		Name:         id,
		State:        dgl.State,
		ProtocolType: dgl.ProtocolType,
		Members:      members,
		Lags:         partitionLags,
	}, nil
}
