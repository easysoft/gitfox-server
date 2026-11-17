// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package artifact

// Batch download tests live with the file-asset service tests.

import (
	"context"
	"testing"

	"github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

func TestNoopBatchDownloaderReturnsPaidFeatureError(t *testing.T) {
	i18n.InitGlobal(&i18n.ManagerConfig{
		AutoLoad:        true,
		TranslationsDir: "../../../resources/locales",
	})

	svc := NewNoopBatchDownloader()
	for _, locale := range []string{"zh-CN", "en-US"} {
		t.Run(locale, func(t *testing.T) {
			ctx := i18n.WithLocale(context.Background(), locale)
			archive, err := svc.PrepareBatchDownload(ctx, []int64{1})
			if archive != nil {
				t.Fatal("expected nil archive")
			}
			if err == nil {
				t.Fatal("expected paid feature error")
			}
			if got := errors.GetI18nKey(err); got != i18n.ArtifactBatchDownloadPaidOnly {
				t.Fatalf("i18n key = %q, want %q", got, i18n.ArtifactBatchDownloadPaidOnly)
			}
			if got := errors.GetHttpStatus(err); got != 400 {
				t.Fatalf("http status = %d, want 400", got)
			}
			want := i18n.TWithContext(ctx, string(i18n.ArtifactBatchDownloadPaidOnly))
			if got := err.Error(); got != want {
				t.Fatalf("error message = %q, want %q", got, want)
			}
		})
	}
}
