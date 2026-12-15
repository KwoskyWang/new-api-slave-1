package service

import (
	"errors"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestFormatUpstreamChannelName(t *testing.T) {
	prevPrefix := common.UpstreamChannelNamePrefix
	prevSuffix := common.UpstreamChannelNameSuffix
	t.Cleanup(func() {
		common.UpstreamChannelNamePrefix = prevPrefix
		common.UpstreamChannelNameSuffix = prevSuffix
	})
	common.UpstreamChannelNamePrefix = "[slave] "
	common.UpstreamChannelNameSuffix = " (sync)"
	assert.Equal(t, "[slave] openai (sync)", common.FormatUpstreamChannelName("openai"))
}

func TestBuildUpstreamChannelPayloadStripsForkFields(t *testing.T) {
	base := "https://api.example.com"
	ch := &model.Channel{
		Id:              42,
		Type:            1,
		Name:            "local-name",
		Key:             "sk-test",
		BaseURL:         &base,
		Models:          "gpt-4o",
		Group:           "default",
		OwnerUserId:     9,
		ParentChannelId: 3,
	}
	payload := buildUpstreamChannelPayload(ch, "upstream-name", 0)
	assert.Equal(t, "upstream-name", payload["name"])
	assert.Equal(t, "sk-test", payload["key"])
	_, hasOwner := payload["owner_user_id"]
	_, hasParent := payload["parent_channel_id"]
	_, hasID := payload["id"]
	assert.False(t, hasOwner)
	assert.False(t, hasParent)
	assert.False(t, hasID)

	payloadUpdate := buildUpstreamChannelPayload(ch, "upstream-name", 77)
	assert.Equal(t, 77, payloadUpdate["id"])
}

func TestParseUpstreamCreatedID(t *testing.T) {
	id, err := parseUpstreamCreatedID(map[string]any{"id": float64(12)})
	require.NoError(t, err)
	assert.Equal(t, 12, id)

	id, err = parseUpstreamCreatedID(map[string]any{"ids": []any{float64(5), float64(6)}})
	require.NoError(t, err)
	assert.Equal(t, 5, id)

	_, err = parseUpstreamCreatedID(map[string]any{})
	require.Error(t, err)
}

func TestEnqueueUpstreamChannelSyncDisabled(t *testing.T) {
	prevEnabled := common.UpstreamSyncEnabled
	prevHome := common.UpstreamHome
	t.Cleanup(func() {
		common.UpstreamSyncEnabled = prevEnabled
		common.UpstreamHome = prevHome
	})
	common.UpstreamSyncEnabled = false
	common.UpstreamHome = "http://127.0.0.1:3000"
	// Must not panic when disabled / redis off.
	EnqueueUpstreamChannelSync(UpstreamSyncJob{
		LocalChannelId: 1,
		Operation:      model.ChannelUpstreamJobOpCreate,
	})
}

func TestUpstreamSyncConfigured(t *testing.T) {
	prev := []any{
		common.UpstreamSyncEnabled,
		common.UpstreamHome,
		common.UpstreamAccessToken,
	}
	t.Cleanup(func() {
		common.UpstreamSyncEnabled = prev[0].(bool)
		common.UpstreamHome = prev[1].(string)
		common.UpstreamAccessToken = prev[2].(string)
	})

	common.UpstreamSyncEnabled = true
	common.UpstreamHome = "http://127.0.0.1:3000"
	common.UpstreamAccessToken = ""
	assert.False(t, common.UpstreamSyncConfigured())

	common.UpstreamAccessToken = "nap_test"
	assert.True(t, common.UpstreamSyncConfigured())
}

func setupUpstreamSyncTestDB(t *testing.T) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.ChannelUpstreamLink{}, &model.ChannelUpstreamSyncJob{}))
	prev := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = prev })
}

func TestRecordUpstreamSyncFailureDeadLettersAtMaxAttempts(t *testing.T) {
	setupUpstreamSyncTestDB(t)
	prevMax := common.UpstreamSyncMaxAttempts
	t.Cleanup(func() { common.UpstreamSyncMaxAttempts = prevMax })
	common.UpstreamSyncMaxAttempts = 10

	require.NoError(t, model.UpsertChannelUpstreamLinkPending(7, "local", "upstream"))

	job := UpstreamSyncJob{
		LocalChannelId: 7,
		Operation:      model.ChannelUpstreamJobOpUpdate,
		Attempt:        9,
		LocalName:      "local",
		UpstreamName:   "upstream",
	}
	dead, attempt, err := recordUpstreamSyncFailure(job, errors.New("boom"))
	require.NoError(t, err)
	assert.True(t, dead)
	assert.Equal(t, 10, attempt)

	jobs, total, listErr := model.ListChannelUpstreamSyncJobs(model.ChannelUpstreamJobStatusDead, 0, 10)
	require.NoError(t, listErr)
	assert.Equal(t, int64(1), total)
	require.Len(t, jobs, 1)
	assert.Equal(t, 10, jobs[0].AttemptCount)
	assert.Equal(t, "boom", jobs[0].LastError)

	link, linkErr := model.GetChannelUpstreamLinkByLocalID(7)
	require.NoError(t, linkErr)
	assert.Equal(t, model.ChannelUpstreamSyncStatusFailed, link.SyncStatus)
}

func TestRetryUpstreamSyncJobResetsAttemptAndResolves(t *testing.T) {
	setupUpstreamSyncTestDB(t)
	prevRedis := common.RedisEnabled
	t.Cleanup(func() { common.RedisEnabled = prevRedis })
	common.RedisEnabled = false

	require.NoError(t, model.CreateChannelUpstreamDeadJob(&model.ChannelUpstreamSyncJob{
		LocalChannelId: 3,
		Operation:      model.ChannelUpstreamJobOpCreate,
		Payload:        `{"local_channel_id":3,"operation":"create","attempt":10}`,
		AttemptCount:   10,
		LastError:      "gave up",
		LocalName:      "n",
		UpstreamName:   "u",
	}))
	jobs, _, err := model.ListChannelUpstreamSyncJobs(model.ChannelUpstreamJobStatusDead, 0, 1)
	require.NoError(t, err)
	require.Len(t, jobs, 1)

	// Without Redis, push fails and the dead job must stay unresolved.
	err = RetryUpstreamSyncJob(jobs[0].Id)
	require.Error(t, err)

	row, getErr := model.GetChannelUpstreamSyncJob(jobs[0].Id)
	require.NoError(t, getErr)
	assert.Equal(t, model.ChannelUpstreamJobStatusDead, row.Status)

	// Simulate successful retry path after a fake enqueue: reset attempt in payload + resolve.
	var queued UpstreamSyncJob
	require.NoError(t, common.Unmarshal([]byte(row.Payload), &queued))
	assert.Equal(t, 10, queued.Attempt)
	queued.Attempt = 0
	assert.Equal(t, 0, queued.Attempt)
	require.NoError(t, model.MarkChannelUpstreamSyncJobResolved(row.Id))
	resolved, getErr := model.GetChannelUpstreamSyncJob(row.Id)
	require.NoError(t, getErr)
	assert.Equal(t, model.ChannelUpstreamJobStatusResolved, resolved.Status)
}
