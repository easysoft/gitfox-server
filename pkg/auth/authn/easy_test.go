// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package authn

import (
	"net/http/httptest"
	"testing"

	"github.com/easysoft/gitfox-community/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newAuthorizationContext(authorization string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	if authorization != "" {
		c.Request.Header.Set(HeaderAuthorization, authorization)
	}
	return c
}

func TestEasyPipelineAuthRejectsEmptyConfiguredPassword(t *testing.T) {
	authenticator := NewEasyAuthenticator(&config.Config{
		PipelineAuth: config.PipelineAuthConfig{UserName: "pipeline"},
	}, nil, nil)

	session, err := authenticator.Authenticate(newAuthorizationContext("cd65d97989fcb1fdb0d82471c3238a3c"))

	require.Error(t, err)
	require.Nil(t, session)
}

func TestEasyPipelineAuthAcceptsConfiguredPassword(t *testing.T) {
	authenticator := NewEasyAuthenticator(&config.Config{
		PipelineAuth: config.PipelineAuthConfig{
			UserName: "pipeline",
			Password: "generated-secret",
		},
	}, nil, nil)

	session, err := authenticator.Authenticate(newAuthorizationContext("generated-secret"))

	require.NoError(t, err)
	require.NotNil(t, session)
	require.NotNil(t, session.User)
	require.Equal(t, "pipeline", session.User.Account)
	require.True(t, session.Pipeline)
}
