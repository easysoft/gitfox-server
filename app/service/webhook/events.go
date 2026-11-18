// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package webhook

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/easysoft/gitfox-community/app/constant"
	repoModel "github.com/easysoft/gitfox-community/app/model/repo"
	webhookModel "github.com/easysoft/gitfox-community/app/model/webhook"
	"github.com/easysoft/gitfox-community/pkg/logger"
	"go.uber.org/multierr"
)

// triggerForEventWithRepo triggers all webhooks for the given repo and triggerType
// using the eventID to generate a deterministic triggerID and using the output of bodyFn as payload.
// The method tries to find the repository and principal and provides both to the bodyFn to generate the body.
// NOTE: technically we could avoid this call if we send the data via the event (though then events will get big).
func (s *Service) triggerForEventWithRepo(
	ctx context.Context,
	triggerType constant.WebhookTrigger,
	eventID string,
	principal string,
	repoID int64,
	createBodyFn func(string, *repoModel.Repo) (any, error),
) error {
	repo, err := s.repoSvc.GetByID(ctx, nil, uint(repoID))
	if err != nil {
		return err
	}

	// create body
	body, err := createBodyFn(principal, repo)
	if err != nil {
		return fmt.Errorf("body creation function failed: %w", err)
	}

	parents, err := s.getParentInfoRepo(repo.ID)
	if err != nil {
		return fmt.Errorf("failed to get webhook parent info for parents: %w", err)
	}

	return s.triggerForEvent(ctx, eventID, parents, triggerType, body)
}

// triggerForEventWithPullReq triggers all webhooks for the given repo and triggerType
// using the eventID to generate a deterministic triggerID and using the output of bodyFn as payload.
// The method tries to find the pullreq, principal, target repo, and source repo
// and provides all to the bodyFn to generate the body.
// NOTE: technically we could avoid this call if we send the data via the event (though then events will get big).
func (s *Service) triggerForEventWithPullReq(ctx context.Context,
	triggerType constant.WebhookTrigger, eventID string, eventTime time.Time, principal string, targetRepoID, prID int64,
	createBodyFn func(principal string, pr *repoModel.PullRequest, targetRepo, sourceRepo *repoModel.Repo) (any, error)) error {

	pr, err := s.pullreqStore.GetByID(ctx, uint(targetRepoID), uint(prID))
	if err != nil {
		return err
	}

	targetRepo, err := s.repoSvc.GetByID(ctx, nil, pr.TargetRepoID)
	if err != nil {
		return fmt.Errorf("failed to get pr target repo: %w", err)
	}

	sourceRepo := targetRepo
	if pr.SourceRepoID != pr.TargetRepoID {
		sourceRepo, err = s.repoSvc.GetByID(ctx, nil, pr.SourceRepoID)
		if err != nil {
			return fmt.Errorf("failed to get pr source repo: %w", err)
		}
	}

	// create body
	body, err := createBodyFn(principal, pr, targetRepo, sourceRepo)
	if err != nil {
		return fmt.Errorf("body creation function failed: %w", err)
	}

	parents, err := s.getParentInfoRepo(targetRepo.ID)
	if err != nil {
		return fmt.Errorf("failed to get webhook parent info: %w", err)
	}

	triggerAll := func(triggerCtx context.Context) error {
		return s.triggerForEvent(triggerCtx, eventID, parents, triggerType, body)
	}

	delay := s.webhookConfig.PullReqNoticeDelay
	noticeURL := s.webhookConfig.PullReqNoticeWebhookURL
	// 延迟逻辑只对 PR 创建事件生效；其余事件或未配置 delay/URL 时，所有 webhook 均正常触发。
	if !shouldDelayPullReqNotice(triggerType, delay, noticeURL) {
		return triggerAll(ctx)
	}

	return s.triggerPullReqNoticeWithDelay(ctx, eventID, eventTime, parents, triggerType, body, pr, delay, noticeURL)
}

// shouldDelayPullReqNotice 判断当前事件是否需要走延迟通知逻辑。
// 仅 pullreq_created 事件，且同时配置了延迟时长和通知 webhook URL 时才生效。
func shouldDelayPullReqNotice(triggerType constant.WebhookTrigger, delay int, noticeURL string) bool {
	return triggerType == constant.WebhookTriggerPullReqCreated && delay > 0 && noticeURL != ""
}

// triggerPullReqNoticeWithDelay 按 URL 拆分 webhook：命中的通知 webhook 延迟到流水线状态确定后触发，
// 其余 webhook 立即触发。调用方必须保证 triggerType 为 pullreq_created、delay > 0 且 noticeURL 非空。
func (s *Service) triggerPullReqNoticeWithDelay(
	ctx context.Context,
	eventID string,
	eventTime time.Time,
	parents []webhookModel.ParentInfo,
	triggerType constant.WebhookTrigger,
	body any,
	pr *repoModel.PullRequest,
	delay int,
	noticeURL string,
) error {
	webhooks, err := s.webhookStore.ListByParentInfo(ctx, parents)
	if err != nil {
		return fmt.Errorf("failed to list webhooks for: %w", err)
	}

	// 先按 URL 和 trigger 订阅拆分；没有需要延迟的 webhook 时直接全部立即触发，省掉状态查询。
	delayed, immediate := splitPullReqNoticeWebhooks(webhooks, noticeURL, triggerType)
	if len(delayed) == 0 {
		logger.GetLogger(ctx).Warnf(
			"pullreq notice webhook not found for url %q, trigger all webhooks immediately: repoID=%d",
			noticeURL, pr.TargetRepoID,
		)
		return s.triggerForWebhookList(ctx, eventID, parents, webhooks, triggerType, body)
	}

	// 如果执行记录已存在且为确定态，立即触发通知 webhook
	status, checkErr := s.executionSvc.PullReqExecutionStatus(ctx, pr.ID, pr.SourceSHA, eventTime)
	if checkErr != nil {
		// 查询异常时，按原逻辑立即触发。
		logger.GetLogger(ctx).Warnf("failed to query pr execution status, trigger webhook immediately: %v", checkErr)
		return s.triggerForWebhookList(ctx, eventID, parents, webhooks, triggerType, body)
	}
	if status.Exists && !status.Incomplete {
		return s.triggerForWebhookList(ctx, eventID, parents, webhooks, triggerType, body)
	}

	immediateErr := s.triggerForWebhookList(ctx, eventID, parents, immediate, triggerType, body)

	s.waitPullReqExecutionDone(ctx, time.Duration(delay)*time.Minute, pullReqExecutionPollInterval, pr.ID, pr.SourceSHA, eventTime,
		func(fireCtx context.Context) error {
			return s.triggerForWebhookList(fireCtx, eventID, parents, delayed, triggerType, body)
		})

	return immediateErr
}

// splitPullReqNoticeWebhooks 按配置的通知 webhook URL 拆分 webhook：
// URL 命中且订阅了当前事件的进入延迟触发列表，其余保持立即触发。
func splitPullReqNoticeWebhooks(webhooks []*webhookModel.Webhook, noticeURL string, triggerType constant.WebhookTrigger) (delayed, immediate []*webhookModel.Webhook) {
	noticeURL = strings.TrimSpace(noticeURL)
	for _, webhook := range webhooks {
		if strings.TrimSpace(webhook.URL) == noticeURL && webhookHasTrigger(webhook, triggerType) {
			delayed = append(delayed, webhook)
			continue
		}
		immediate = append(immediate, webhook)
	}
	return delayed, immediate
}

// pullReqExecutionPollInterval PR 流水线状态轮询间隔。
const pullReqExecutionPollInterval = time.Minute

// waitPullReqExecutionDone 异步等待 PR 关联流水线结束，最多等待 timeout。
// 无执行记录时继续轮询；流水线结束、查询异常、等待超时三条路径都只触发一次 webhook，随后 goroutine 退出。
// 发送 webhook 同样以 timeout 为上限，避免目标不可达时 goroutine 永久阻塞。
func (s *Service) waitPullReqExecutionDone(
	ctx context.Context,
	timeout time.Duration,
	pollInterval time.Duration,
	pullReqID uint,
	sourceSHA string,
	createdAfter time.Time,
	fire func(context.Context) error,
) {
	// 事件处理结束后父 ctx 会被取消，用 WithoutCancel 隔离，保证 goroutine 能跑满超时时间。
	baseCtx := context.WithoutCancel(ctx)
	waitCtx, cancel := context.WithTimeout(baseCtx, timeout)

	go func() {
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				logger.GetLogger(ctx).Errorf("panic while waiting pr execution: %v", r)
			}
		}()

		log := logger.GetLogger(ctx)
		fireOnce := func() {
			// baseCtx 没有 deadline，这里用 delay 换算出的 timeout 给发送阶段兜底，避免永久阻塞。
			fireCtx, fireCancel := context.WithTimeout(baseCtx, timeout)
			defer fireCancel()

			if err := fire(fireCtx); err != nil {
				log.Errorf("failed to trigger webhook after waiting pr execution: %v", err)
			}
		}

		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-waitCtx.Done():
				log.Warnf("wait pr execution timeout, trigger webhook anyway: prID=%d sha=%s", pullReqID, sourceSHA)
				fireOnce()
				return
			case <-ticker.C:
				status, err := s.executionSvc.PullReqExecutionStatus(waitCtx, pullReqID, sourceSHA, createdAfter)
				if err != nil {
					log.Warnf("failed to query pr execution status, trigger webhook anyway: %v", err)
					fireOnce()
					return
				}
				// 只有执行记录已存在且没有 running/pending 时才结束等待；
				// 无记录（可能执行尚未落库）继续轮询，直到超时。
				if status.Exists && !status.Incomplete {
					fireOnce()
					return
				}
			}
		}
	}()
}

func (s *Service) getParentInfoRepo(repoID uint) ([]webhookModel.ParentInfo, error) {
	var parents []webhookModel.ParentInfo

	parents = append(parents, webhookModel.ParentInfo{
		ID:   repoID,
		Type: "repo",
	})

	return parents, nil
}

// triggerForEvent triggers all webhooks for the given parentType/ID and triggerType
// using the eventID to generate a deterministic triggerID and sending the provided body as payload.
func (s *Service) triggerForEvent(
	ctx context.Context,
	eventID string,
	parents []webhookModel.ParentInfo,
	triggerType constant.WebhookTrigger,
	body any,
) error {
	webhooks, err := s.webhookStore.ListByParentInfo(ctx, parents)
	if err != nil {
		return fmt.Errorf("failed to list webhooks for: %w", err)
	}

	return s.triggerForWebhookList(ctx, eventID, parents, webhooks, triggerType, body)
}

// triggerForWebhookList 触发指定的 webhook 列表并处理触发结果。
func (s *Service) triggerForWebhookList(
	ctx context.Context,
	eventID string,
	parents []webhookModel.ParentInfo,
	webhooks []*webhookModel.Webhook,
	triggerType constant.WebhookTrigger,
	body any,
) error {
	results, err := s.triggerWebhooks(ctx, webhooks, eventID, triggerType, body)
	if err != nil {
		return fmt.Errorf(
			"failed to trigger %s (id: '%s') for webhooks %#v: %w",
			triggerType, eventID, parents, err,
		)
	}

	return s.checkTriggerResults(ctx, parents, results)
}

// checkTriggerResults 检查 webhook 执行结果，决定是否需要事件框架重试。
func (s *Service) checkTriggerResults(
	ctx context.Context,
	parents []webhookModel.ParentInfo,
	results []webhookModel.TriggerResult,
) error {
	log := logger.GetLogger(ctx)

	// go through all events and figure out if we need to retry the event.
	// Combine all errors into a single error to log (to reduce number of logs)
	retryRequired := false
	var errs error
	for _, result := range results {
		if result.Skipped() {
			continue
		}

		// combine errors of non-successful executions
		if result.Execution.Result != constant.WebhookExecutionResultSuccess {
			errs = multierr.Append(errs,
				fmt.Errorf("execution %d of webhook %d resulted in %s: %w",
					result.Execution.ID, result.Webhook.ID, result.Execution.Result, result.Err))
		}

		if result.Execution.Result == constant.WebhookExecutionResultRetriableError {
			retryRequired = true
		}
	}

	// in case there was at least one error, log error details in single log to reduce log flooding
	if errs != nil {
		log.Warnf("webhook execution for %#v had errors", parents)
	}

	// in case at least one webhook has to be retried, return an error to the event framework to have it reprocessed
	if retryRequired {
		return fmt.Errorf("at least one webhook execution resulted in a retry for %#v", parents)
	}

	return nil
}
