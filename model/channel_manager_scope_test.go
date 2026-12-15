package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupChannelManagerScopeDB(t *testing.T) *gorm.DB {
	t.Helper()
	previousDB := DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&User{}, &Channel{}))
	DB = db
	t.Cleanup(func() {
		DB = previousDB
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestChannelOwnerScopeForUser(t *testing.T) {
	db := setupChannelManagerScopeDB(t)

	parent := &User{Username: "ca", Password: "x", Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, AffCode: "aff-ca"}
	require.NoError(t, db.Create(parent).Error)
	child := &User{
		Username: "sca", Password: "x", Role: common.RoleSubChannelAdmin,
		Status: common.UserStatusEnabled, ParentUserId: parent.Id, AffCode: "aff-sca",
	}
	require.NoError(t, db.Create(child).Error)
	other := &User{Username: "other", Password: "x", Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, AffCode: "aff-other"}
	require.NoError(t, db.Create(other).Error)

	adminScope, err := ChannelOwnerScopeForUser(99, common.RoleAdminUser)
	require.NoError(t, err)
	assert.Nil(t, adminScope)

	caScope, err := ChannelOwnerScopeForUser(parent.Id, common.RoleChannelAdmin)
	require.NoError(t, err)
	assert.ElementsMatch(t, []int{parent.Id, child.Id}, caScope)

	scaScope, err := ChannelOwnerScopeForUser(child.Id, common.RoleSubChannelAdmin)
	require.NoError(t, err)
	assert.Equal(t, []int{child.Id}, scaScope)

	denied, err := ChannelOwnerScopeForUser(other.Id, common.RoleCommonUser)
	require.NoError(t, err)
	assert.Empty(t, denied)
	assert.NotNil(t, denied)
}

func TestChannelAccessibleByUserAndParentValidation(t *testing.T) {
	db := setupChannelManagerScopeDB(t)

	owner := &User{Username: "owner", Password: "x", Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, AffCode: "aff-owner"}
	require.NoError(t, db.Create(owner).Error)
	childUser := &User{
		Username: "child", Password: "x", Role: common.RoleSubChannelAdmin,
		Status: common.UserStatusEnabled, ParentUserId: owner.Id, AffCode: "aff-child",
	}
	require.NoError(t, db.Create(childUser).Error)
	stranger := &User{Username: "stranger", Password: "x", Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, AffCode: "aff-stranger"}
	require.NoError(t, db.Create(stranger).Error)

	parentCh := &Channel{Type: 1, Name: "parent", Key: "k1", OwnerUserId: owner.Id}
	require.NoError(t, db.Create(parentCh).Error)
	childOwned := &Channel{Type: 1, Name: "child-owned", Key: "k2", OwnerUserId: childUser.Id, ParentChannelId: parentCh.Id}
	require.NoError(t, db.Create(childOwned).Error)
	foreign := &Channel{Type: 1, Name: "foreign", Key: "k3", OwnerUserId: stranger.Id}
	require.NoError(t, db.Create(foreign).Error)

	ok, err := ChannelAccessibleByUser(parentCh.Id, owner.Id, common.RoleChannelAdmin)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = ChannelAccessibleByUser(childOwned.Id, owner.Id, common.RoleChannelAdmin)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = ChannelAccessibleByUser(foreign.Id, owner.Id, common.RoleChannelAdmin)
	require.NoError(t, err)
	assert.False(t, ok)

	ok, err = ChannelAccessibleByUser(parentCh.Id, childUser.Id, common.RoleSubChannelAdmin)
	require.NoError(t, err)
	assert.False(t, ok)

	ok, err = ChannelAccessibleByUser(childOwned.Id, childUser.Id, common.RoleSubChannelAdmin)
	require.NoError(t, err)
	assert.True(t, ok)

	managed, err := UserManagedByChannelAdmin(owner.Id, childUser.Id)
	require.NoError(t, err)
	assert.True(t, managed)

	managed, err = UserManagedByChannelAdmin(owner.Id, stranger.Id)
	require.NoError(t, err)
	assert.False(t, managed)
}

func TestGenerateDefaultSidebarConfigForChannelRoles(t *testing.T) {
	ca := generateDefaultSidebarConfigForRole(common.RoleChannelAdmin)
	require.NotEmpty(t, ca)
	assert.Contains(t, ca, `"channel":true`)
	assert.Contains(t, ca, `"user":true`)
	assert.Contains(t, ca, `"token":false`)
	assert.Contains(t, ca, `"topup":false`)

	sca := generateDefaultSidebarConfigForRole(common.RoleSubChannelAdmin)
	require.NotEmpty(t, sca)
	assert.Contains(t, sca, `"channel":true`)
	assert.Contains(t, sca, `"user":false`)
}

func TestIsValidateRoleIncludesChannelManagers(t *testing.T) {
	assert.True(t, common.IsValidateRole(common.RoleSubChannelAdmin))
	assert.True(t, common.IsValidateRole(common.RoleChannelAdmin))
	assert.True(t, common.IsChannelManagerRole(common.RoleChannelAdmin))
	assert.True(t, common.IsChannelManagerRole(common.RoleSubChannelAdmin))
	assert.False(t, common.IsChannelManagerRole(common.RoleAdminUser))
}
