package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

const upstreamSyncQueueKey = "channel_upstream_sync:queue"

// UpstreamSyncJob is the Redis queue payload.
type UpstreamSyncJob struct {
	LocalChannelId int    `json:"local_channel_id"`
	Operation      string `json:"operation"`
	Attempt        int    `json:"attempt"`
	Status         int    `json:"status,omitempty"`
	LocalName      string `json:"local_name,omitempty"`
	UpstreamName   string `json:"upstream_name,omitempty"`
	UpstreamId     int    `json:"upstream_id,omitempty"`
}

type upstreamAPIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

var upstreamHTTPClient = &http.Client{Timeout: 60 * time.Second}

// EnqueueUpstreamChannelSync queues a sync job after local channel mutation.
// Local success is never blocked by upstream failures.
func EnqueueUpstreamChannelSync(job UpstreamSyncJob) {
	if !common.UpstreamSyncConfigured() {
		return
	}
	if !common.RedisEnabled {
		common.SysError(common.LogText("upstream channel sync skipped: Redis is required for the async queue"))
		return
	}
	if job.LocalChannelId <= 0 || job.Operation == "" {
		return
	}
	if job.LocalName == "" || job.UpstreamName == "" {
		if ch, err := model.GetChannelById(job.LocalChannelId, false); err == nil && ch != nil {
			if job.LocalName == "" {
				job.LocalName = ch.Name
			}
			if job.UpstreamName == "" {
				job.UpstreamName = common.FormatUpstreamChannelName(ch.Name)
			}
		}
	}
	_ = model.UpsertChannelUpstreamLinkPending(job.LocalChannelId, job.LocalName, job.UpstreamName)

	// Immediate attempt once for create/update/status; delete always queues.
	if job.Operation != model.ChannelUpstreamJobOpDelete && job.Attempt == 0 {
		if err := ProcessUpstreamSyncJob(job); err == nil {
			return
		}
		job.Attempt = 1
	}
	if err := pushUpstreamSyncJob(job); err != nil {
		common.SysError(common.LogText("upstream channel sync enqueue failed: %s", err.Error()))
	}
}

func pushUpstreamSyncJob(job UpstreamSyncJob) error {
	if !common.RedisEnabled || common.RDB == nil {
		return fmt.Errorf("redis is required for upstream channel sync queue")
	}
	raw, err := common.Marshal(job)
	if err != nil {
		return err
	}
	return common.RDB.LPush(context.Background(), upstreamSyncQueueKey, string(raw)).Err()
}

func popUpstreamSyncJob() (*UpstreamSyncJob, error) {
	raw, err := common.RDB.RPop(context.Background(), upstreamSyncQueueKey).Result()
	if err != nil {
		return nil, err
	}
	var job UpstreamSyncJob
	if err := common.Unmarshal([]byte(raw), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

// StartUpstreamChannelSyncWorker runs on the master node when sync is configured.
func StartUpstreamChannelSyncWorker() {
	if !common.IsMasterNode || !common.UpstreamSyncConfigured() {
		return
	}
	if !common.RedisEnabled {
		common.SysError(common.LogText("upstream channel sync enabled but Redis is disabled; worker not started"))
		return
	}
	common.SysLog(common.LogText("upstream channel sync worker started (interval=%s, max_attempts=%d)",
		common.UpstreamSyncInterval, common.UpstreamSyncMaxAttempts))
	gopoolGo(func() {
		ticker := time.NewTicker(common.UpstreamSyncInterval)
		defer ticker.Stop()
		for range ticker.C {
			drainUpstreamSyncQueue()
		}
	})
}

// gopoolGo is a thin wrapper so tests can avoid importing gopool in every path.
func gopoolGo(fn func()) {
	go fn()
}

func drainUpstreamSyncQueue() {
	for range 100 {
		job, err := popUpstreamSyncJob()
		if err != nil {
			return
		}
		if err := ProcessUpstreamSyncJob(*job); err != nil {
			dead, attempt, failErr := recordUpstreamSyncFailure(*job, err)
			if failErr != nil {
				common.SysError(common.LogText(
					"upstream channel sync failure handling error local_id=%d: %s",
					job.LocalChannelId, failErr.Error()))
			}
			if dead {
				common.SysError(common.LogText(
					"upstream channel sync gave up local_id=%d op=%s after %d attempts: %s",
					job.LocalChannelId, job.Operation, attempt, err.Error()))
			}
		}
	}
}

// recordUpstreamSyncFailure bumps attempt; dead-letters at max or re-queues.
func recordUpstreamSyncFailure(job UpstreamSyncJob, syncErr error) (dead bool, attempt int, err error) {
	job.Attempt++
	attempt = job.Attempt
	if job.Attempt >= common.UpstreamSyncMaxAttempts {
		_ = model.MarkChannelUpstreamLinkFailed(job.LocalChannelId, syncErr.Error())
		return true, attempt, model.CreateChannelUpstreamDeadJob(&model.ChannelUpstreamSyncJob{
			LocalChannelId: job.LocalChannelId,
			Operation:      job.Operation,
			Payload:        mustMarshalJob(job),
			AttemptCount:   job.Attempt,
			LastError:      syncErr.Error(),
			LocalName:      job.LocalName,
			UpstreamName:   job.UpstreamName,
			UpstreamId:     job.UpstreamId,
		})
	}
	return false, attempt, pushUpstreamSyncJob(job)
}

func mustMarshalJob(job UpstreamSyncJob) string {
	raw, err := common.Marshal(job)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// ProcessUpstreamSyncJob executes one sync attempt against the upstream new-api.
func ProcessUpstreamSyncJob(job UpstreamSyncJob) error {
	switch job.Operation {
	case model.ChannelUpstreamJobOpCreate:
		return syncUpstreamCreate(job)
	case model.ChannelUpstreamJobOpUpdate:
		return syncUpstreamUpdate(job)
	case model.ChannelUpstreamJobOpDelete:
		return syncUpstreamDelete(job)
	case model.ChannelUpstreamJobOpStatus:
		return syncUpstreamStatus(job)
	default:
		return fmt.Errorf("unknown upstream sync operation: %s", job.Operation)
	}
}

func syncUpstreamCreate(job UpstreamSyncJob) error {
	ch, err := model.GetChannelById(job.LocalChannelId, true)
	if err != nil {
		return err
	}
	upstreamName := job.UpstreamName
	if upstreamName == "" {
		upstreamName = common.FormatUpstreamChannelName(ch.Name)
	}
	body := map[string]any{
		"mode":    "single",
		"channel": buildUpstreamChannelPayload(ch, upstreamName, 0),
	}
	resp, err := upstreamRequest(http.MethodPost, "/api/channel/", body)
	if err != nil {
		return err
	}
	upstreamID, err := parseUpstreamCreatedID(resp.Data)
	if err != nil {
		return err
	}
	return model.MarkChannelUpstreamLinkSynced(job.LocalChannelId, upstreamID, ch.Name, upstreamName)
}

func syncUpstreamUpdate(job UpstreamSyncJob) error {
	link, err := model.GetChannelUpstreamLinkByLocalID(job.LocalChannelId)
	if err != nil || link.UpstreamChannelId <= 0 {
		// No upstream yet — treat as create.
		return syncUpstreamCreate(job)
	}
	ch, err := model.GetChannelById(job.LocalChannelId, true)
	if err != nil {
		return err
	}
	upstreamName := job.UpstreamName
	if upstreamName == "" {
		upstreamName = common.FormatUpstreamChannelName(ch.Name)
	}
	payload := buildUpstreamChannelPayload(ch, upstreamName, link.UpstreamChannelId)
	resp, err := upstreamRequest(http.MethodPut, "/api/channel/", payload)
	if err != nil {
		return err
	}
	if !resp.Success {
		return fmt.Errorf("upstream update failed: %s", resp.Message)
	}
	return model.MarkChannelUpstreamLinkSynced(job.LocalChannelId, link.UpstreamChannelId, ch.Name, upstreamName)
}

func syncUpstreamDelete(job UpstreamSyncJob) error {
	link, err := model.GetChannelUpstreamLinkByLocalID(job.LocalChannelId)
	if err != nil {
		// Already gone locally and no link — nothing to do.
		return nil
	}
	if link.UpstreamChannelId > 0 {
		path := "/api/channel/" + strconv.Itoa(link.UpstreamChannelId)
		resp, err := upstreamRequest(http.MethodDelete, path, nil)
		if err != nil {
			return err
		}
		if !resp.Success {
			return fmt.Errorf("upstream delete failed: %s", resp.Message)
		}
	}
	return model.DeleteChannelUpstreamLink(job.LocalChannelId)
}

func syncUpstreamStatus(job UpstreamSyncJob) error {
	link, err := model.GetChannelUpstreamLinkByLocalID(job.LocalChannelId)
	if err != nil || link.UpstreamChannelId <= 0 {
		return syncUpstreamCreate(job)
	}
	path := fmt.Sprintf("/api/channel/%d/status", link.UpstreamChannelId)
	resp, err := upstreamRequest(http.MethodPost, path, map[string]any{"status": job.Status})
	if err != nil {
		return err
	}
	if !resp.Success {
		return fmt.Errorf("upstream status failed: %s", resp.Message)
	}
	return model.MarkChannelUpstreamLinkSynced(job.LocalChannelId, link.UpstreamChannelId, link.LocalName, link.UpstreamName)
}

// buildUpstreamChannelPayload copies a local channel for the upstream API,
// stripping fork-only fields and rewriting the name.
func buildUpstreamChannelPayload(ch *model.Channel, upstreamName string, upstreamID int) map[string]any {
	raw, err := common.Marshal(ch)
	if err != nil {
		return map[string]any{"name": upstreamName, "type": ch.Type, "key": ch.Key}
	}
	var m map[string]any
	if err := common.Unmarshal(raw, &m); err != nil {
		return map[string]any{"name": upstreamName, "type": ch.Type, "key": ch.Key}
	}
	m["name"] = upstreamName
	delete(m, "owner_user_id")
	delete(m, "parent_channel_id")
	delete(m, "balance")
	delete(m, "balance_updated_time")
	delete(m, "used_quota")
	delete(m, "response_time")
	delete(m, "test_time")
	delete(m, "created_time")
	delete(m, "balance_detail")
	if upstreamID > 0 {
		m["id"] = upstreamID
	} else {
		delete(m, "id")
	}
	return m
}

func parseUpstreamCreatedID(data any) (int, error) {
	switch v := data.(type) {
	case map[string]any:
		if id, ok := asInt(v["id"]); ok && id > 0 {
			return id, nil
		}
		if ids, ok := v["ids"].([]any); ok && len(ids) > 0 {
			if id, ok := asInt(ids[0]); ok && id > 0 {
				return id, nil
			}
		}
	}
	return 0, fmt.Errorf("upstream create response missing channel id")
}

func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	case string:
		i, err := strconv.Atoi(n)
		return i, err == nil
	default:
		return 0, false
	}
}

func upstreamRequest(method, path string, body any) (*upstreamAPIResponse, error) {
	if common.UpstreamAccessToken == "" {
		return nil, fmt.Errorf("UPSTREAM_ACCESS_TOKEN is not configured")
	}
	resp, err := doUpstreamHTTP(method, path, body, common.UpstreamAccessToken)
	if err != nil {
		return nil, err
	}
	if !resp.Success {
		return resp, fmt.Errorf("%s", emptyFallback(resp.Message, "upstream request failed"))
	}
	return resp, nil
}

func emptyFallback(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func doUpstreamHTTP(method, path string, body any, token string) (*upstreamAPIResponse, error) {
	var reader io.Reader
	if body != nil {
		raw, err := common.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, common.UpstreamHome+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	httpResp, err := upstreamHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}
	var parsed upstreamAPIResponse
	if err := common.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("upstream %s %s: status=%d body=%s", method, path, httpResp.StatusCode, truncateUpstreamBody(string(raw), 200))
	}
	if httpResp.StatusCode >= 400 && parsed.Message == "" {
		parsed.Message = fmt.Sprintf("HTTP %d", httpResp.StatusCode)
		parsed.Success = false
	}
	return &parsed, nil
}

func truncateUpstreamBody(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// RetryUpstreamSyncJob re-queues a dead job for Root manual retry.
func RetryUpstreamSyncJob(id int) error {
	jobRow, err := model.GetChannelUpstreamSyncJob(id)
	if err != nil {
		return err
	}
	if jobRow.Status != model.ChannelUpstreamJobStatusDead {
		return fmt.Errorf("job is not in dead status")
	}
	var job UpstreamSyncJob
	if jobRow.Payload != "" {
		_ = common.Unmarshal([]byte(jobRow.Payload), &job)
	}
	if job.LocalChannelId == 0 {
		job.LocalChannelId = jobRow.LocalChannelId
	}
	if job.Operation == "" {
		job.Operation = jobRow.Operation
	}
	job.Attempt = 0
	job.LocalName = jobRow.LocalName
	job.UpstreamName = jobRow.UpstreamName
	job.UpstreamId = jobRow.UpstreamId
	if err := pushUpstreamSyncJob(job); err != nil {
		return err
	}
	return model.MarkChannelUpstreamSyncJobResolved(id)
}
