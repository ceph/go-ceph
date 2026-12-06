package admin

import (
	"context"
	"net/http"
)

// SetIndividualBucketQuota sets quota to a specific bucket.
//
// UID may be empty, including for account-owned buckets. When UID is empty,
// use "tenant/bucket" to target a bucket in a named tenant. A bare bucket name
// targets the default namespace.
//
// https://docs.ceph.com/en/latest/radosgw/adminops/#set-quota-for-an-individual-bucket
func (api *API) SetIndividualBucketQuota(ctx context.Context, quota QuotaSpec) error {
	if quota.Bucket == "" {
		return errMissingUserBucket
	}

	params := valueToURLParams(quota, []string{"bucket", "enabled", "max-size", "max-size-kb", "max-objects"})
	// RGW requires the uid parameter even when its value is empty.
	params.Set("uid", quota.UID)

	_, err := api.call(ctx, http.MethodPut, "/bucket?quota", params)
	if err != nil {
		return err
	}

	return nil
}
