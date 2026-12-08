// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package artifact

// Batch download tests live with the file-asset service tests.

import (
	"context"
	"testing"

	model "github.com/easysoft/gitfox-community/app/model/artifact"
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

func TestResolveAssetInViewRejectsUnsupportedFormatWithBadRequest(t *testing.T) {
	svc := &Service{}
	view := &model.ArtifactView{Format: model.ArtifactRawFormat}
	_, err := svc.resolveAssetInView(context.Background(), view, []string{"package", "1.0.0", "file.jar"})
	if err == nil {
		t.Fatal("unsupported format unexpectedly accepted")
	}
	if got := errors.GetI18nKey(err); got != i18n.ArtifactUnsupportedFormat {
		t.Fatalf("i18n key = %q, want %q", got, i18n.ArtifactUnsupportedFormat)
	}
	if got := errors.GetHttpStatus(err); got != 400 {
		t.Fatalf("http status = %d, want 400", got)
	}
}

func TestMapPathAssetNotFoundUsesNotFoundStatus(t *testing.T) {
	err := mapPathAssetNotFound(errors.ErrResourceNotFound, i18n.ArtifactProtocolAssetNotFound)
	if got := errors.GetI18nKey(err); got != i18n.ArtifactProtocolAssetNotFound {
		t.Fatalf("i18n key = %q, want %q", got, i18n.ArtifactProtocolAssetNotFound)
	}
	if got := errors.GetHttpStatus(err); got != 404 {
		t.Fatalf("http status = %d, want 404", got)
	}
}
