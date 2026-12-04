/*
 * @copyright: Copyright 2009-2026 禅道软件（青岛）有限公司(ZenTao Software (Qingdao) Co., Ltd. www.zentao.net)
 * @license: ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
 * @author: mengyutong <mengyutong@chandao.com>
 */
package artifact

import model "github.com/easysoft/gitfox-community/app/model/artifact"

// ArtifactFormatPolicy decides which artifact formats are available to the
// current edition. The community edition only enables the basic formats.
type ArtifactFormatPolicy interface {
	IsCreateFormatAllowed(format model.ArtifactFormat) bool
}

// CommunityArtifactFormatPolicy is the community-edition policy.
type CommunityArtifactFormatPolicy struct{}

var _ ArtifactFormatPolicy = (*CommunityArtifactFormatPolicy)(nil)

// NewCommunityArtifactFormatPolicy creates the community-edition policy.
func NewCommunityArtifactFormatPolicy() *CommunityArtifactFormatPolicy {
	return &CommunityArtifactFormatPolicy{}
}

// IsCreateFormatAllowed reports whether a format may be used to create a view.
func (*CommunityArtifactFormatPolicy) IsCreateFormatAllowed(format model.ArtifactFormat) bool {
	switch format {
	case model.ArtifactFileFormat, model.ArtifactRawFormat, model.ArtifactContainerFormat:
		return true
	default:
		return false
	}
}
