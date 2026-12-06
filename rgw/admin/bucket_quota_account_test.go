//go:build !(pacific || quincy || reef)

package admin

import (
	"context"

	"github.com/ceph/go-ceph/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (suite *RadosGWTestSuite) TestAccountBucketQuota() {
	t := suite.T()
	if util.CurrentCephVersion() < util.CephTentacle {
		t.Skip("account get/delete REST APIs have broken capability checks on Squid")
	}

	suite.SetupConnection()
	co, err := New(suite.endpoint, suite.accessKey, suite.secretKey, nil)
	require.NoError(t, err)

	ctx := context.Background()

	account, err := co.CreateAccount(ctx, Account{Name: "bucket-quota-test-account"})
	require.NoError(t, err)
	defer func() {
		assert.NoError(t, co.DeleteAccount(ctx, account.ID))
	}()

	accountRoot := true
	rootUser, err := co.CreateUser(ctx, User{
		ID:          "bucket-quota-acct-root",
		DisplayName: "bucket-quota-acct-root",
		AccountID:   account.ID,
		AccountRoot: &accountRoot,
	})
	require.NoError(t, err)
	defer func() {
		assert.NoError(t, co.RemoveUser(ctx, User{ID: rootUser.ID}))
	}()
	require.NotEmpty(t, rootUser.Keys)

	s3, err := newS3Agent(rootUser.Keys[0].AccessKey, rootUser.Keys[0].SecretKey, suite.endpoint, true)
	require.NoError(t, err)

	bucketName := "acct-bucket-quota-test"
	require.NoError(t, s3.createBucket(bucketName))
	defer func() {
		assert.NoError(t, co.RemoveBucket(ctx, Bucket{Bucket: bucketName}))
	}()

	enabled := true
	var maxSize int64 = 1048576
	var maxObjects int64 = 50
	err = co.SetIndividualBucketQuota(ctx, QuotaSpec{
		Bucket:     bucketName,
		Enabled:    &enabled,
		MaxSize:    &maxSize,
		MaxObjects: &maxObjects,
	})
	require.NoError(t, err)

	bucketInfo, err := co.GetBucketInfo(ctx, Bucket{Bucket: bucketName})
	require.NoError(t, err)
	assert.Equal(t, account.ID, bucketInfo.Owner)
	assert.Equal(t, &enabled, bucketInfo.BucketQuota.Enabled)
	assert.Equal(t, &maxSize, bucketInfo.BucketQuota.MaxSize)
	assert.Equal(t, &maxObjects, bucketInfo.BucketQuota.MaxObjects)
}
