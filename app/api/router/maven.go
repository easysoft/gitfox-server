// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mengyutong <mengyutong@chandao.com>

package router

import (
	ctnHandler "github.com/easysoft/gitfox-community/app/artifact/handler"
	"github.com/easysoft/gitfox-community/pkg/auth/authn"

	"github.com/gin-gonic/gin"
)

// registerMavenRoutes 注册 Maven 制品协议路由。
func registerMavenRoutes(r *gin.Engine, handler ctnHandler.MavenHandler) {
	if handler == nil {
		return
	}
	group := r.Group("/maven/:domainID/:artifactCode", authn.ContainerRegistryBasicAuth("gitfox_maven"))
	group.GET("/*path", handler.GetArtifact)
	group.HEAD("/*path", handler.HeadArtifact)
	group.PUT("/*path", handler.PutArtifact)
}
