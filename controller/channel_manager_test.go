package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateUserChannelAdminConstraints(t *testing.T) {
	db := setupManageUserTestDB(t)
	previousMaster := common.IsMasterNode
	common.IsMasterNode = true
	t.Cleanup(func() { common.IsMasterNode = previousMaster })
	require.NoError(t, authz.Init(db))

	operator := model.User{
		Username: "ca-operator", Password: "password-placeholder",
		Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, Group: "default",
	}
	require.NoError(t, db.Create(&operator).Error)

	gin.SetMode(gin.TestMode)

	t.Run("only sub channel admin allowed", func(t *testing.T) {
		body, err := json.Marshal(map[string]any{
			"username": "forbidden-admin",
			"password": "Password1!",
			"role":     common.RoleCommonUser,
		})
		require.NoError(t, err)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("id", operator.Id)
		c.Set("role", common.RoleChannelAdmin)
		CreateUser(c)
		assert.Contains(t, w.Body.String(), `"success":false`)
		assert.Contains(t, w.Body.String(), "sub-channel")
	})

	t.Run("creates child with parent_user_id", func(t *testing.T) {
		body, err := json.Marshal(map[string]any{
			"username": "sca-child",
			"password": "Password1!",
			"role":     common.RoleSubChannelAdmin,
		})
		require.NoError(t, err)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/api/user/", bytes.NewReader(body))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("id", operator.Id)
		c.Set("role", common.RoleChannelAdmin)
		CreateUser(c)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var created model.User
		require.NoError(t, db.Where("username = ?", "sca-child").First(&created).Error)
		assert.Equal(t, common.RoleSubChannelAdmin, created.Role)
		assert.Equal(t, operator.Id, created.ParentUserId)
	})
}

func TestChannelAdminUserListFilter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("id", 42)
	c.Set("role", common.RoleChannelAdmin)
	filter, ok := channelAdminUserListFilter(c)
	require.True(t, ok)
	require.NotNil(t, filter.ParentUserId)
	assert.Equal(t, 42, *filter.ParentUserId)

	c.Set("role", common.RoleAdminUser)
	filter, ok = channelAdminUserListFilter(c)
	require.True(t, ok)
	assert.Nil(t, filter.ParentUserId)
}

func TestValidateParentChannelForCaller(t *testing.T) {
	db := setupManageUserTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.Channel{}))

	owner := model.User{
		Username: "parent-owner", Password: "x",
		Role: common.RoleChannelAdmin, Status: common.UserStatusEnabled, Group: "default",
	}
	require.NoError(t, db.Create(&owner).Error)
	parent := model.Channel{Type: 1, Name: "p", Key: "k", OwnerUserId: owner.Id}
	require.NoError(t, db.Create(&parent).Error)
	foreign := model.Channel{Type: 1, Name: "f", Key: "k2", OwnerUserId: owner.Id + 99}
	require.NoError(t, db.Create(&foreign).Error)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("id", owner.Id)
	c.Set("role", common.RoleChannelAdmin)

	assert.True(t, validateParentChannelForCaller(c, 0))
	assert.True(t, validateParentChannelForCaller(c, parent.Id))
	assert.False(t, validateParentChannelForCaller(c, foreign.Id))
}
