// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package execution

import (
	"context"
	"time"

	executionModel "github.com/easysoft/gitfox-community/app/model/execution"
	"github.com/easysoft/gitfox-community/app/store/execution"
	"github.com/easysoft/gitfox-community/app/store/stage"
)

var _ Interface = (*Service)(nil)

type Service struct {
	executionStore execution.Interface
	stageStore     stage.Interface
}

func NewExecutionService(executionStore execution.Interface, stageStore stage.Interface) *Service {
	return &Service{
		executionStore: executionStore,
		stageStore:     stageStore,
	}
}

type Interface interface {
	// Create creates a new execution
	Create(ctx context.Context, execution *executionModel.Execution) error
	// Update updates an execution
	Update(ctx context.Context, execution *executionModel.Execution) error
	// GetByID gets execution by ID
	GetByID(ctx context.Context, id uint) (*executionModel.Execution, error)
	// GetWithStages gets execution with all stages and steps
	GetWithStages(ctx context.Context, id uint) (*executionModel.ExecutionWithStages, error)
	// ListByPr gets executions by PR with pipeline name
	ListByPr(ctx context.Context, filter executionModel.ExecutionInfoReqFilter) ([]*executionModel.ExecutionByPr, error)
	// PullReqExecutionStatus 查询指定合并请求关联的流水线执行状态
	PullReqExecutionStatus(ctx context.Context, pullReqID uint, sourceSHA string, createdAfter time.Time) (*executionModel.PullReqExecutionStatus, error)
}
