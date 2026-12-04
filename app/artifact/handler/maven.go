// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mengyutong <mengyutong@chandao.com>

package handler

import "github.com/gin-gonic/gin"

// MavenHandler 定义 Pro 版 Maven HTTP 协议的实现契约。
type MavenHandler interface {
	GetArtifact(c *gin.Context)
	HeadArtifact(c *gin.Context)
	PutArtifact(c *gin.Context)
}
