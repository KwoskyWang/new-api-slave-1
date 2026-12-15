package controller

import (
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func ListUpstreamSyncJobs(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	status := c.Query("status")
	jobs, total, err := model.ListChannelUpstreamSyncJobs(status, pageInfo.GetStartIdx(), pageInfo.GetPageSize())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(jobs)
	common.ApiSuccess(c, pageInfo)
}

func RetryUpstreamSyncJob(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if !common.UpstreamSyncConfigured() {
		common.ApiErrorT(c, "Upstream channel sync is not configured")
		return
	}
	if !common.RedisEnabled {
		common.ApiErrorT(c, "Redis is required for upstream channel sync")
		return
	}
	if err := service.RetryUpstreamSyncJob(id); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "channel.upstream_sync.retry", map[string]any{"id": id})
	common.ApiSuccessT(c, "Queued for retry", nil)
}

func DiscardUpstreamSyncJob(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	if err := model.DeleteChannelUpstreamSyncJob(id); err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAudit(c, "channel.upstream_sync.discard", map[string]any{"id": id})
	common.ApiSuccess(c, nil)
}

func ListUpstreamSyncLinks(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	var links []model.ChannelUpstreamLink
	var total int64
	query := model.DB.Model(&model.ChannelUpstreamLink{})
	if err := query.Count(&total).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	if err := query.Order("id desc").Offset(pageInfo.GetStartIdx()).Limit(pageInfo.GetPageSize()).Find(&links).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(links)
	common.ApiSuccess(c, pageInfo)
}
