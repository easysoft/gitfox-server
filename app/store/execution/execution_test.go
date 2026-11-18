// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package execution

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/easysoft/gitfox-community/app/constant"
	"github.com/easysoft/gitfox-community/pkg/utils/datetime"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&Execution{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}
	return &Store{db: db}
}

func createExecution(t *testing.T, store *Store, trigger, status, ref, commit string) {
	t.Helper()

	execution := &Execution{
		PipelineID: 1,
		Trigger:    trigger,
		Status:     status,
		Commit:     commit,
		Ref:        ref,
		Params:     sql.NullString{String: `{"INNER_PIPELINE":"true"}`, Valid: true},
	}
	if err := store.db.Create(execution).Error; err != nil {
		t.Fatalf("create execution failed: %v", err)
	}
}

func TestPullReqExecutionStatus(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	const sha = "abc123"

	t.Run("no executions", func(t *testing.T) {
		t.Parallel()

		store := newTestStore(t)
		status, err := store.PullReqExecutionStatus(ctx, 7, sha, time.Time{})
		if err != nil {
			t.Fatalf("query failed: %v", err)
		}
		if status.Exists || status.Incomplete {
			t.Fatalf("expected not exists and not incomplete, got %+v", status)
		}
	})

	tests := []struct {
		name           string
		trigger        string
		status         constant.CIStatus
		ref            string
		commit         string
		prID           uint
		sha            string
		wantExists     bool
		wantIncomplete bool
	}{
		{
			name:           "running pullreq execution",
			trigger:        string(constant.TriggerActionPullReqCreated),
			status:         constant.CIStatusRunning,
			ref:            "refs/pullreq/7/head",
			commit:         sha,
			prID:           7,
			sha:            sha,
			wantExists:     true,
			wantIncomplete: true,
		},
		{
			name:           "pending pullreq execution",
			trigger:        string(constant.TriggerActionPullReqCreated),
			status:         constant.CIStatusPending,
			ref:            "refs/pullreq/8/head",
			commit:         sha,
			prID:           8,
			sha:            sha,
			wantExists:     true,
			wantIncomplete: true,
		},
		{
			name:           "finished execution",
			trigger:        string(constant.TriggerActionPullReqCreated),
			status:         constant.CIStatusSuccess,
			ref:            "refs/pullreq/9/head",
			commit:         sha,
			prID:           9,
			sha:            sha,
			wantExists:     true,
			wantIncomplete: false,
		},
		{
			name:           "other trigger",
			trigger:        string(constant.TriggerActionBranchUpdated),
			status:         constant.CIStatusRunning,
			ref:            "refs/pullreq/10/head",
			commit:         sha,
			prID:           10,
			sha:            sha,
			wantExists:     false,
			wantIncomplete: false,
		},
		{
			name:           "other ref",
			trigger:        string(constant.TriggerActionPullReqCreated),
			status:         constant.CIStatusRunning,
			ref:            "refs/heads/main",
			commit:         sha,
			prID:           11,
			sha:            sha,
			wantExists:     false,
			wantIncomplete: false,
		},
		{
			name:           "other commit",
			trigger:        string(constant.TriggerActionPullReqCreated),
			status:         constant.CIStatusRunning,
			ref:            "refs/pullreq/12/head",
			commit:         "def456",
			prID:           12,
			sha:            sha,
			wantExists:     false,
			wantIncomplete: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := newTestStore(t)
			createExecution(t, store, tt.trigger, string(tt.status), tt.ref, tt.commit)

			status, err := store.PullReqExecutionStatus(ctx, tt.prID, tt.sha, time.Time{})
			if err != nil {
				t.Fatalf("query failed: %v", err)
			}
			if status.Exists != tt.wantExists || status.Incomplete != tt.wantIncomplete {
				t.Fatalf("expected exists=%v incomplete=%v, got %+v", tt.wantExists, tt.wantIncomplete, status)
			}
		})
	}

	t.Run("mixed finished and running", func(t *testing.T) {
		t.Parallel()

		store := newTestStore(t)
		createExecution(t, store, string(constant.TriggerActionPullReqCreated), string(constant.CIStatusSuccess), "refs/pullreq/13/head", sha)
		createExecution(t, store, string(constant.TriggerActionPullReqCreated), string(constant.CIStatusRunning), "refs/pullreq/13/head", sha)

		status, err := store.PullReqExecutionStatus(ctx, 13, sha, time.Time{})
		if err != nil {
			t.Fatalf("query failed: %v", err)
		}
		if !status.Exists || !status.Incomplete {
			t.Fatalf("expected exists and incomplete, got %+v", status)
		}
	})

	t.Run("created before lower bound is ignored", func(t *testing.T) {
		t.Parallel()

		store := newTestStore(t)
		createdAt := datetime.Local(time.Now().Add(-time.Hour).In(datetime.CST))
		execution := &Execution{
			PipelineID:  1,
			Trigger:     string(constant.TriggerActionPullReqCreated),
			Status:      string(constant.CIStatusSuccess),
			Commit:      sha,
			Ref:         "refs/pullreq/14/head",
			CreatedDate: &createdAt,
		}
		// SkipHooks 避免 BeforeCreate 把 createdDate 覆盖成当前时间。
		if err := store.db.Session(&gorm.Session{SkipHooks: true}).Create(execution).Error; err != nil {
			t.Fatalf("create execution failed: %v", err)
		}

		status, err := store.PullReqExecutionStatus(ctx, 14, sha, time.Now().Add(-30*time.Minute))
		if err != nil {
			t.Fatalf("query failed: %v", err)
		}
		if status.Exists {
			t.Fatalf("expected execution before lower bound to be ignored, got %+v", status)
		}

		status, err = store.PullReqExecutionStatus(ctx, 14, sha, time.Now().Add(-2*time.Hour))
		if err != nil {
			t.Fatalf("query failed: %v", err)
		}
		if !status.Exists {
			t.Fatalf("expected execution after lower bound to be found, got %+v", status)
		}
	})
}
