package admin

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

var testBucketQuota = 1000000

func (suite *RadosGWTestSuite) TestBucketQuota() {
	suite.SetupConnection()
	co, err := New(suite.endpoint, suite.accessKey, suite.secretKey, newDebugHTTPClient(http.DefaultClient))
	assert.NoError(suite.T(), err)

	s3, err := newS3Agent(suite.accessKey, suite.secretKey, suite.endpoint, true)
	assert.NoError(suite.T(), err)

	err = s3.createBucket(suite.bucketTestName)
	assert.NoError(suite.T(), err)
	defer func() {
		err := co.RemoveBucket(context.Background(), Bucket{Bucket: suite.bucketTestName})
		assert.NoError(suite.T(), err)
	}()

	suite.T().Run("set bucket quota", func(t *testing.T) {
		err := co.SetIndividualBucketQuota(context.Background(), QuotaSpec{UID: "admin", Bucket: suite.bucketTestName, MaxSizeKb: &testBucketQuota})
		assert.NoError(t, err)

		bucketInfo, err := co.GetBucketInfo(context.Background(), Bucket{Bucket: suite.bucketTestName})
		assert.NoError(t, err)

		assert.Equal(t, &testBucketQuota, bucketInfo.BucketQuota.MaxSizeKb)
	})

	suite.T().Run("set bucket quota without uid", func(t *testing.T) {
		enabled := true
		updatedQuota := 2000000
		err := co.SetIndividualBucketQuota(context.Background(), QuotaSpec{Bucket: suite.bucketTestName, Enabled: &enabled, MaxSizeKb: &updatedQuota})
		assert.NoError(t, err)

		bucketInfo, err := co.GetBucketInfo(context.Background(), Bucket{Bucket: suite.bucketTestName})
		assert.NoError(t, err)

		assert.Equal(t, &enabled, bucketInfo.BucketQuota.Enabled)
		assert.Equal(t, &updatedQuota, bucketInfo.BucketQuota.MaxSizeKb)
	})
}

func TestSetIndividualBucketQuotaMockAPI(t *testing.T) {
	t.Run("empty bucket is rejected before any request", func(t *testing.T) {
		var query string
		api, err := New("http://127.0.0.1", "accessKey", "secretKey", returnMockClientCaptureQuery(&query, []byte("")))
		assert.NoError(t, err)

		err = api.SetIndividualBucketQuota(context.Background(), QuotaSpec{})
		assert.ErrorIs(t, err, errMissingUserBucket)
		assert.Empty(t, query)

		err = api.SetIndividualBucketQuota(context.Background(), QuotaSpec{UID: "admin"})
		assert.ErrorIs(t, err, errMissingUserBucket)
		assert.Empty(t, query)
	})

	t.Run("with uid sends uid param", func(t *testing.T) {
		var query string
		api, err := New("http://127.0.0.1", "accessKey", "secretKey", returnMockClientCaptureQuery(&query, []byte("")))
		assert.NoError(t, err)

		enabled := true
		var maxSize int64 = 1024
		err = api.SetIndividualBucketQuota(context.Background(), QuotaSpec{
			UID:     "admin",
			Bucket:  "test-bucket",
			Enabled: &enabled,
			MaxSize: &maxSize,
		})
		assert.NoError(t, err)
		assert.Equal(t, "bucket=test-bucket&enabled=true&format=json&max-size=1024&quota=&uid=admin", query)
	})

	t.Run("without uid sends empty uid param", func(t *testing.T) {
		var query string
		api, err := New("http://127.0.0.1", "accessKey", "secretKey", returnMockClientCaptureQuery(&query, []byte("")))
		assert.NoError(t, err)

		enabled := true
		var maxSize int64 = 2048
		var maxObjects int64 = 100
		err = api.SetIndividualBucketQuota(context.Background(), QuotaSpec{
			Bucket:     "acct-bucket",
			Enabled:    &enabled,
			MaxSize:    &maxSize,
			MaxObjects: &maxObjects,
		})
		assert.NoError(t, err)
		assert.Equal(t, "bucket=acct-bucket&enabled=true&format=json&max-objects=100&max-size=2048&quota=&uid=", query)
	})
}
