// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package authn

import (
	"net/http/httptest"
	"testing"

	"github.com/easysoft/gitfox-community/app/constant"
	"github.com/easysoft/gitfox-community/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newBasicAuthContext(username, password string) *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	c.Request.SetBasicAuth(username, password)
	return c
}

func TestBasicPipelineAuthRejectsEmptyConfiguredPassword(t *testing.T) {
	authenticator := NewBasicAuthenticator(nil, config.PipelineAuthConfig{UserName: "pipeline"})

	session, err := authenticator.Authenticate(newBasicAuthContext("pipeline", ""))

	require.ErrorIs(t, err, constant.ErrUnauthorized)
	require.Nil(t, session)
}

func TestBasicPipelineAuthRejectsWrongPassword(t *testing.T) {
	authenticator := NewBasicAuthenticator(nil, config.PipelineAuthConfig{
		UserName: "pipeline",
		Password: "generated-secret",
	})

	session, err := authenticator.Authenticate(newBasicAuthContext("pipeline", "cd65d97989fcb1fdb0d82471c3238a3c"))

	require.ErrorIs(t, err, constant.ErrUnauthorized)
	require.Nil(t, session)
}

func TestBasicPipelineAuthAcceptsConfiguredPassword(t *testing.T) {
	authenticator := NewBasicAuthenticator(nil, config.PipelineAuthConfig{
		UserName: "pipeline",
		Password: "generated-secret",
	})

	session, err := authenticator.Authenticate(newBasicAuthContext("pipeline", "generated-secret"))

	require.NoError(t, err)
	require.NotNil(t, session)
	require.NotNil(t, session.User)
	require.Equal(t, "pipeline", session.User.Account)
	require.True(t, session.Pipeline)
}
