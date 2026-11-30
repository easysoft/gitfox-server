// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package authz

import (
	"context"
	"errors"
	"testing"

	"github.com/easysoft/gitfox-community/app/constant"
	"github.com/easysoft/gitfox-community/app/model/auth"
	principal "github.com/easysoft/gitfox-community/app/model/user"
	"github.com/easysoft/gitfox-community/app/store/token"
	"github.com/easysoft/gitfox-community/pkg/config"
	"github.com/stretchr/testify/require"
)

type failingTokenStore struct {
	token.Interface
}

func (failingTokenStore) GetDevopsToken(context.Context) (*token.Entry, error) {
	return nil, errors.New("no devops token")
}

func TestMembershipDoesNotGrantPipelineByAccountName(t *testing.T) {
	authorizer := NewMembershipAuthorizer(nil, nil, failingTokenStore{}, config.DevopsConfig{})
	scope := constant.Scope{ResourceType: constant.ResourceTypeRepo, ResourceID: 1}

	t.Run("ordinary user named pipeline", func(t *testing.T) {
		session := &auth.Session{User: &principal.User{Account: "pipeline"}}

		allowed, _ := authorizer.Check(context.Background(), session, scope, constant.PermissionRepoView)

		require.False(t, allowed)
	})

	t.Run("pipeline authenticated session", func(t *testing.T) {
		session := &auth.Session{
			User:     &principal.User{Account: "pipeline"},
			Pipeline: true,
		}

		allowed, err := authorizer.Check(context.Background(), session, scope, constant.PermissionRepoView)

		require.NoError(t, err)
		require.True(t, allowed)
	})
}
