// @author Seok Kyun. Choi.
// @since 2026-08-23
package kafka

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// FetchRequest selects what FetchRecords reads. Partition, when nil, reads
// every partition of Topic. Mode selects the starting position:
// "earliest" (from the start), "latest" (default, only new records), or
// "offset" (from Offset).
type FetchRequest struct {
	Topic     string
	Partition *int32
	Mode      string
	Offset    int64
	Limit     int
}

// Record is a single fetched Kafka record.
type Record struct {
	Topic     string            `json:"topic"`
	Partition int32             `json:"partition"`
	Offset    int64             `json:"offset"`
	Key       string            `json:"key,omitempty"`
	Value     string            `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
	Headers   map[string]string `json:"headers,omitempty"`
}

// FetchRecords reads up to req.Limit records from req.Topic without joining
// a consumer group and without ever committing an offset — it cannot
// disturb any real consumer's position. It opens a dedicated connection for
// the duration of the call (separate from the shared metadata client) and
// stops as soon as Limit records are read or the client's configured
// timeout elapses, whichever comes first; a timeout with fewer than Limit
// records is a normal empty/short read, not an error.
func (c *Client) FetchRecords(ctx context.Context, req FetchRequest) ([]Record, error) {
	if req.Topic == "" {
		return nil, &APIError{Op: "fetch records", Err: fmt.Errorf("토픽은 필수입니다")}
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}

	offset, err := fetchStartOffset(req.Mode, req.Offset)
	if err != nil {
		return nil, &APIError{Op: "fetch records", Err: err}
	}

	partitions, err := c.resolvePartitions(ctx, req.Topic, req.Partition)
	if err != nil {
		return nil, err
	}

	assign := map[string]map[int32]kgo.Offset{req.Topic: {}}
	for _, p := range partitions {
		assign[req.Topic][p] = offset
	}

	opts := []kgo.Opt{
		kgo.SeedBrokers(c.bootstrapServers...),
		kgo.ConsumePartitions(assign),
	}
	if c.clientID != "" {
		opts = append(opts, kgo.ClientID(c.clientID))
	}

	fetchClient, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, &APIError{Op: "fetch records", Err: err}
	}
	defer fetchClient.Close()

	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	var records []Record
	for len(records) < limit {
		fetches := fetchClient.PollFetches(ctx)

		fetches.EachRecord(func(r *kgo.Record) {
			if len(records) >= limit {
				return
			}
			records = append(records, newRecord(r))
		})

		if ctx.Err() != nil {
			break
		}
		if err := fetches.Err0(); err != nil {
			return records, &APIError{Op: "fetch records", Err: err}
		}
	}

	return records, nil
}

// resolvePartitions returns []int32{*only} when only is non-nil, otherwise
// every partition of topic (via the shared metadata client — a plain
// lookup, not part of the fetch connection).
func (c *Client) resolvePartitions(ctx context.Context, topic string, only *int32) ([]int32, error) {
	if only != nil {
		return []int32{*only}, nil
	}

	ctx, cancel := c.withTimeout(ctx)
	defer cancel()

	tds, err := c.adm.ListTopics(ctx, topic)
	if err != nil {
		return nil, &APIError{Op: "fetch records", Err: err}
	}
	td, ok := tds[topic]
	if !ok {
		return nil, &APIError{Op: "fetch records", Err: fmt.Errorf("토픽을 찾을 수 없습니다: %s", topic)}
	}
	if td.Err != nil {
		return nil, &APIError{Op: "fetch records", Err: td.Err}
	}

	partitions := make([]int32, 0, len(td.Partitions))
	for p := range td.Partitions {
		partitions = append(partitions, p)
	}
	sort.Slice(partitions, func(i, j int) bool { return partitions[i] < partitions[j] })

	return partitions, nil
}

// fetchStartOffset translates a FetchRequest's Mode/Offset into a kgo.Offset.
func fetchStartOffset(mode string, offset int64) (kgo.Offset, error) {
	switch mode {
	case "", "latest":
		return kgo.NewOffset().AtEnd(), nil
	case "earliest":
		return kgo.NewOffset().AtStart(), nil
	case "offset":
		return kgo.NewOffset().At(offset), nil
	default:
		return kgo.Offset{}, fmt.Errorf("지원하지 않는 mode입니다 (%s) — earliest/latest/offset 중 하나를 쓰세요", mode)
	}
}

// newRecord converts a kgo.Record into the package's JSON-friendly Record.
func newRecord(r *kgo.Record) Record {
	headers := make(map[string]string, len(r.Headers))
	for _, h := range r.Headers {
		headers[h.Key] = string(h.Value)
	}
	if len(headers) == 0 {
		headers = nil
	}

	return Record{
		Topic:     r.Topic,
		Partition: r.Partition,
		Offset:    r.Offset,
		Key:       string(r.Key),
		Value:     string(r.Value),
		Timestamp: r.Timestamp,
		Headers:   headers,
	}
}
