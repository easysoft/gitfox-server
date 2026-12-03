// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

// Package artifact 汇聚制品库相关的 HTTP 入口。
package artifact

import (
	"github.com/easysoft/gitfox-community/app/api/utils/req"
	"github.com/easysoft/gitfox-community/app/api/utils/resp"
	artifactModel "github.com/easysoft/gitfox-community/app/model/artifact"
	model "github.com/easysoft/gitfox-community/app/model/artifact"
	artifactSvc "github.com/easysoft/gitfox-community/app/service/artifact"
	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/gin-gonic/gin"
)

// Controller 处理制品库相关的 HTTP 请求。
type Controller struct {
	artSvc           artifactSvc.Interface
	batchDownloadSvc artifactSvc.IBatchDownload
}

// NewController 创建制品库处理器实例。
func NewController(artSvc artifactSvc.Interface, batchDownloadSvc artifactSvc.IBatchDownload) *Controller {
	return &Controller{
		artSvc:           artSvc,
		batchDownloadSvc: batchDownloadSvc,
	}
}

// Service 暴露 artifact service，供路由中间件复用统一的视图解析逻辑。
func (c *Controller) Service() artifactSvc.Interface {
	return c.artSvc
}

// @Summary 创建制品库视图
// @Description 创建一个制品库视图 (测试用)
// @Tags artifacts
// @Accept application/json
// @Produce application/json
// @Param body body model.CreateArtifactLibReq true "创建参数"
// @Success 200 {object} resp.ObjectResponse "成功"
// @Failure 400 {object} resp.ObjectResponse "参数错误"
// @Failure 500 {object} resp.ObjectResponse "服务器错误"
// @Router /artifacts [post]
func (c *Controller) CreateArtifact(ctx *gin.Context) {
	var reqBody model.CreateArtifactLibReq
	if err := ctx.ShouldBindBodyWithJSON(&reqBody); err != nil {
		err = errors.WithI18nKey(err, i18n.ArtifactBodyParamError)
		resp.BadRequest(ctx, err)
		return
	}

	// 业务规则校验（format 枚举）
	if err := reqBody.Validate(); err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	lib, err := c.artSvc.CreateLib(ctx.Request.Context(), &reqBody)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}
	resp.OK(ctx, i18n.ArtifactCreateViewSuccess, lib)
}

// GetMavenClientSetup returns copyable Maven client configuration for a hosted repository.
func (c *Controller) GetMavenClientSetup(ctx *gin.Context) {
	viewID, err := req.PathParamAsPositiveInt64(ctx, "viewID")
	if err != nil {
		err = errors.WithI18nKey(err, i18n.ArtifactPathParamError)
		resp.BadRequest(ctx, err)
		return
	}
	data, err := c.artSvc.GetMavenClientSetup(ctx.Request.Context(), viewID)
	if err != nil {
		resp.Error(ctx, err)
		return
	}
	resp.OK(ctx, i18n.ArtifactQuerySuccess, data)
}

// @Summary 移动并/或重命名制品实体
// @Description 同时支持移动和重命名 package / asset / group。targetGroupID 显式传 0 表示根目录（仅 file group 支持）；
// @Description 不传 targetGroupID 表示不移动，仍可正常执行重命名；两者都不变则直接成功。整个过程在单事务内完成。
// @Tags artifacts
// @Accept application/json
// @Produce application/json
// @Param body body artifactModel.RelocateEntityReq true "移动并/或重命名请求"
// @Success 200 {object} resp.ObjectResponse "成功"
// @Failure 400 {object} resp.ObjectResponse "参数错误或业务校验失败"
// @Router /artifacts/entities/relocate [post]
func (c *Controller) RelocateEntity(ctx *gin.Context) {
	var body artifactModel.RelocateEntityReq
	if err := ctx.ShouldBindBodyWithJSON(&body); err != nil {
		err = errors.WithI18nKey(err, i18n.ArtifactBodyParamError)
		resp.BadRequest(ctx, err)
		return
	}

	if err := body.Validate(); err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	if err := c.artSvc.RelocateEntity(ctx.Request.Context(), &body); err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	resp.OK(ctx, i18n.ArtifactRelocateSuccess, nil)
}
