package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDenyChannelManagerRoles(t *testing.T) {
	require.NoError(t, i18n.Init())
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		name       string
		role       int
		wantStatus int
	}{
		{name: "channel admin denied", role: common.RoleChannelAdmin, wantStatus: http.StatusForbidden},
		{name: "sub channel admin denied", role: common.RoleSubChannelAdmin, wantStatus: http.StatusForbidden},
		{name: "common user allowed", role: common.RoleCommonUser, wantStatus: http.StatusOK},
		{name: "admin allowed", role: common.RoleAdminUser, wantStatus: http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/x", func(c *gin.Context) {
				c.Set("role", tc.role)
			}, DenyChannelManagerRoles(), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			r.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}

func TestChannelManagerRoleOrdering(t *testing.T) {
	assert.Equal(t, 5, common.RoleSubChannelAdmin)
	assert.Equal(t, 6, common.RoleChannelAdmin)
	assert.True(t, common.RoleChannelAdmin > common.RoleSubChannelAdmin)
	assert.True(t, common.RoleAdminUser > common.RoleChannelAdmin)
}
