// @author Seok Kyun. Choi.
// @since 2026-08-23
package grafana

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Annotation is a Grafana dashboard annotation (an event marker plotted on
// a graph).
type Annotation struct {
	ID          int64    `json:"id"`
	DashboardID int64    `json:"dashboardId,omitempty"`
	PanelID     int64    `json:"panelId,omitempty"`
	Time        int64    `json:"time"`
	TimeEnd     int64    `json:"timeEnd,omitempty"`
	Text        string   `json:"text"`
	Tags        []string `json:"tags,omitempty"`
}

// ListAnnotations lists annotations between from and to, optionally
// filtered by tags. limit <= 0 leaves the limit unset (Grafana defaults to
// 100).
func (c *Client) ListAnnotations(from, to time.Time, tags []string, limit int) ([]Annotation, error) {
	q := url.Values{}
	q.Set("from", strconv.FormatInt(from.UnixMilli(), 10))
	q.Set("to", strconv.FormatInt(to.UnixMilli(), 10))
	for _, t := range tags {
		q.Add("tags", t)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	body, err := c.get(c.host + "/api/annotations?" + q.Encode())
	if err != nil {
		return nil, fmt.Errorf("주석 목록을 조회할 수 없습니다: %w", err)
	}
	var annotations []Annotation
	if err := json.Unmarshal(body, &annotations); err != nil {
		return nil, fmt.Errorf("주석 목록 응답을 파싱할 수 없습니다: %w", err)
	}
	return annotations, nil
}

// AnnotationTag is a single tag known to the annotation store, with how
// many annotations carry it.
type AnnotationTag struct {
	Tag   string `json:"tag"`
	Count int64  `json:"count"`
}

// ListAnnotationTags lists every tag used by any annotation.
func (c *Client) ListAnnotationTags() ([]AnnotationTag, error) {
	body, err := c.get(c.host + "/api/annotations/tags")
	if err != nil {
		return nil, fmt.Errorf("주석 태그 목록을 조회할 수 없습니다: %w", err)
	}
	var resp struct {
		Result struct {
			Tags []AnnotationTag `json:"tags"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("주석 태그 응답을 파싱할 수 없습니다: %w", err)
	}
	return resp.Result.Tags, nil
}
