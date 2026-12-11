// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      mengyutong <mengyutong@chandao.com>

package artifact

import (
	"context"
	"net/http"

	model "github.com/easysoft/gitfox-community/app/model/artifact"
	pkgErrors "github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

// IPathDownloadResolver 是付费版本按制品格式扩展路径下载的接口。
// Community 实现 file 格式，Pro 可注入 Maven 等格式实现。
type IPathDownloadResolver interface {
	ResolvePathAsset(ctx context.Context, view *model.ArtifactView, remainingPath []string) (*model.ArtifactAsset, error)
}

// NoopPathDownloadResolver 是 Community 的默认实现。
type NoopPathDownloadResolver struct{}

var _ IPathDownloadResolver = (*NoopPathDownloadResolver)(nil)

// NewNoopPathDownloadResolver 创建 Community 路径下载扩展实现。
func NewNoopPathDownloadResolver() *NoopPathDownloadResolver {
	return &NoopPathDownloadResolver{}
}

// ResolvePathAsset 拒绝 Community 未支持的格式。
func (r *NoopPathDownloadResolver) ResolvePathAsset(
	_ context.Context,
	view *model.ArtifactView,
	_ []string,
) (*model.ArtifactAsset, error) {
	return nil, pkgErrors.WithHttpStatus(
		pkgErrors.WithI18nKey(
			pkgErrors.BadRequest.Newf("unsupported format for path download: %s", view.Format),
			i18n.ArtifactUnsupportedFormat,
		),
		http.StatusBadRequest,
	)
}
