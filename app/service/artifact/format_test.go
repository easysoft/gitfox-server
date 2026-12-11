/*
 * @copyright: Copyright 2009-2026 禅道软件（青岛）有限公司(ZenTao Software (Qingdao) Co., Ltd. www.zentao.net)
 * @license: ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
 * @author: mengyutong <mengyutong@chandao.com>
 */
package artifact

import (
	"context"
	"testing"

	model "github.com/easysoft/gitfox-community/app/model/artifact"
	pkgErrors "github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
)

func TestCommunityArtifactFormatPolicy(t *testing.T) {
	policy := NewCommunityArtifactFormatPolicy()
	cases := []struct {
		format model.ArtifactFormat
		want   bool
	}{
		{model.ArtifactFileFormat, true},
		{model.ArtifactRawFormat, true},
		{model.ArtifactContainerFormat, true},
		{model.ArtifactMavenFormat, false},
	}

	for _, tc := range cases {
		if got := policy.IsCreateFormatAllowed(tc.format); got != tc.want {
			t.Errorf("IsCreateFormatAllowed(%q) = %v, want %v", tc.format, got, tc.want)
		}
	}
}

func TestCreateLibRejectsUnavailableFormatInCommunity(t *testing.T) {
	svc := &Service{formatPolicy: NewCommunityArtifactFormatPolicy()}
	_, err := svc.CreateLib(context.Background(), &model.CreateArtifactLibReq{
		Name:   "maven-repo",
		Code:   "maven-repo",
		Format: string(model.ArtifactMavenFormat),
		Mode:   string(model.ArtifactModeHosted),
	})
	if err == nil {
		t.Fatal("expected community edition to reject maven format")
	}
	if got := pkgErrors.GetI18nKey(err); got != i18n.ArtifactLibFormatNotAllowed {
		t.Fatalf("i18n key = %q, want %q", got, i18n.ArtifactLibFormatNotAllowed)
	}
}
