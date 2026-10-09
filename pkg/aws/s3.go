// @author Seok Kyun. Choi.
// @since 2026-10-09
package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3Object is an object listing entry. Bodies are never read.
type S3Object struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"lastModified"`
	StorageClass string    `json:"storageClass,omitempty"`
}

// S3Options selects ListS3Objects.
type S3Options struct {
	Prefix string
	// Limit defaults to 50, max 500.
	Limit int
}

// S3List is a page-limited object listing.
type S3List struct {
	Objects []S3Object `json:"objects"`
	// Truncated reports that more objects exist beyond Limit.
	Truncated bool `json:"truncated"`
}

// ListS3Objects lists object keys, sizes and times (S3 ListObjectsV2).
func (c *Client) ListS3Objects(ctx context.Context, bucket string, opts S3Options) (*S3List, error) {
	limit := clampLimit(opts.Limit, 50, 500)
	in := &s3.ListObjectsV2Input{Bucket: &bucket, MaxKeys: ptr(int32(limit))}
	if opts.Prefix != "" {
		in.Prefix = &opts.Prefix
	}
	res := &S3List{Objects: []S3Object{}}
	for len(res.Objects) < limit {
		in.MaxKeys = ptr(int32(limit - len(res.Objects)))
		resp, err := c.s3.ListObjectsV2(ctx, in)
		if err != nil {
			return nil, fmt.Errorf("s3 ListObjectsV2: %w", err)
		}
		for _, o := range resp.Contents {
			obj := S3Object{Key: str(o.Key), StorageClass: string(o.StorageClass)}
			if o.Size != nil {
				obj.Size = *o.Size
			}
			if o.LastModified != nil {
				obj.LastModified = *o.LastModified
			}
			res.Objects = append(res.Objects, obj)
		}
		if resp.IsTruncated == nil || !*resp.IsTruncated {
			return res, nil
		}
		in.ContinuationToken = resp.NextContinuationToken
	}
	res.Truncated = true
	return res, nil
}
