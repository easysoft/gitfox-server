// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package artifact

import (
	"context"
	"fmt"

	requtil "github.com/easysoft/gitfox-community/app/api/utils/req"
	"github.com/easysoft/gitfox-community/app/constant"
	"github.com/easysoft/gitfox-community/pkg/auth/authz"
	pkgErrors "github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/easysoft/gitfox-community/pkg/logger"
)

// CheckArtifactPermission 校验当前 session 对指定制品库是否具有目标权限。
func CheckArtifactPermission(
	ctx context.Context,
	authorizer authz.Authorizer,
	artifactID uint,
	permission constant.Permission,
) error {
	if authorizer == nil {
		return pkgErrors.WithI18nKey(
			pkgErrors.New("artifact authorizer is not configured"),
			i18n.ArtifactProtocolOperationDenied,
		)
	}

	session, ok := requtil.GetAuthSession(ctx)
	if !ok || session == nil {
		return pkgErrors.WithI18nKey(
			pkgErrors.New("artifact authentication required"),
			i18n.ArtifactProtocolAuthenticationRequired,
		)
	}

	allowed, err := authorizer.Check(ctx, session, constant.Scope{
		ResourceType: constant.ResourceTypeArtifact,
		ResourceID:   artifactID,
	}, permission)
	if err != nil {
		logger.GetLogger(ctx).Errorf(
			"artifact authorization check failed for repository %d and permission %q: %v",
			artifactID,
			permission,
			err,
		)
		return fmt.Errorf("artifact authorization check failed: %w", err)
	}
	if !allowed {
		return pkgErrors.WithI18nKey(
			pkgErrors.New("artifact operation denied"),
			i18n.ArtifactProtocolOperationDenied,
		)
	}
	return nil
}
