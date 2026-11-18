// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package execution

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/easysoft/gitfox-community/app/constant"
	executionModel "github.com/easysoft/gitfox-community/app/model/execution"
	"github.com/easysoft/gitfox-community/pkg/database"
	"github.com/easysoft/gitfox-community/pkg/database/dbtx"
	"github.com/easysoft/gitfox-community/pkg/sqladapter"
	"github.com/easysoft/gitfox-community/pkg/utils/datetime"
)

// Create creates a new execution
func (s *Store) Create(ctx context.Context, execution *executionModel.Execution) error {
	db := dbtx.GetOrmAccessor(ctx, s.db)

	// Convert params map to JSON string
	var paramsJSON string
	if execution.Params != nil {
		bytes, err := json.Marshal(execution.Params)
		if err != nil {
			return err
		}
		paramsJSON = string(bytes)
	}

	dbExecution := &Execution{
		PipelineID:   execution.PipelineID,
		Parent:       execution.Parent,
		Trigger:      execution.Trigger,
		Commit:       execution.Commit,
		CommitBefore: execution.CommitBefore,
		Ref:          execution.Ref,
		Params:       database.NoNull(paramsJSON),
		StartedDate:  execution.StartedDate,
		FinishedDate: execution.FinishedDate,
		Duration:     execution.Duration,
		Status:       string(execution.Status),
		Error:        execution.Error,
		Number:       execution.Number,
		Logs:         execution.Logs,
		CreatedBy:    execution.CreatedBy,
	}

	if err := db.Create(dbExecution).Error; err != nil {
		return database.ProcessSQLErrorf(ctx, err)
	}

	execution.ID = dbExecution.ID
	execution.CreatedDate = dbExecution.CreatedDate
	execution.EditedDate = dbExecution.EditedDate
	return nil
}

// Update updates an execution
func (s *Store) Update(ctx context.Context, execution *executionModel.Execution) error {
	db := dbtx.GetOrmAccessor(ctx, s.db)
	populateDuration(execution)

	var paramsJSON string
	if execution.Params != nil {
		bytes, err := json.Marshal(execution.Params)
		if err != nil {
			return err
		}
		paramsJSON = string(bytes)
	}

	dbExecution := &Execution{
		PipelineID:   execution.PipelineID,
		Parent:       execution.Parent,
		Trigger:      execution.Trigger,
		Commit:       execution.Commit,
		CommitBefore: execution.CommitBefore,
		Ref:          execution.Ref,
		Params:       database.NoNull(paramsJSON),
		StartedDate:  execution.StartedDate,
		FinishedDate: execution.FinishedDate,
		Duration:     execution.Duration,
		Status:       string(execution.Status),
		Error:        execution.Error,
		Number:       execution.Number,
		Logs:         execution.Logs,
		CreatedBy:    execution.CreatedBy,
	}

	if err := db.Model(&Execution{}).Where("id = ?", execution.ID).Updates(dbExecution).Error; err != nil {
		return database.ProcessSQLErrorf(ctx, err)
	}

	return nil
}

// GetByID gets execution by ID
func (s *Store) GetByID(ctx context.Context, id uint) (*executionModel.Execution, error) {
	db := dbtx.GetOrmAccessor(ctx, s.db)

	var dbExecution Execution
	if err := db.Where("id = ?", id).First(&dbExecution).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}

	return mapToModel(&dbExecution), nil
}

// mapToModel converts database model to business model
func mapToModel(e *Execution) *executionModel.Execution {
	var params map[string]string
	if e.Params.String != "" {
		_ = json.Unmarshal([]byte(e.Params.String), &params)
	}

	return &executionModel.Execution{
		ID:           e.ID,
		PipelineID:   e.PipelineID,
		Parent:       e.Parent,
		Trigger:      e.Trigger,
		Commit:       e.Commit,
		CommitBefore: e.CommitBefore,
		Ref:          e.Ref,
		Params:       params,
		StartedDate:  e.StartedDate,
		FinishedDate: e.FinishedDate,
		Duration:     e.Duration,
		Status:       constant.CIStatus(e.Status),
		Error:        e.Error,
		Number:       e.Number,
		Logs:         e.Logs,
		CreatedBy:    e.CreatedBy,
		CreatedDate:  e.CreatedDate,
		EditedDate:   e.EditedDate,
	}
}

func populateDuration(execution *executionModel.Execution) {
	if execution == nil || execution.StartedDate == nil || execution.FinishedDate == nil {
		return
	}
	duration := time.Time(*execution.FinishedDate).Sub(time.Time(*execution.StartedDate))
	execution.Duration = uint(math.Ceil(duration.Seconds()))
}

// ListByPr gets executions by PR with pipeline name from ops_pipeline
func (s *Store) ListByPr(ctx context.Context, filter executionModel.ExecutionInfoReqFilter) ([]*executionModel.ExecutionByPr, error) {
	db := dbtx.GetOrmAccessor(ctx, s.db)

	query, args := sqladapter.GetAdapterByDB(db).ListByPr(filter.Commit, filter.Ref)

	results := make([]*executionModel.ExecutionByPr, 0)
	if err := db.Raw(query, args...).Scan(&results).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}

	return results, nil
}

// PullReqExecutionStatus 查询与指定合并请求关联的流水线执行状态。
// 关联口径：trigger 为 pullreq_created、ref 为 refs/pullreq/{prID}/head、commit 为事件中的提交 SHA；
// createdAfter 非零时只统计 createdDate >= createdAfter 的执行，避免把历史执行误判为本次事件关联的数据。
func (s *Store) PullReqExecutionStatus(ctx context.Context, pullReqID uint, sourceSHA string, createdAfter time.Time) (*executionModel.PullReqExecutionStatus, error) {
	db := dbtx.GetOrmAccessor(ctx, s.db)
	adapter := sqladapter.GetAdapterByDB(db)

	ref := fmt.Sprintf("refs/pullreq/%d/head", pullReqID)
	query := fmt.Sprintf(
		"SELECT COUNT(*) AS total, "+
			"COALESCE(SUM(CASE WHEN %s IN (?, ?) THEN 1 ELSE 0 END), 0) AS incomplete "+
			"FROM %s WHERE %s = ? AND %s = ? AND %s = ?",
		adapter.QuoteIdentifier("status"),
		adapter.QuoteIdentifier((&Execution{}).TableName()),
		adapter.QuoteIdentifier("trigger"),
		adapter.QuoteIdentifier("ref"),
		adapter.QuoteIdentifier("commit"),
	)
	args := []any{
		string(constant.CIStatusRunning),
		string(constant.CIStatusPending),
		string(constant.TriggerActionPullReqCreated),
		ref,
		sourceSHA,
	}
	if !createdAfter.IsZero() {
		query += fmt.Sprintf(" AND %s >= ?", adapter.QuoteIdentifier("createdDate"))
		// createdDate 是秒级 datetime，事件时间带纳秒；截断到秒，避免同秒内创建的执行被误排除。
		args = append(args, createdAfter.In(datetime.CST).Truncate(time.Second))
	}

	var row struct {
		Total      int64
		Incomplete int64
	}
	if err := db.Raw(query, args...).Scan(&row).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}

	return &executionModel.PullReqExecutionStatus{
		Exists:     row.Total > 0,
		Incomplete: row.Incomplete > 0,
	}, nil
}
