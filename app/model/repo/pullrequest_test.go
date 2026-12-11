// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mazhiyuan <mazhiyuan@gitfox.com>

package repo

import (
	"testing"

	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

func TestBranchCompareRequestCheck(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		target    string
		wantKey   i18n.I18nKey
		wantError bool
	}{
		{"plain_branches", "main", "dev", "", false},
		{"nested_branches", "feature/login", "release/4.6", "", false},
		{"full_refs", "refs/heads/main", "refs/heads/dev", "", false},
		{"encoded_branch", "mg%2Ftest01", "main", "", false},
		{"leading_digit", "1.0-hotfix", "main", "", false},

		{"empty_source", "", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"blank_source", "  ", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"empty_target", "main", "", i18n.PullrequestTargetBranchInvalid, true},
		{"blank_target", "main", "  ", i18n.PullrequestTargetBranchInvalid, true},
		{"ref_prefix_only_source", "refs/heads/", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"ref_prefix_only_target", "main", "refs/heads/", i18n.PullrequestTargetBranchInvalid, true},
		{"trailing_slash", "feature/", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"double_dot", "a...b", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"leading_hyphen", "-x", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"space_in_name", "feat x", "main", i18n.PullrequestSourceBranchInvalid, true},
		{"encoded_trailing_slash", "feature%2F", "main", i18n.PullrequestSourceBranchInvalid, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := &BranchCompareRequest{Source: c.source, Target: c.target}
			err := in.Check()
			if (err != nil) != c.wantError {
				t.Fatalf("Check(%q, %q) err=%v, wantError=%v", c.source, c.target, err, c.wantError)
			}
			if err != nil {
				if key := errors.GetI18nKey(err); key != c.wantKey {
					t.Fatalf("Check(%q, %q) i18nKey=%q, wantKey=%q", c.source, c.target, key, c.wantKey)
				}
				wantArg := c.source
				if c.wantKey == i18n.PullrequestTargetBranchInvalid {
					wantArg = c.target
				}
				args := errors.GetI18nArgs(err)
				if len(args) != 1 || args[0] != wantArg {
					t.Fatalf("Check(%q, %q) i18nArgs=%v, want [%q]", c.source, c.target, args, wantArg)
				}
			}
		})
	}
}
