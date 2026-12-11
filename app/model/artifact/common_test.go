// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package artifact

import (
	"encoding/json"
	"testing"

	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

func TestCreateArtifactViewReq_Validate(t *testing.T) {
	cases := []struct {
		name    string
		req     CreateArtifactLibReq
		wantErr bool
		wantKey i18n.I18nKey // 为空表示不校验
	}{
		{name: "file 保持原有规则并允许中文", req: CreateArtifactLibReq{Name: "测试.Test_name-01", Code: "file-repo", Format: "file"}, wantErr: false},
		{name: "raw 允许中文", req: CreateArtifactLibReq{Name: "测试raw", Code: "raw-repo", Format: "raw"}, wantErr: false},
		{name: "maven hosted 模式", req: CreateArtifactLibReq{Name: "Maven_Repo-1.0", Code: "maven-repo", Format: "maven", Mode: "hosted"}, wantErr: false},
		{name: "maven 名称允许中文", req: CreateArtifactLibReq{Name: "测试maven", Code: "maven-repo", Format: "maven", Mode: "hosted"}, wantErr: false},
		{name: "maven 模式必填", req: CreateArtifactLibReq{Name: "Maven_Repo-1.0", Code: "maven-repo", Format: "maven"}, wantErr: true, wantKey: i18n.ArtifactLibModeRequired},
		{name: "maven 旧版本模式非法", req: CreateArtifactLibReq{Name: "Maven_Repo-1.0", Code: "maven-repo", Format: "maven", Mode: "release"}, wantErr: true, wantKey: i18n.ArtifactLibModeInvalid},
		{name: "非 maven 忽略 mode", req: CreateArtifactLibReq{Name: "file-repo", Code: "file-repo", Format: "file", Mode: "hosted"}, wantErr: false},
		{name: "container 允许英文字母数字和分隔符", req: CreateArtifactLibReq{Name: "my.container_01", Code: "container-repo", Format: "container"}, wantErr: false},
		{name: "container 名称允许中文", req: CreateArtifactLibReq{Name: "测试container", Code: "container-repo", Format: "container"}, wantErr: false},
		{name: "空名称", req: CreateArtifactLibReq{Name: "   ", Code: "file-repo", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactLibNameRequired},
		{name: "非法字符 /", req: CreateArtifactLibReq{Name: "bad/name", Code: "file-repo", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactLibNameInvalidChars},
		{name: "maven 名称非法字符 /", req: CreateArtifactLibReq{Name: "bad/name", Code: "maven-repo", Format: "maven", Mode: "hosted"}, wantErr: true, wantKey: i18n.ArtifactLibNameInvalidChars},
		{name: "非法字符 空白", req: CreateArtifactLibReq{Name: "bad name", Code: "file-repo", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactLibNameInvalidChars},
		{name: "不支持的 format", req: CreateArtifactLibReq{Name: "ok", Code: "rpm-repo", Format: "rpm"}, wantErr: true, wantKey: i18n.ArtifactLibFormatInvalid},
		{name: "空 format", req: CreateArtifactLibReq{Name: "ok", Code: "empty-format", Format: ""}, wantErr: true, wantKey: i18n.ArtifactLibFormatRequired},
		{name: "空白 format", req: CreateArtifactLibReq{Name: "ok", Code: "blank-format", Format: "   "}, wantErr: true, wantKey: i18n.ArtifactLibFormatRequired},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			err := req.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil; req=%+v", tc.req)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v; req=%+v", err, tc.req)
			}
			if tc.wantKey != "" && err != nil {
				if got := errors.GetI18nKey(err); got != tc.wantKey {
					t.Fatalf("expected i18n key %q, got %q; req=%+v", tc.wantKey, got, tc.req)
				}
			}
		})
	}
}

func TestCreateArtifactViewReq_ValidateModeNormalization(t *testing.T) {
	mavenReq := CreateArtifactLibReq{
		Name:   "maven-repo",
		Code:   "maven-repo",
		Format: "maven",
		Mode:   " Hosted ",
	}
	if err := mavenReq.Validate(); err != nil {
		t.Fatalf("unexpected maven validation error: %v", err)
	}
	if mavenReq.Mode != string(ArtifactModeHosted) {
		t.Fatalf("expected normalized maven mode %q, got %q", ArtifactModeHosted, mavenReq.Mode)
	}

	fileReq := CreateArtifactLibReq{
		Name:   "file-repo",
		Code:   "file-repo",
		Format: "file",
		Mode:   string(ArtifactModeHosted),
	}
	if err := fileReq.Validate(); err != nil {
		t.Fatalf("unexpected file validation error: %v", err)
	}
	if fileReq.Mode != "" {
		t.Fatalf("expected non-maven mode to be cleared, got %q", fileReq.Mode)
	}
}

func TestRefreshTreeReq_Validate(t *testing.T) {
	cases := []struct {
		name    string
		format  string
		wantErr bool
	}{
		{name: "空 format 视为 all", format: "", wantErr: false},
		{name: "all", format: "all", wantErr: false},
		{name: "file", format: "file", wantErr: false},
		{name: "maven", format: "maven", wantErr: false},
		{name: "container", format: "container", wantErr: false},
		{name: "helm", format: "helm", wantErr: true},
		{name: "不支持的 format", format: "rpm", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &RefreshTreeReq{Format: tc.format}
			err := r.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil; format=%q", tc.format)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v; format=%q", err, tc.format)
			}
		})
	}
}

func TestCreateGroupReq_Validate(t *testing.T) {
	cases := []struct {
		name    string
		req     CreateGroupReq
		wantErr bool
		wantKey i18n.I18nKey
	}{
		{name: "artifactID 为 0", req: CreateGroupReq{ArtifactID: 0, Names: "a", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupArtifactidRequired},
		{name: "format 为空（由服务端按 view.Format 回填，不再校验）", req: CreateGroupReq{ArtifactID: 1, Names: "a", Format: ""}, wantErr: false},
		{name: "format 未知但未启用校验（服务端回填后才生效）", req: CreateGroupReq{ArtifactID: 1, Names: "a", Format: "rpm"}, wantErr: false},
		{name: "段内允许英文点", req: CreateGroupReq{ArtifactID: 1, Names: "a.b.c", Format: "file"}, wantErr: false},
		{name: "names 含空段", req: CreateGroupReq{ArtifactID: 1, Names: "a//b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNamesInvalid},
		{name: "container 禁嵌套", req: CreateGroupReq{ArtifactID: 1, Names: "a/b", Format: "container"}, wantErr: true, wantKey: i18n.ArtifactGroupContainerNoNesting},
		{name: "container 单级合法", req: CreateGroupReq{ArtifactID: 1, Names: "a", Format: "container"}, wantErr: false},
		{name: "file 多级路径合法", req: CreateGroupReq{ArtifactID: 1, Names: "a/b/c", Format: "file"}, wantErr: false},
		{name: "点号属于段名的一部分", req: CreateGroupReq{ArtifactID: 1, Names: "a.b/c.d", Format: "file"}, wantErr: false},

		// —— 字符集禁用 ——
		{name: "段内含空格", req: CreateGroupReq{ArtifactID: 1, Names: "a b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含 Tab", req: CreateGroupReq{ArtifactID: 1, Names: "a\tb", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含换行", req: CreateGroupReq{ArtifactID: 1, Names: "a\nb", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含回车", req: CreateGroupReq{ArtifactID: 1, Names: "a\rb", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含全角空格", req: CreateGroupReq{ArtifactID: 1, Names: "a　b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含反斜杠", req: CreateGroupReq{ArtifactID: 1, Names: "a\\b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含冒号", req: CreateGroupReq{ArtifactID: 1, Names: "a:b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含星号", req: CreateGroupReq{ArtifactID: 1, Names: "a*b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含问号", req: CreateGroupReq{ArtifactID: 1, Names: "a?b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含双引号", req: CreateGroupReq{ArtifactID: 1, Names: "a\"b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含小于号", req: CreateGroupReq{ArtifactID: 1, Names: "a<b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含大于号", req: CreateGroupReq{ArtifactID: 1, Names: "a>b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},
		{name: "段内含竖线", req: CreateGroupReq{ArtifactID: 1, Names: "a|b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameInvalidChars},

		// —— 首尾空白 ——
		{name: "段首空格", req: CreateGroupReq{ArtifactID: 1, Names: " a", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
		{name: "段尾空格", req: CreateGroupReq{ArtifactID: 1, Names: "a ", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
		{name: "段首 Tab", req: CreateGroupReq{ArtifactID: 1, Names: "\ta", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
		{name: "段首全角空格", req: CreateGroupReq{ArtifactID: 1, Names: "　a", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
		{name: "中间段首空格", req: CreateGroupReq{ArtifactID: 1, Names: "a/ b", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
		{name: "中间段尾空格", req: CreateGroupReq{ArtifactID: 1, Names: "a/b ", Format: "file"}, wantErr: true, wantKey: i18n.ArtifactGroupNameLeadingTrailingSpace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := tc.req
			err := req.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil; req=%+v", tc.req)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v; req=%+v", err, tc.req)
			}
			if tc.wantKey != "" && err != nil {
				if got := errors.GetI18nKey(err); got != tc.wantKey {
					t.Fatalf("expected i18n key %q, got %q; req=%+v", tc.wantKey, got, tc.req)
				}
			}
		})
	}
}

func TestBatchDownloadReqValidate(t *testing.T) {
	tests := []struct {
		name    string
		req     BatchDownloadReq
		wantIDs []int64
		wantKey i18n.I18nKey
	}{
		{
			name:    "deduplicates valid ids",
			req:     BatchDownloadReq{AssetIDList: []int64{7, 3, 7, 9}},
			wantIDs: []int64{7, 3, 9},
		},
		{
			name:    "rejects empty list",
			req:     BatchDownloadReq{},
			wantKey: i18n.ArtifactBatchDownloadEmpty,
		},
		{
			name:    "rejects non-positive id",
			req:     BatchDownloadReq{AssetIDList: []int64{1, 0}},
			wantKey: i18n.ArtifactBatchDownloadInvalidAssetId,
		},
		{
			name:    "rejects more than one hundred unique ids",
			req:     BatchDownloadReq{AssetIDList: uniqueIDs(101)},
			wantKey: i18n.ArtifactBatchDownloadTooMany,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if tt.wantKey != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantKey)
				}
				if got := errors.GetI18nKey(err); got != tt.wantKey {
					t.Fatalf("i18n key = %q, want %q", got, tt.wantKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(tt.req.AssetIDList) != len(tt.wantIDs) {
				t.Fatalf("asset ids = %v, want %v", tt.req.AssetIDList, tt.wantIDs)
			}
			for i := range tt.wantIDs {
				if tt.req.AssetIDList[i] != tt.wantIDs[i] {
					t.Fatalf("asset ids = %v, want %v", tt.req.AssetIDList, tt.wantIDs)
				}
			}
		})
	}
}

func TestBatchDownloadReqJSONField(t *testing.T) {
	var req BatchDownloadReq
	if err := json.Unmarshal([]byte(`{"assetIDList":[7,9]}`), &req); err != nil {
		t.Fatalf("unmarshal request: %v", err)
	}
	if len(req.AssetIDList) != 2 || req.AssetIDList[0] != 7 || req.AssetIDList[1] != 9 {
		t.Fatalf("assetIDList = %v, want [7 9]", req.AssetIDList)
	}
}

func TestBatchDownloadErrorsHaveBilingualTranslations(t *testing.T) {
	keys := []i18n.I18nKey{
		i18n.ArtifactBatchDownloadEmpty,
		i18n.ArtifactBatchDownloadTooMany,
		i18n.ArtifactBatchDownloadInvalidAssetId,
		i18n.ArtifactBatchDownloadAssetNotFound,
		i18n.ArtifactBatchDownloadFormatUnsupported,
		i18n.ArtifactBatchDownloadLibraryMismatch,
		i18n.ArtifactBatchDownloadPathInvalid,
		i18n.ArtifactBatchDownloadPathConflict,
		i18n.ArtifactBatchDownloadCreateError,
		i18n.ArtifactBatchDownloadPaidOnly,
	}

	for _, key := range keys {
		zh := i18n.TWithLocale("zh-CN", string(key))
		en := i18n.TWithLocale("en-US", string(key))
		if zh == "" || zh == string(key) {
			t.Fatalf("missing zh-CN translation for %s", key)
		}
		if en == "" || en == string(key) {
			t.Fatalf("missing en-US translation for %s", key)
		}
		if zh == en {
			t.Fatalf("zh-CN and en-US translations are identical for %s", key)
		}
	}
}

func uniqueIDs(count int) []int64 {
	ids := make([]int64, count)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	return ids
}
