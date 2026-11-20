// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package webhook

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/easysoft/gitfox-community/app/constant"
	executionModel "github.com/easysoft/gitfox-community/app/model/execution"
	webhookModel "github.com/easysoft/gitfox-community/app/model/webhook"
	executionSvc "github.com/easysoft/gitfox-community/app/service/execution"
)

// stubExecutionStatus 按调用次数返回预设结果，耗尽后默认无执行记录（继续等待）。
type stubExecutionStatus struct {
	executionSvc.Interface
	results []executionModel.PullReqExecutionStatus
	errs    []error
	calls   atomic.Int32
}

func (s *stubExecutionStatus) PullReqExecutionStatus(context.Context, uint, string, time.Time) (*executionModel.PullReqExecutionStatus, error) {
	i := int(s.calls.Add(1)) - 1
	if i < len(s.errs) && s.errs[i] != nil {
		return nil, s.errs[i]
	}
	if i < len(s.results) {
		status := s.results[i]
		return &status, nil
	}
	return &executionModel.PullReqExecutionStatus{}, nil
}

func TestShouldDelayPullReqNotice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		triggerType constant.WebhookTrigger
		delay       int
		noticeURL   string
		want        bool
	}{
		{name: "created with delay and url", triggerType: constant.WebhookTriggerPullReqCreated, delay: 10, noticeURL: "url", want: true},
		{name: "created without delay", triggerType: constant.WebhookTriggerPullReqCreated, delay: 0, noticeURL: "url", want: false},
		{name: "created without url", triggerType: constant.WebhookTriggerPullReqCreated, delay: 10, noticeURL: "", want: false},
		{name: "reopened", triggerType: constant.WebhookTriggerPullReqReopened, delay: 10, noticeURL: "url", want: false},
		{name: "branch updated", triggerType: constant.WebhookTriggerPullReqBranchUpdated, delay: 10, noticeURL: "url", want: false},
		{name: "closed", triggerType: constant.WebhookTriggerPullReqClosed, delay: 10, noticeURL: "url", want: false},
		{name: "merged", triggerType: constant.WebhookTriggerPullReqMerged, delay: 10, noticeURL: "url", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := shouldDelayPullReqNotice(tt.triggerType, tt.delay, tt.noticeURL); got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestSplitPullReqNoticeWebhooks(t *testing.T) {
	t.Parallel()

	webhooks := []*webhookModel.Webhook{
		// Triggers 为空表示订阅所有事件。
		{ID: 1, URL: "https://example.com/notice"},
		{ID: 2, URL: "https://example.com/other"},
		{ID: 3, URL: "https://example.com/notice"},
		// URL 命中但未订阅 pullreq_created，不应进入延迟列表。
		{ID: 4, URL: "https://example.com/notice", Triggers: []constant.WebhookTrigger{constant.WebhookTriggerPullReqBranchUpdated}},
	}

	delayed, immediate := splitPullReqNoticeWebhooks(webhooks, "https://example.com/notice", constant.WebhookTriggerPullReqCreated)

	if len(delayed) != 2 || delayed[0].ID != 1 || delayed[1].ID != 3 {
		t.Fatalf("unexpected delayed webhooks: %+v", delayed)
	}
	if len(immediate) != 2 || immediate[0].ID != 2 || immediate[1].ID != 4 {
		t.Fatalf("unexpected immediate webhooks: %+v", immediate)
	}

	t.Run("ignores surrounding spaces", func(t *testing.T) {
		t.Parallel()

		delayed, immediate := splitPullReqNoticeWebhooks(
			[]*webhookModel.Webhook{{ID: 5, URL: " https://example.com/notice "}},
			"https://example.com/notice ",
			constant.WebhookTriggerPullReqCreated,
		)
		if len(delayed) != 1 || delayed[0].ID != 5 {
			t.Fatalf("unexpected delayed webhooks: %+v", delayed)
		}
		if len(immediate) != 0 {
			t.Fatalf("unexpected immediate webhooks: %+v", immediate)
		}
	})
}

func TestWaitPullReqExecutionDone(t *testing.T) {
	t.Parallel()

	incomplete := executionModel.PullReqExecutionStatus{Exists: true, Incomplete: true}
	finished := executionModel.PullReqExecutionStatus{Exists: true, Incomplete: false}
	noData := executionModel.PullReqExecutionStatus{}

	tests := []struct {
		name    string
		results []executionModel.PullReqExecutionStatus
		errs    []error
		timeout time.Duration
	}{
		{
			name:    "execution finished",
			results: []executionModel.PullReqExecutionStatus{incomplete, incomplete, finished},
			timeout: time.Second,
		},
		{
			name:    "no data then finished",
			results: []executionModel.PullReqExecutionStatus{noData, noData, finished},
			timeout: time.Second,
		},
		{
			name:    "query error",
			results: []executionModel.PullReqExecutionStatus{incomplete},
			errs:    []error{nil, errors.New("db unavailable")},
			timeout: time.Second,
		},
		{
			name:    "wait timeout without data",
			timeout: 30 * time.Millisecond,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			stub := &stubExecutionStatus{results: tt.results, errs: tt.errs}
			svc := &Service{executionSvc: stub}

			fired := make(chan error, 1)
			fire := func(ctx context.Context) error {
				fired <- ctx.Err()
				return nil
			}

			svc.waitPullReqExecutionDone(context.Background(), tt.timeout, 5*time.Millisecond, 7, "sha", time.Time{}, fire)

			select {
			case ctxErr := <-fired:
				if ctxErr != nil {
					t.Fatalf("fire context should not be canceled, got %v", ctxErr)
				}
			case <-time.After(tt.timeout + 2*time.Second):
				t.Fatal("expected webhook to be fired")
			}

			// 触发一次后 goroutine 应退出，不能重复触发。
			select {
			case <-fired:
				t.Fatal("expected exactly one fire")
			case <-time.After(50 * time.Millisecond):
			}
		})
	}
}
