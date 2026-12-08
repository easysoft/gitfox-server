// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package trigger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/easysoft/gitfox-community/app/constant"
	pullreqevents "github.com/easysoft/gitfox-community/app/events/pullreq"
	executionModel "github.com/easysoft/gitfox-community/app/model/execution"
	pipelineModel "github.com/easysoft/gitfox-community/app/model/pipeline"
	repoModel "github.com/easysoft/gitfox-community/app/model/repo"
	scanModel "github.com/easysoft/gitfox-community/app/model/scan"
	"github.com/easysoft/gitfox-community/app/pipeline/triggerer"
	pipelineSvc "github.com/easysoft/gitfox-community/app/service/pipeline"
	scanSvc "github.com/easysoft/gitfox-community/app/service/scan"
	repoStore "github.com/easysoft/gitfox-community/app/store/repo"
	"github.com/easysoft/gitfox-community/pkg/events"
	"github.com/easysoft/gitfox-community/pkg/utils/url"
)

// 以下 fake 均通过内嵌接口只覆盖被测路径用到的方法，未覆盖的方法一旦被调用会
// 触发空指针 panic，从而暴露测试与真实调用路径的偏差。

type fakeRepoStore struct {
	repoStore.Interface
	repo *repoModel.Repo
}

func (f *fakeRepoStore) GetByID(context.Context, uint) (*repoModel.Repo, error) {
	return f.repo, nil
}

type fakeURLProvider struct {
	url.Provider
}

func (fakeURLProvider) GenerateGITCloneURL(_ context.Context, repoPath string) string {
	return "http://git.example.test/" + repoPath + ".git"
}

// fakePipelineSvc 返回空触发器列表，避免走到真正创建流水线的分支。
type fakePipelineSvc struct {
	pipelineSvc.Interface
}

func (fakePipelineSvc) GetTriggers(context.Context, *pipelineModel.TriggerFilter) ([]*pipelineModel.Trigger, error) {
	return nil, nil
}

// fakeScanTriggerSvc 返回空扫描触发器列表。
type fakeScanTriggerSvc struct {
	scanSvc.IScanTrigger
}

func (fakeScanTriggerSvc) FindByRepoIDAndActions(context.Context, uint, []constant.TriggerAction) ([]*scanModel.ScanTrigger, error) {
	return nil, nil
}

// fakeReviewSvc 记录评审流水线收到的 hook，供测试断言。
type fakeReviewSvc struct {
	scanSvc.IAIReview
	hook *triggerer.Hook
}

func (f *fakeReviewSvc) TriggerCodeReview(_ context.Context, in *scanSvc.CodeReviewInput) (*executionModel.Execution, error) {
	f.hook = in.Hook
	return &executionModel.Execution{}, nil
}

func newTestService(reviewSvc *fakeReviewSvc) *Service {
	return &Service{
		pipelineSvc:    fakePipelineSvc{},
		repoStore:      &fakeRepoStore{repo: &repoModel.Repo{ID: 155, SpaceID: 5, Path: "space666/demo666"}},
		urlProvider:    fakeURLProvider{},
		scanTriggerSvc: fakeScanTriggerSvc{},
		reviewSvc:      reviewSvc,
	}
}

// TestHandleEventPullReqBranchUpdatedCommitBefore 覆盖合并请求分支更新时流水线
// diff 基线的取值：必须用本次更新后的 merge base，而不是旧源分支 head；只有
// 事件缺 NewMergeBaseSHA 时才回退到 OldSHA。
func TestHandleEventPullReqBranchUpdatedCommitBefore(t *testing.T) {
	const (
		prID         = int64(164)
		sourceRepoID = int64(155)
		oldSHA       = "161b294f0d9729967cd3599acaffc100c17c8f6c"
		newSHA       = "93bd35e79b2f44a2a643a5c8b3529546f7af24f4"
		newMergeBase = "71ead93efa38afb79d7783e0c910ffb55bf24e34"
		sourceBranch = "ztflow-mazhiyuan-main#mazhiyuan"
	)

	tests := []struct {
		name       string
		payload    *pullreqevents.BranchUpdatedPayload
		wantBefore string
	}{
		{
			name: "源分支合入目标分支后使用新 merge base",
			payload: &pullreqevents.BranchUpdatedPayload{
				Base:            pullreqevents.Base{PullReqID: prID, SourceRepoID: sourceRepoID},
				SourceBranch:    sourceBranch,
				OldSHA:          oldSHA,
				NewSHA:          newSHA,
				OldMergeBaseSHA: "910b427a3528a7710b10597ce624eb056bd2cee7",
				NewMergeBaseSHA: newMergeBase,
			},
			wantBefore: newMergeBase,
		},
		{
			name: "缺 NewMergeBaseSHA 时回退 OldSHA",
			payload: &pullreqevents.BranchUpdatedPayload{
				Base:         pullreqevents.Base{PullReqID: prID, SourceRepoID: sourceRepoID},
				SourceBranch: sourceBranch,
				OldSHA:       oldSHA,
				NewSHA:       newSHA,
			},
			wantBefore: oldSHA,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reviewSvc := &fakeReviewSvc{}
			svc := newTestService(reviewSvc)

			err := svc.handleEventPullReqBranchUpdated(context.Background(),
				&events.Event[*pullreqevents.BranchUpdatedPayload]{Payload: tt.payload})
			require.NoError(t, err)

			require.NotNil(t, reviewSvc.hook, "分支更新事件应触发评审流水线")
			assert.Equal(t, tt.wantBefore, reviewSvc.hook.CommitBefore)
			assert.Equal(t, newSHA, reviewSvc.hook.Commit)
			assert.Equal(t, constant.TriggerActionPullReqBranchUpdated, reviewSvc.hook.Action)
			assert.Equal(t, "refs/pullreq/164/head", reviewSvc.hook.Ref)
			assert.Equal(t, sourceBranch, reviewSvc.hook.Match)
		})
	}
}

// TestResolveBranchUpdatedCommitBeforeNilPayload 覆盖空 payload 的防御分支。
func TestResolveBranchUpdatedCommitBeforeNilPayload(t *testing.T) {
	assert.Equal(t, "", resolveBranchUpdatedCommitBefore(nil))
}
