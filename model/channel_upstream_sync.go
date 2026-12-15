package model

import (
	"time"

	"github.com/QuantumNous/new-api/common"
)

const (
	ChannelUpstreamSyncStatusSynced  = "synced"
	ChannelUpstreamSyncStatusPending = "pending"
	ChannelUpstreamSyncStatusFailed  = "failed"

	ChannelUpstreamJobOpCreate = "create"
	ChannelUpstreamJobOpUpdate = "update"
	ChannelUpstreamJobOpDelete = "delete"
	ChannelUpstreamJobOpStatus = "status"

	ChannelUpstreamJobStatusDead     = "dead"
	ChannelUpstreamJobStatusResolved = "resolved"
)

// ChannelUpstreamLink maps a local channel to its upstream counterpart.
type ChannelUpstreamLink struct {
	Id                int       `json:"id"`
	LocalChannelId    int       `json:"local_channel_id" gorm:"uniqueIndex;not null"`
	UpstreamChannelId int       `json:"upstream_channel_id" gorm:"index;default:0"`
	LocalName         string    `json:"local_name" gorm:"type:varchar(255);default:''"`
	UpstreamName      string    `json:"upstream_name" gorm:"type:varchar(255);default:''"`
	SyncStatus        string    `json:"sync_status" gorm:"type:varchar(32);index;default:'pending'"`
	LastError         string    `json:"last_error" gorm:"type:text"`
	LastSyncedAt      int64     `json:"last_synced_at" gorm:"bigint;default:0"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (ChannelUpstreamLink) TableName() string {
	return "channel_upstream_links"
}

// ChannelUpstreamSyncJob stores jobs that exhausted Redis retries.
type ChannelUpstreamSyncJob struct {
	Id             int       `json:"id"`
	LocalChannelId int       `json:"local_channel_id" gorm:"index;not null"`
	Operation      string    `json:"operation" gorm:"type:varchar(32);index;not null"`
	Payload        string    `json:"payload" gorm:"type:text"`
	AttemptCount   int       `json:"attempt_count" gorm:"default:0"`
	LastError      string    `json:"last_error" gorm:"type:text"`
	Status         string    `json:"status" gorm:"type:varchar(32);index;default:'dead'"`
	LocalName      string    `json:"local_name" gorm:"type:varchar(255);default:''"`
	UpstreamName   string    `json:"upstream_name" gorm:"type:varchar(255);default:''"`
	UpstreamId     int       `json:"upstream_id" gorm:"default:0"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ChannelUpstreamSyncJob) TableName() string {
	return "channel_upstream_sync_jobs"
}

func UpsertChannelUpstreamLinkPending(localChannelID int, localName, upstreamName string) error {
	var link ChannelUpstreamLink
	err := DB.Where("local_channel_id = ?", localChannelID).First(&link).Error
	now := time.Now()
	if err != nil {
		link = ChannelUpstreamLink{
			LocalChannelId: localChannelID,
			LocalName:      localName,
			UpstreamName:   upstreamName,
			SyncStatus:     ChannelUpstreamSyncStatusPending,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		return DB.Create(&link).Error
	}
	link.LocalName = localName
	link.UpstreamName = upstreamName
	link.SyncStatus = ChannelUpstreamSyncStatusPending
	link.LastError = ""
	link.UpdatedAt = now
	return DB.Save(&link).Error
}

func MarkChannelUpstreamLinkSynced(localChannelID, upstreamChannelID int, localName, upstreamName string) error {
	now := time.Now()
	var link ChannelUpstreamLink
	err := DB.Where("local_channel_id = ?", localChannelID).First(&link).Error
	if err != nil {
		link = ChannelUpstreamLink{
			LocalChannelId:    localChannelID,
			UpstreamChannelId: upstreamChannelID,
			LocalName:         localName,
			UpstreamName:      upstreamName,
			SyncStatus:        ChannelUpstreamSyncStatusSynced,
			LastSyncedAt:      common.GetTimestamp(),
			CreatedAt:         now,
			UpdatedAt:         now,
		}
		return DB.Create(&link).Error
	}
	link.UpstreamChannelId = upstreamChannelID
	link.LocalName = localName
	link.UpstreamName = upstreamName
	link.SyncStatus = ChannelUpstreamSyncStatusSynced
	link.LastError = ""
	link.LastSyncedAt = common.GetTimestamp()
	link.UpdatedAt = now
	return DB.Save(&link).Error
}

func MarkChannelUpstreamLinkFailed(localChannelID int, lastError string) error {
	return DB.Model(&ChannelUpstreamLink{}).
		Where("local_channel_id = ?", localChannelID).
		Updates(map[string]any{
			"sync_status": ChannelUpstreamSyncStatusFailed,
			"last_error":  lastError,
			"updated_at":  time.Now(),
		}).Error
}

func GetChannelUpstreamLinkByLocalID(localChannelID int) (*ChannelUpstreamLink, error) {
	var link ChannelUpstreamLink
	err := DB.Where("local_channel_id = ?", localChannelID).First(&link).Error
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func DeleteChannelUpstreamLink(localChannelID int) error {
	return DB.Where("local_channel_id = ?", localChannelID).Delete(&ChannelUpstreamLink{}).Error
}

func CreateChannelUpstreamDeadJob(job *ChannelUpstreamSyncJob) error {
	now := time.Now()
	job.Status = ChannelUpstreamJobStatusDead
	job.CreatedAt = now
	job.UpdatedAt = now
	return DB.Create(job).Error
}

func ListChannelUpstreamSyncJobs(status string, offset, limit int) ([]ChannelUpstreamSyncJob, int64, error) {
	query := DB.Model(&ChannelUpstreamSyncJob{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var jobs []ChannelUpstreamSyncJob
	err := query.Order("id desc").Offset(offset).Limit(limit).Find(&jobs).Error
	return jobs, total, err
}

func GetChannelUpstreamSyncJob(id int) (*ChannelUpstreamSyncJob, error) {
	var job ChannelUpstreamSyncJob
	if err := DB.First(&job, id).Error; err != nil {
		return nil, err
	}
	return &job, nil
}

func MarkChannelUpstreamSyncJobResolved(id int) error {
	return DB.Model(&ChannelUpstreamSyncJob{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":     ChannelUpstreamJobStatusResolved,
			"updated_at": time.Now(),
		}).Error
}

func DeleteChannelUpstreamSyncJob(id int) error {
	return DB.Delete(&ChannelUpstreamSyncJob{}, id).Error
}
