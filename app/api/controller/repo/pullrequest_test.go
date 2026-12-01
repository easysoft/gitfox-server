// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package repo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/easysoft/gitfox-community/app/api/utils/resp"
	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/gin-gonic/gin"
)

func TestGetReqQueryParamIDAndPath(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		wantErr i18n.I18nKey
		wantArg string
		want    string
	}{
		{
			name: "valid_branches",
			body: `{"source":"refs/heads/dev","target":"refs/heads/main"}`,
			want: "refs/heads/main...refs/heads/dev",
		},
		{
			name:    "empty_branch_component",
			body:    `{"source":"refs/heads/","target":"refs/heads/"}`,
			wantErr: i18n.PullrequestSourceBranchInvalid,
			wantArg: "refs/heads/",
		},
		{
			name:    "invalid_target",
			body:    `{"source":"dev","target":"feature/"}`,
			wantErr: i18n.PullrequestTargetBranchInvalid,
			wantArg: "feature/",
		},
		{
			name:    "missing_source",
			body:    `{"target":"main"}`,
			wantErr: i18n.PullrequestBodyParamError,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest(http.MethodPost, "/repos/15/merge-check", strings.NewReader(c.body))
			ctx.Request.Header.Set("Content-Type", "application/json")
			ctx.Params = gin.Params{{Key: "id", Value: "15"}}

			_, got, err := GetReqQueryParamIDAndPath(ctx)
			if c.wantErr != "" {
				if err == nil {
					t.Fatalf("GetReqQueryParamIDAndPath() err=nil, want i18n key %q", c.wantErr)
				}
				if key := errors.GetI18nKey(err); key != c.wantErr {
					t.Fatalf("GetReqQueryParamIDAndPath() i18nKey=%q, want %q", key, c.wantErr)
				}
				if c.wantArg != "" {
					args := errors.GetI18nArgs(err)
					if len(args) != 1 || args[0] != c.wantArg {
						t.Fatalf("GetReqQueryParamIDAndPath() i18nArgs=%v, want [%q]", args, c.wantArg)
					}
					assertErrorMessage(t, ctx, recorder, err, c.wantErr, c.wantArg)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetReqQueryParamIDAndPath() unexpected err=%v", err)
			}
			if got != c.want {
				t.Fatalf("GetReqQueryParamIDAndPath() path=%q, want %q", got, c.want)
			}
		})
	}
}

// assertErrorMessage 校验错误经 resp 渲染后包含无效参数值。
func assertErrorMessage(t *testing.T, ctx *gin.Context, recorder *httptest.ResponseRecorder, err error, key i18n.I18nKey, arg string) {
	t.Helper()
	resp.BadRequest(ctx, err)
	var body struct {
		Message string `json:"message"`
	}
	if unmarshalErr := json.Unmarshal(recorder.Body.Bytes(), &body); unmarshalErr != nil {
		t.Fatalf("unmarshal response body: %v", unmarshalErr)
	}
	want := i18n.TWithLocale("zh-CN", string(key), arg)
	if body.Message != want {
		t.Fatalf("response message=%q, want %q", body.Message, want)
	}
	if !strings.Contains(body.Message, arg) || strings.Contains(body.Message, "%s") {
		t.Fatalf("response message=%q does not include invalid argument %q", body.Message, arg)
	}
}
