// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package trigger

import (
	"context"
	"fmt"

	"github.com/easysoft/gitfox-community/app/constant"
	pullreqevents "github.com/easysoft/gitfox-community/app/events/pullreq"
	"github.com/easysoft/gitfox-community/app/pipeline/triggerer"
	"github.com/easysoft/gitfox-community/pkg/events"
)

func (s *Service) handleEventPullReqCreated(ctx context.Context, event *events.Event[*pullreqevents.CreatedPayload]) error {
	hook := &triggerer.Hook{
		Trigger:      event.Payload.Account,
		Action:       constant.TriggerActionPullReqCreated,
		Ref:          fmt.Sprintf("refs/pullreq/%d/head", event.Payload.PullReqID),
		Match:        event.Payload.SourceBranch,
		Commit:       event.Payload.SourceSHA,
		CommitBefore: event.Payload.MergeBaseSHA,
	}
	return s.trigger(ctx, event.Payload.SourceRepoID, event.Payload.PullReqID, hook)
}

func (s *Service) handleEventPullReqReopened(ctx context.Context, event *events.Event[*pullreqevents.ReopenedPayload]) error {
	hook := &triggerer.Hook{
		Trigger:      event.Payload.Account,
		Action:       constant.TriggerActionPullReqReopened,
		Ref:          fmt.Sprintf("refs/pullreq/%d/head", event.Payload.PullReqID),
		Match:        event.Payload.SourceBranch,
		Commit:       event.Payload.SourceSHA,
		CommitBefore: event.Payload.MergeBaseSHA,
	}
	return s.trigger(ctx, event.Payload.SourceRepoID, event.Payload.PullReqID, hook)
}

func (s *Service) handleEventPullReqBranchUpdated(ctx context.Context, event *events.Event[*pullreqevents.BranchUpdatedPayload]) error {
	hook := &triggerer.Hook{
		Trigger:      event.Payload.Account,
		Action:       constant.TriggerActionPullReqBranchUpdated,
		Ref:          fmt.Sprintf("refs/pullreq/%d/head", event.Payload.PullReqID),
		Match:        event.Payload.SourceBranch,
		Commit:       event.Payload.NewSHA,
		CommitBefore: resolveBranchUpdatedCommitBefore(event.Payload),
	}
	return s.trigger(ctx, event.Payload.SourceRepoID, event.Payload.PullReqID, hook)
}

// resolveBranchUpdatedCommitBefore 解析合并请求分支更新流水线的 diff 基线。
//
// 不能直接使用事件里的 OldSHA：当源分支 merge 了目标分支（例如本地 pull 最新
// main 后再 push）时，OldSHA..NewSHA 会把目标分支上已经合入的提交也带进评审/
// 扫描范围，导致下游评审到别人的代码。这里改用本次更新后重新计算的 merge base，
// 使区间与 PR 详情页 diff（MergeBaseSHA..SourceSHA）以及 pullreq_created/
// pullreq_reopened 的语义保持一致。
//
// 事件缺 NewMergeBaseSHA 时（滚动升级期间可能收到老版本服务端的事件）回退到
// OldSHA，保持旧行为。
func resolveBranchUpdatedCommitBefore(payload *pullreqevents.BranchUpdatedPayload) string {
	if payload == nil {
		return ""
	}
	if payload.NewMergeBaseSHA != "" {
		return payload.NewMergeBaseSHA
	}
	return payload.OldSHA
}

func (s *Service) handleEventPullReqClosed(ctx context.Context, event *events.Event[*pullreqevents.ClosedPayload]) error {
	hook := &triggerer.Hook{
		Trigger: event.Payload.Account,
		Action:  constant.TriggerActionPullReqClosed,
		Ref:     fmt.Sprintf("refs/pullreq/%d/head", event.Payload.PullReqID),
		Match:   event.Payload.SourceBranch,
		Commit:  event.Payload.SourceSHA,
	}
	return s.trigger(ctx, event.Payload.SourceRepoID, event.Payload.PullReqID, hook)
}

func (s *Service) handleEventPullReqMerged(
	ctx context.Context,
	event *events.Event[*pullreqevents.MergedPayload],
) error {
	hook := &triggerer.Hook{
		Trigger: event.Payload.Account,
		Action:  constant.TriggerActionPullReqMerged,
		Ref:     fmt.Sprintf("refs/heads/%s", event.Payload.TargetBranch),
		Match:   event.Payload.TargetBranch,
		Commit:  event.Payload.MergeSHA,
		// TargetSHA 是合并前目标分支的最新提交（pkg/git 的 MergeOutput.BaseSHA）
		CommitBefore: event.Payload.TargetSHA,
	}
	return s.trigger(ctx, event.Payload.SourceRepoID, event.Payload.PullReqID, hook)
}
