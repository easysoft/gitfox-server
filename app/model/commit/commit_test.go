// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package commit

import (
	"testing"

	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

func TestReqForGetValidate(t *testing.T) {
	cases := []struct {
		name    string
		sha     string
		wantSHA string
		wantKey i18n.I18nKey
		wantArg string
	}{
		{name: "full_sha", sha: "0123456789abcdef0123456789abcdef01234567", wantSHA: "0123456789abcdef0123456789abcdef01234567"},
		{name: "short_sha", sha: "abc1234", wantSHA: "abc1234"},
		{name: "min_length_sha", sha: "abcd", wantSHA: "abcd"},
		{name: "uppercase_sha", sha: "ABC1234", wantSHA: "abc1234"},
		{name: "sha_with_spaces", sha: " abc1234 ", wantSHA: "abc1234"},

		{name: "too_short", sha: "1", wantKey: i18n.CommitShaInvalid, wantArg: "1"},
		{name: "branch_name", sha: "main", wantKey: i18n.CommitShaInvalid, wantArg: "main"},
		{name: "nested_ref", sha: "feature/x", wantKey: i18n.CommitShaInvalid, wantArg: "feature/x"},
		{name: "non_hex_char", sha: "g1234", wantKey: i18n.CommitShaInvalid, wantArg: "g1234"},
		{name: "empty", sha: "", wantKey: i18n.CommitShaRequired},
		{name: "blank", sha: "   ", wantKey: i18n.CommitShaRequired},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := &ReqForGet{SHA: c.sha}
			err := in.Validate()
			if c.wantKey != "" {
				if err == nil {
					t.Fatalf("Validate(%q) err=nil, want i18n key %q", c.sha, c.wantKey)
				}
				if key := errors.GetI18nKey(err); key != c.wantKey {
					t.Fatalf("Validate(%q) i18nKey=%q, wantKey=%q", c.sha, key, c.wantKey)
				}
				if c.wantArg != "" {
					args := errors.GetI18nArgs(err)
					if len(args) != 1 || args[0] != c.wantArg {
						t.Fatalf("Validate(%q) i18nArgs=%v, want [%q]", c.sha, args, c.wantArg)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate(%q) unexpected err=%v", c.sha, err)
			}
			if in.SHA != c.wantSHA {
				t.Fatalf("Validate(%q) sha=%q, want %q", c.sha, in.SHA, c.wantSHA)
			}
		})
	}
}
