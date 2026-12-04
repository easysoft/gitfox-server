// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package repo

import (
	neturl "net/url"
	"strings"

	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/git/check"
	"github.com/easysoft/gitfox-community/pkg/git/enum"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/easysoft/gitfox-community/pkg/utils/datetime"
)

// PullRequestFilter PR查询过滤器
type PullRequestFilter struct {
	RepoID       uint
	SourceRepoID uint
	TargetRepoID uint
	SourceBranch string
	TargetBranch string
	Status       PullRequestStatus
	CreatedBy    string
	Page         int
	PageSize     int
}

// PullRequestStatus PR状态枚举
type PullRequestStatus string

const (
	PullRequestStatusOpen   PullRequestStatus = "opened"
	PullRequestStatusClosed PullRequestStatus = "closed"
	PullRequestStatusMerged PullRequestStatus = "merged"
)

type MergeCheckStatus string

const (
	// MergeCheckStatusUnchecked merge status has not been checked.
	MergeCheckStatusUnchecked MergeCheckStatus = "unchecked"
	// MergeCheckStatusConflict can’t merge into the target branch due to a potential conflict.
	MergeCheckStatusConflict MergeCheckStatus = "conflict"
	// MergeCheckStatusMergeable branch can merged cleanly into the target branch.
	MergeCheckStatusMergeable MergeCheckStatus = "mergeable"
)

// MergeMethod 合并方法枚举
type MergeMethod string

const (
	MergeMethodMerge       MergeMethod = "merge"
	MergeMethodSquash      MergeMethod = "squash"
	MergeMethodRebase      MergeMethod = "rebase"
	MergeMethodFastForward MergeMethod = "fast-forward"
)

var MergeMethods = []MergeMethod{
	MergeMethodMerge,
	MergeMethodSquash,
	MergeMethodRebase,
	MergeMethodFastForward,
}

func (m MergeMethod) Check() (MergeMethod, bool) {
	switch m {
	case MergeMethodMerge, MergeMethodSquash, MergeMethodRebase, MergeMethodFastForward:
		return m, true
	default:
		return MergeMethodMerge, false
	}
}

// PullRequestFlow the flow of pull request
type PullRequestFlow int

const (
	// PullRequestFlowGithub github flow from head branch to base branch
	PullRequestFlowGithub PullRequestFlow = iota
	// PullRequestFlowZentao Zentao flow pull request, head branch is not exist
	PullRequestFlowZentao
)

// PullRequest 合并请求表（ops_ppm）Model层结构体
type PullRequest struct {
	ID                uint              `json:"id"`
	Title             string            `json:"title"`
	Desc              string            `json:"desc"`
	RepoID            uint              `json:"repoID"`
	SourceRepoID      uint              `json:"sourceRepoID"`
	SourceBranch      string            `json:"sourceBranch"`
	SourceSHA         string            `json:"sourceSHA"`
	TargetRepoID      uint              `json:"targetRepoID"`
	TargetBranch      string            `json:"targetBranch"`
	MergedDate        *datetime.Local   `json:"mergedDate"`
	MergedBy          string            `json:"mergedBy"`
	MergeMethod       MergeMethod       `json:"mergeMethod"`
	MergeTargetSHA    string            `json:"mergeTargetSHA"`
	MergeBaseSHA      string            `json:"mergeBaseSHA"`
	MergeSHA          string            `json:"mergeSHA"`
	MergeCheckStatus  MergeCheckStatus  `json:"mergeCheckStatus"`
	MergeConflicts    []string          `json:"mergeConflicts"`
	RebaseCheckStatus MergeCheckStatus  `json:"rebaseCheckStatus"`
	RebaseConflicts   []string          `json:"rebaseConflicts"`
	CommitCount       uint              `json:"commitCount"`
	FileCount         uint              `json:"fileCount"`
	Flow              PullRequestFlow   `json:"flow"`
	ReviewFlowID      uint              `json:"reviewFlowID"`
	Additions         uint              `json:"additions"`
	Deletions         uint              `json:"deletions"`
	Status            PullRequestStatus `json:"status"`
	CreatedBy         string            `json:"createdBy"`
	CreatedDate       *datetime.Local   `json:"createdDate"`
	EditedBy          string            `json:"editedBy"`
	EditedDate        *datetime.Local   `json:"editedDate"`
}

// MarkAsMergeUnchecked 将合并检查状态重置为未检查
func (pr *PullRequest) MarkAsMergeUnchecked() {
	pr.MergeCheckStatus = MergeCheckStatusUnchecked
	pr.MergeConflicts = nil
	pr.RebaseCheckStatus = MergeCheckStatusUnchecked
	pr.RebaseConflicts = nil
}

// DiffStats shows total number of commits and modified files. 展示该 PR 包含的提交（Commit）总数、发生变更的文件总数、新增的代码行数、删除的代码行数
type DiffStats struct {
	SourceSHA         string           `json:"sourceSHA"`
	MergeTargetSHA    string           `json:"mergeTargetSHA"`
	MergeBaseSHA      string           `json:"mergeBaseSHA"`
	MergeSHA          *string          `json:"mergeSHA"`
	MergeCheckStatus  MergeCheckStatus `json:"mergeCheckStatus"`
	MergeConflicts    []string         `json:"mergeConflicts"`
	RebaseCheckStatus MergeCheckStatus `json:"rebaseCheckStatus"`
	RebaseConflicts   []string         `json:"rebaseConflicts"`

	HeadHash     string `json:"headHash,omitempty"`     // 该 PR 最新的 Commit SHA
	Commits      uint   `json:"commits,omitempty"`      // 该 PR 包含的提交（Commit）总数
	FilesChanged uint   `json:"filesChanged,omitempty"` // 发生变更的文件总数
	Additions    uint   `json:"additions,omitempty"`    // 新增的代码行数
	Deletions    uint   `json:"deletions,omitempty"`    // 删除的代码行数
}

// UpdateMergeOutcome stores the mergeability result for the selected method.
func (pr *DiffStats) UpdateMergeOutcome(method MergeMethod, conflictFiles []string) {
	switch method {
	case MergeMethodMerge, MergeMethodSquash:
		if len(conflictFiles) > 0 {
			pr.MergeCheckStatus = MergeCheckStatusConflict
			pr.MergeConflicts = conflictFiles
		} else {
			pr.MergeCheckStatus = MergeCheckStatusMergeable
			pr.MergeConflicts = nil
		}
	case MergeMethodRebase:
		if len(conflictFiles) > 0 {
			pr.RebaseCheckStatus = MergeCheckStatusConflict
			pr.RebaseConflicts = conflictFiles
		} else {
			pr.RebaseCheckStatus = MergeCheckStatusMergeable
			pr.RebaseConflicts = nil
		}
	case MergeMethodFastForward:
		// Fast-forward merges cannot produce conflicts.
	}
}

type MergeAfter struct {
	DiffStats
	MergedBy    *string         `json:"mergedBy"`
	MergedDate  *datetime.Local `json:"mergedDate"`
	MergeMethod MergeMethod     `json:"mergeMethod"`
}

// MergeCheck 合并检查结果
type MergeCheck struct {
	Mergeable     bool     `json:"mergeable"`               // 是否可合并
	ConflictFiles []string `json:"conflictFiles,omitempty"` // 冲突文件列表
	Message       string   `json:"message"`                 // 合并检查消息列表
	SourceSHA     string   `json:"sourceSHA"`               // 源分支最新提交 SHA
	TargetSHA     string   `json:"targetSHA"`               // 目标分支最新提交 SHA
}
type FileDiff struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
}

const compareRefBranchPrefix = "refs/heads/"

// BranchCompareRequest 分支对比请求体
type BranchCompareRequest struct {
	Source string `json:"source" binding:"required"` // 源分支
	Target string `json:"target" binding:"required"` // 目标分支
}

// Check 校验源分支和目标分支参数，避免非法引用直接传给 git 命令。
func (in *BranchCompareRequest) Check() error {
	if err := checkCompareRef(in.Source); err != nil {
		return errors.WithI18nKeyArgs(err, i18n.PullrequestSourceBranchInvalid, in.Source)
	}
	if err := checkCompareRef(in.Target); err != nil {
		return errors.WithI18nKeyArgs(err, i18n.PullrequestTargetBranchInvalid, in.Target)
	}
	return nil
}

// checkCompareRef 校验用于分支对比的引用。
// 允许传入短分支名（如 main）或完整引用（如 refs/heads/main）。
func checkCompareRef(ref string) error {
	// 与 service 层保持一致，分支名可能经过 URL 编码（如 mg%2Ftest01）。
	if decoded, err := neturl.PathUnescape(ref); err == nil {
		ref = decoded
	}
	ref = strings.TrimPrefix(ref, compareRefBranchPrefix)
	if ref == "" {
		return errors.New("branch name is empty")
	}
	// check.BranchName 基于 git check-ref-format 规则，额外拦截以 "-" 开头的参数，避免被 git 当作命令行选项。
	if strings.HasPrefix(ref, "-") {
		return errors.New("branch name cannot start with hyphen")
	}
	return check.BranchName(ref)
}

type Merge struct {
	Method    MergeMethod `json:"method"`    // 合并策略: merge , squash , rebase , fast-forward (*DryRun 时可选)
	SourceSHA string      `json:"sourceSHA"` // 源分支当前的 Commit SHA，用于乐观锁并发控制
	Title     string      `json:"title"`     // 合并提交的标题
	Message   string      `json:"message"`   // 合并提交的详细描述

	BypassRules bool `json:"bypassRules"` // 是否强制绕过分支保护规则（需要管理员权限）
	DryRun      bool `json:"dryRun"`      // 试运行模式 。仅模拟合并，不修改数据
}

func (in *Merge) Check() error {
	var err error
	if in.Method == "" && !in.DryRun {
		err = errors.WithI18nKey(err, i18n.PullrequestMergeCheckMethodError)
		return err
	}

	if in.SourceSHA == "" {
		err = errors.WithI18nKey(err, i18n.PullrequestMergeCheckSourceShaError)
		return err
	}

	if in.Method != "" {
		method, ok := in.Method.Check()
		if !ok {
			err = errors.WithI18nKey(err, i18n.PullrequestMergeCheckMethodError)
			return err
		}

		in.Method = method
	}

	// cleanup title / message (NOTE: git doesn't support white space only)
	in.Title = strings.TrimSpace(in.Title)
	in.Message = strings.TrimSpace(in.Message)

	if (in.Method == MergeMethodRebase || in.Method == MergeMethodFastForward) &&
		(in.Title != "" || in.Message != "") {
		err = errors.WithI18nKey(err, i18n.PullrequestMergeCheckTitleError)
		return err
	}

	return nil
}

// MergeResponse 合并响应
type MergeResponse struct {
	// --- 核心结果字段 ---
	SHA           string `json:"sha"`           // 合并成功后生成的 Commit SHA
	BranchDeleted bool   `json:"branchDeleted"` // 是否自动删除了源分支

	// --- 规则相关 ---
	// 即使合并成功，也可能存在被"绕过"的规则（比如管理员强制合并）
	// 这里列出的是那些"虽然违规但被允许绕过"的规则详情
	RuleViolations []RuleViolations `json:"ruleViolations"`

	// --- Dry Run (试运行) 专用字段 ---
	// 当请求参数 dry_run=true 时，下面这些字段才会有值
	DryRun         bool               `json:"dryRun"`         // 是否为试运行模式
	Mergeable      bool               `json:"mergeable"`      // 是否无代码冲突
	ConflictFiles  []string           `json:"conflictFiles"`  // 如果有冲突，列出文件名
	AllowedMethods []enum.MergeMethod `json:"allowedMethods"` // 当前规则允许的合并方式（如只允许 squash）
}

// MergeViolations 合并冲突和规则违规
type MergeViolations struct {
	Message        string           `json:"message"`        // 错误摘要信息
	ConflictFiles  []string         `json:"conflictFiles"`  // 代码冲突的文件列表（Git 层面冲突）
	RuleViolations []RuleViolations `json:"ruleViolations"` // 规则拦截详情（业务规则冲突）
}

// RuleViolations 规则违规详情
type RuleViolations struct {
	Rule       RuleInfo    `json:"rule"`       // 违规的规则元数据
	Bypassable bool        `json:"bypassable"` // 是否可绕过
	Bypassed   bool        `json:"bypassed"`   // 是否已绕过
	Violations []Violation `json:"violations"` // 具体违规信息列表
}

// RuleInfo 规则元数据
type RuleInfo struct {
	ID      int64 `json:"-"`
	Buildin bool  `json:"buildin"` // 是否为内置规则
}

// Violation 具体违规信息
type Violation struct {
	Code    string `json:"code"`    // 违规码，用于唯一标识违规类型
	Message string `json:"message"` // 违规详情描述
	Params  []any  `json:"params"`  // 违规参数，用于格式化违规详情描述
}

type EventTrigger struct {
	Type string `json:"type"` // pull request 操作，例如 create, close, reopen
}

// EventTriggerType 事件触发类型常量
const (
	EventTriggerTypeCreate = "create"
	EventTriggerTypeClose  = "close"
	EventTriggerTypeReopen = "reopen"
)

// Check 校验事件触发类型是否有效
func (e *EventTrigger) Check() error {
	switch e.Type {
	case EventTriggerTypeCreate, EventTriggerTypeClose, EventTriggerTypeReopen:
		return nil
	default:
		return errors.WithI18nKey(nil, i18n.PullrequestEventTriggerInvalidType)
	}
}
