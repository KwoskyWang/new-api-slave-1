package model

import (
	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// ChildUserIDs returns direct children of parentUserID (parent_user_id = parent).
func ChildUserIDs(parentUserID int) ([]int, error) {
	if parentUserID <= 0 {
		return nil, nil
	}
	var ids []int
	err := DB.Model(&User{}).Where("parent_user_id = ?", parentUserID).Pluck("id", &ids).Error
	return ids, err
}

// ChannelOwnerScopeForUser returns owner_user_id values the caller may see.
// A nil slice means no ownership filter (admin/root). An empty non-nil slice
// means the caller sees no channels.
func ChannelOwnerScopeForUser(userID, role int) ([]int, error) {
	switch {
	case role >= common.RoleAdminUser:
		return nil, nil
	case role == common.RoleChannelAdmin:
		ids := []int{userID}
		children, err := ChildUserIDs(userID)
		if err != nil {
			return nil, err
		}
		return append(ids, children...), nil
	case role == common.RoleSubChannelAdmin:
		return []int{userID}, nil
	default:
		return []int{}, nil
	}
}

// ApplyChannelOwnerScope restricts a channel query when ownerIDs is non-nil.
func ApplyChannelOwnerScope(query *gorm.DB, ownerIDs []int) *gorm.DB {
	if ownerIDs == nil {
		return query
	}
	if len(ownerIDs) == 0 {
		return query.Where("1 = 0")
	}
	return query.Where("owner_user_id IN ?", ownerIDs)
}

// ChannelAccessibleByUser reports whether channelID is in the caller's owner scope.
func ChannelAccessibleByUser(channelID, userID, role int) (bool, error) {
	if channelID <= 0 {
		return false, nil
	}
	ownerIDs, err := ChannelOwnerScopeForUser(userID, role)
	if err != nil {
		return false, err
	}
	query := DB.Model(&Channel{}).Where("id = ?", channelID)
	query = ApplyChannelOwnerScope(query, ownerIDs)
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// UserManagedByChannelAdmin is true when target is a direct child of parentUserID.
func UserManagedByChannelAdmin(parentUserID, targetUserID int) (bool, error) {
	if parentUserID <= 0 || targetUserID <= 0 {
		return false, nil
	}
	var count int64
	err := DB.Model(&User{}).
		Where("id = ? AND parent_user_id = ?", targetUserID, parentUserID).
		Count(&count).Error
	return count > 0, err
}
