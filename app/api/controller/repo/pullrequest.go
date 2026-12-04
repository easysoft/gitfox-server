// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package repo

import (
	"strconv"
	"strings"

	"github.com/easysoft/gitfox-community/app/api/utils/req"
	"github.com/easysoft/gitfox-community/app/api/utils/resp"
	"github.com/easysoft/gitfox-community/app/constant"
	commitModel "github.com/easysoft/gitfox-community/app/model/commit"
	repoModel "github.com/easysoft/gitfox-community/app/model/repo"
	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/git/api"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/gin-gonic/gin"
)

// Metadata 获取代码Pull Request 元数据
// @Summary 获取代码Pull Request 元数据
// @Description 根据传入的仓库 ID 和 Pull Request 编号获取 Pull Request 元数据
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullreqNumber path uint true "Pull Request 编号"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.DiffStats} "获取成功（返回PR的差异统计信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如pullreqNumber格式非法、ID为空等）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullreqNumber}/metadata [get]
func (ctl *Controller) Metadata(ctx *gin.Context) {
	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	data, err := ctl.pullrequestSvc.GetMetadata(ctx.Request.Context(), session, repoID, pullreqID)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}

	resp.OK(ctx, i18n.PullrequestQuerySuccess, data)
}

// GetDiffStats 获取代码Pull Request 差异统计信息
// @Summary 获取代码Pull Request 差异统计信息
// @Description 根据传入的仓库 ID、源分支和目标分支获取 Pull Request 差异统计信息
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param body body repoModel.BranchCompareRequest true "源分支和目标分支"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.DiffStats} "获取成功（返回差异统计信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如源分支或目标分支为空）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/diff-stats [post]
func (ctl *Controller) GetDiffStats(ctx *gin.Context) {
	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pathToPath, err := GetReqQueryParamIDAndPath(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	data, err := ctl.pullrequestSvc.GetDiffStats(ctx.Request.Context(), session, repoID, pathToPath)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}

	resp.OK(ctx, i18n.PullrequestQuerySuccess, data)
}

// MergeCheck 获取代码Pull Request 合并检查信息
// @Summary 获取代码Pull Request 合并检查信息
// @Description 根据传入的仓库 ID、源分支和目标分支获取 Pull Request 合并检查信息
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param body body repoModel.BranchCompareRequest true "源分支和目标分支"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeCheck} "获取成功（返回合并检查信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如源分支或目标分支为空）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/merge-check [post]
func (ctl *Controller) MergeCheck(ctx *gin.Context) {
	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pathToPath, err := GetReqQueryParamIDAndPath(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	data, err := ctl.pullrequestSvc.MergeCheck(ctx.Request.Context(), session, repoID, pathToPath)
	if err != nil {
		// 分支没有共同祖先属于可预期的合并检查结果，返回具体原因而不是笼统的 git 执行失败。
		uErr := api.AsUnrelatedHistoriesError(err)
		if uErr != nil || errors.GetI18nKey(err) == i18n.GitUnrelatedHistories {
			if data == nil {
				data = &repoModel.MergeCheck{}
			}
			data.Mergeable = false
			var refs map[string]any
			if uErr != nil {
				refs = uErr.Map()
			} else {
				refs = compareRefsFromPath(pathToPath)
			}
			data.Message = i18n.TfGin(ctx, string(i18n.GitMergeCheckNoCommonAncestor), refs)
			resp.OK(ctx, i18n.PullrequestMergeCheckSuccess, data)
			return
		}
		if errors.GetI18nKey(err) == i18n.GitMergeCheckNoCommits {
			resp.OK(ctx, i18n.PullrequestMergeCheckSuccess, &repoModel.MergeCheck{
				Mergeable: false,
				Message:   i18n.TfGin(ctx, string(i18n.GitMergeCheckNoCommits), nil),
			})
			return
		}
		resp.InternalError(ctx, err)
		return
	}

	resp.OK(ctx, i18n.PullrequestMergeCheckSuccess, data)
}

// AcceptAIIssue 一键应用 AI 代码评审建议到 PR 源分支
// @Summary 应用 AI 评审建议
// @Description 根据传入的扫描问题 ID（须归属该 PR），将建议代码按行区间应用到源分支并提交
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request ID (ppmID)"
// @Param body body repoModel.AIReviewAcceptReq true "待应用的问题 ID 列表"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.AIReviewAcceptResponse} "应用完成（逐条结果见 items）"
// @Error 400 {object} resp.ObjectResponse "参数错误"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误"
// @Router /repos/{id}/pullreq/{pullrequestID}/accept [post]
func (ctl *Controller) AcceptAIIssue(ctx *gin.Context) {
	session, ok := req.GetAuthSessionWithEmail(ctx.Request.Context())
	if !ok {
		resp.Unauthorized(ctx, errors.WithI18nKey(nil, i18n.RepoEmailRequired))
		return
	}

	repoID, err := req.PathParamAsPositiveUint(ctx, "id")
	if err != nil {
		resp.BadRequest(ctx, errors.WithI18nKey(err, i18n.CodeReviewPathParamError))
		return
	}

	pullreqID, err := req.PathParamAsPositiveUint(ctx, req.PullrequestID)
	if err != nil {
		resp.BadRequest(ctx, errors.WithI18nKey(err, i18n.CodeReviewPathParamError))
		return
	}

	var in repoModel.AIReviewAcceptReq
	if err := ctx.ShouldBindJSON(&in); err != nil {
		resp.BadRequest(ctx, errors.WithI18nKey(err, i18n.CodeReviewBodyParamError))
		return
	}

	if _, err := ctl.repoSvc.GetRepoCheckAccessByID(
		ctx.Request.Context(),
		session,
		repoID,
		[]constant.Permission{constant.PermissionRepoPush},
	); err != nil {
		if key := errors.GetI18nKey(err); key == "" || key == i18n.ErrorDefault {
			err = errors.WithI18nKey(err, i18n.CodeReviewApplyError)
		}
		resp.InternalError(ctx, err)
		return
	}

	data, err := ctl.pullrequestSvc.AcceptAIIssue(ctx.Request.Context(), session, repoID, pullreqID, &in)
	if err != nil {
		if key := errors.GetI18nKey(err); key == "" || key == i18n.ErrorDefault {
			err = errors.WithI18nKey(err, i18n.CodeReviewApplyError)
		}
		resp.InternalError(ctx, err)
		return
	}

	resp.OK(ctx, i18n.CodeReviewApplySuccess, data)
}

// DiffSimp 获取代码Pull Request 差异信息
// @Summary 获取代码Pull Request 差异信息
// @Description 根据传入的仓库 ID 和 参数 获取 Pull Request 差异信息
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request 编号"
// @Param Accept header string false "Accept 头，可选值：text/plain, application/json"
// @Description 如果设置为 text/plain，返回 Git 原生 Diff 文本格式；否则返回 JSON 格式
// @Param includePatch query boolean false "是否在返回结果中包含具体的代码补丁 ( patch 字段)。默认为 false 。"
// @Param path query []string false "指定只对比哪些文件（支持多次传递）。"
// @Param range query []string false "指定文件的行号范围 (格式: start:end )，与 path 一一对应。"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.DiffStats} "获取成功（返回差异统计信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如TargetPathToSourcePath格式非法、为空等）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullrequestID}/diff [get]
func (ctl *Controller) DiffSimp(ctx *gin.Context) {
	var param []repoModel.FileDiff
	var err error

	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	param, ok = GetFileDiffFromQuery(ctx)
	if !ok {
		resp.BadRequest(ctx, errors.WithI18nKey(nil, i18n.PullrequestPathParamError))
		return
	}

	setSHAs := func(sourceSHA, mergeBaseSHA string) {
		ctx.Writer.Header().Set("X-Source-Sha", sourceSHA)
		ctx.Writer.Header().Set("X-Merge-Base-Sha", mergeBaseSHA)
	}

	if strings.HasPrefix(ctx.Request.Header.Get("Accept"), "text/plain") {
		err := ctl.pullrequestSvc.RawDiff(ctx.Request.Context(), ctx.Writer, session, repoID, pullreqID, setSHAs, param...)
		if err != nil {
			resp.InternalError(ctx, err)
			return
		}
		return
	}

	_, includePatch := req.QueryParam(ctx, "includePatch")
	stream, err := ctl.pullrequestSvc.Diff(ctx.Request.Context(), session, repoID, pullreqID, setSHAs, includePatch, param...)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}

	resp.JSONArrayDynamic(ctx, ctx.Writer, stream)
}

// Diff 获取代码Pull Request 差异信息
// @Summary 获取代码Pull Request 差异信息
// @Description 根据传入的仓库 ID 和 参数 获取 Pull Request 差异信息
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request 编号"
// @Param Accept header string false "Accept 头，可选值：text/plain, application/json"
// @Description 如果设置为 text/plain，返回 Git 原生 Diff 文本格式；否则返回 JSON 格式
// @Param request body []repoModel.FileDiff true "查询仓库请求参数"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeCheck} "获取成功（返回合并检查信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如TargetPathToSourcePath格式非法、为空等）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullrequestID}/diff [post]
func (ctl *Controller) Diff(ctx *gin.Context) {
	var param []repoModel.FileDiff
	var err error

	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	if err = ctx.ShouldBindJSON(&param); err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestBodyParamError)
		resp.BadRequest(ctx, err)
		return
	}

	setSHAs := func(sourceSHA, mergeBaseSHA string) {
		ctx.Writer.Header().Set("X-Source-Sha", sourceSHA)
		ctx.Writer.Header().Set("X-Merge-Base-Sha", mergeBaseSHA)
	}

	if strings.HasPrefix(ctx.Request.Header.Get("Accept"), "text/plain") {
		err := ctl.pullrequestSvc.RawDiff(ctx.Request.Context(), ctx.Writer, session, repoID, pullreqID, setSHAs, param...)
		if err != nil {
			resp.InternalError(ctx, err)
			return
		}
		return
	}

	_, includePatch := req.QueryParam(ctx, "includePatch")
	stream, err := ctl.pullrequestSvc.Diff(ctx.Request.Context(), session, repoID, pullreqID, setSHAs, includePatch, param...)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}
	resp.JSONArrayDynamic(ctx, ctx.Writer, stream)
}

// Commits 获取代码Pull Request 提交信息
// @Summary 获取代码Pull Request 提交信息
// @Description 根据传入的仓库 ID 和 参数 获取 Pull Request 提交信息
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request 编号"
// @Param page query int false "分页页码，默认1"
// @Param limit query int false "分页每页数量，默认20"
// @Success 200 {object} resp.ListResponse{data=[]commitModel.Commit,listArgs=resp.ListArgs} "查询成功"
// @Error 400 {object} resp.ObjectResponse "参数错误（如TargetPathToSourcePath格式非法、为空等）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullrequestID}/commits [get]
func (ctl *Controller) Commits(ctx *gin.Context) {
	var err error
	var commits []commitModel.Commit

	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	var filter req.ListFilter
	if err = ctx.ShouldBindQuery(&filter); err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestPathParamError)
		resp.BadRequest(ctx, err)
		return
	}

	req.SetDefaults(&filter)

	commits, totalCommits, err := ctl.pullrequestSvc.Commits(ctx.Request.Context(), session, repoID, pullreqID, uint(filter.Page), uint(filter.PageSize))
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}

	resp.ListSuccess(ctx, commits,
		resp.ListArgs{
			Total:    int64(totalCommits),
			Page:     int64(filter.Page),
			PageSize: int64(filter.PageSize),
		}, i18n.PullrequestQuerySuccess, nil)
}

// Merge 合并代码Pull Request
// @Summary 合并代码Pull Request
// @Description 根据传入的仓库 ID 和 参数 合并 Pull Request
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request 编号"
// @Param request body repoModel.Merge true "合并 Pull Request 请求参数"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeResponse} "合并成功（返回合并信息）"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeViolations} "合并失败（返回合并冲突和规则违规信息）"
// @Error 400 {object} resp.ObjectResponse "参数错误（如Merge方法、SourceSHA、Title、Message格式非法、为空等）"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullrequestID}/merge [post]
func (ctl *Controller) Merge(ctx *gin.Context) {
	var params repoModel.Merge
	var err error

	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	if err = ctx.ShouldBindJSON(&params); err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestBodyParamError)
		resp.BadRequest(ctx, err)
		return
	}

	if err = params.Check(); err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	mergeResp, err := ctl.pullrequestSvc.Merge(ctx.Request.Context(), session, repoID, pullreqID, params)
	if err != nil {
		resp.InternalError(ctx, err, err.Error())
		return
	}

	resp.OK(ctx, i18n.PullrequestMergeSuccess, mergeResp)
}

// EventTrigger Pull Request 事件触发
// @Summary Pull Request 创建，关闭，重新打开时调用
// @Description 根据传入的仓库 ID 和 参数 触发 Pull Request 事件
// @Tags pureq
// @Accept application/json
// @Produce application/json
// @Param id path uint true "仓库 ID"
// @Param pullrequestID path uint true "Pull Request 编号"
// @Param request body repoModel.EventTrigger true "事件触发参数"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeResponse} "触发成功"
// @Success 200 {object} resp.ObjectResponse{data=repoModel.MergeViolations} "触发失败"
// @Error 400 {object} resp.ObjectResponse "参数错误"
// @Error 401 {object} resp.ObjectResponse "未授权（会话不存在或已过期）"
// @Error 500 {object} resp.ObjectResponse "服务器内部错误（如Git服务调用失败、数据库异常等）"
// @Router /repos/{id}/pullreq/{pullrequestID}/event-trigger [post]
func (ctl *Controller) EventTrigger(ctx *gin.Context) {
	var params repoModel.EventTrigger
	var err error

	session, ok := req.GetAuthSession(ctx.Request.Context())
	if !ok {
		err := errors.WithI18nKey(errors.New("get session failed"), i18n.AuthNoSession)
		resp.Unauthorized(ctx, err)
		return
	}

	repoID, pullreqID, err := GetReqQueryParamID(ctx)
	if err != nil {
		resp.BadRequest(ctx, err)
		return
	}

	if err = ctx.ShouldBindJSON(&params); err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestBodyParamError)
		resp.BadRequest(ctx, err)
		return
	}

	// 根据 params.Type 触发不同的事件
	err = ctl.pullrequestSvc.TriggerEvent(ctx.Request.Context(), session, repoID, pullreqID, params)
	if err != nil {
		resp.InternalError(ctx, err)
		return
	}

	resp.OK(ctx, i18n.PullrequestEventTriggerSuccess, nil)
}

// GetReqQueryParamID 从路径参数中获取仓库 ID 和 Pull Request 编号
func GetReqQueryParamID(ctx *gin.Context) (uint, uint, error) {
	repoID, err := req.PathParamAsPositiveUint(ctx, "id")
	if err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestPathParamError)
		return 0, 0, err
	}
	pullreqID, err := req.PathParamAsPositiveUint(ctx, req.PullrequestID)
	if err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestPathParamError)
		return 0, 0, err
	}

	return repoID, pullreqID, nil
}

// GetReqQueryParamIDAndPath 获取仓库 ID 和分支对比参数
func GetReqQueryParamIDAndPath(ctx *gin.Context) (uint, string, error) {
	var param repoModel.BranchCompareRequest
	repoID, err := req.PathParamAsPositiveUint(ctx, "id")
	if err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestPathParamError)
		return 0, "", err
	}

	if err := ctx.ShouldBindJSON(&param); err != nil {
		err = errors.WithI18nKey(err, i18n.PullrequestBodyParamError)
		return 0, "", err
	}

	if err := param.Check(); err != nil {
		return 0, "", err
	}

	return repoID, param.Target + "..." + param.Source, nil
}

// compareRefsFromPath 从 "target...source" 形式的比较路径中提取分支名。
func compareRefsFromPath(path string) map[string]any {
	baseRef, headRef, ok := strings.Cut(path, "...")
	if !ok {
		baseRef, headRef, _ = strings.Cut(path, "..")
	}
	return map[string]any{
		"base_ref": baseRef,
		"head_ref": headRef,
	}
}

// GetFileDiffFromQuery 从查询参数中获取文件差异信息
func GetFileDiffFromQuery(ctx *gin.Context) (files []repoModel.FileDiff, ok bool) {
	paths, ok := req.QueryParamList(ctx, "path")
	ranges, ok := req.QueryParamList(ctx, "range")
	if len(paths) != len(ranges) {
		return
	}

	for i, filepath := range paths {
		start := 0
		if i < len(ranges) {
			linesRange := ranges[i]
			parts := strings.Split(linesRange, ":")
			if len(parts) > 0 {
				start, _ = strconv.Atoi(parts[0])
			}
		}
		files = append(files, repoModel.FileDiff{
			Path:      filepath,
			StartLine: start,
		})
	}
	return
}
