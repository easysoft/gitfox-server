// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package artifact

import (
	"context"

	model "github.com/easysoft/gitfox-community/app/model/artifact"
	"github.com/easysoft/gitfox-community/pkg/database"

	"gorm.io/gorm"
)

var _ MetaAssetInterface = (*metaAssets)(nil)

type metaAssets struct{ db *gorm.DB }

func (s *metaAssets) Create(ctx context.Context, newObj *model.CreateArtifactMetaAsset) (*model.ArtifactMetaAsset, error) {
	if err := validatorEmpty(newObj.ArtifactID, newObj.Path, newObj.ArtifactID, newObj.Format); err != nil {
		return nil, err
	}
	if err := model.ValidateAssetRank(newObj.Rank); err != nil {
		return nil, err
	}
	var row artifactMetaAsset
	row.ArtifactLibID = newObj.ArtifactID
	row.Format = string(newObj.Format)
	row.Path = newObj.Path
	row.ContentType = newObj.ContentType
	row.Rank = string(newObj.Rank)
	row.BlobID = newObj.BlobID
	row.CheckSum = newObj.CheckSum
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}
	return metaAssetToModel(&row), nil
}

func (s *metaAssets) GetById(ctx context.Context, metaAssetId int64) (*model.ArtifactMetaAsset, error) {
	var row artifactMetaAsset
	if err := s.db.WithContext(ctx).First(&row, metaAssetId).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}
	return metaAssetToModel(&row), nil
}

func (s *metaAssets) GetByPath(ctx context.Context, path string, artifactID int64, format model.ArtifactFormat) (*model.ArtifactMetaAsset, error) {
	if err := validatorEmpty(path, artifactID, format); err != nil {
		return nil, err
	}
	var row artifactMetaAsset
	q := artifactMetaAsset{Path: path, ArtifactLibID: artifactID, Format: string(format)}
	if err := s.db.WithContext(ctx).Where(&q).Where("deleted = 0").First(&row).Error; err != nil {
		return nil, database.ProcessSQLErrorf(ctx, err)
	}
	return metaAssetToModel(&row), nil
}

// CountActiveByBlobID returns active metadata references to a blob. Metadata
// and regular assets share the blob deduplication table, so both reference
// types must be checked before a blob can be soft-deleted.
func (s *metaAssets) CountActiveByBlobID(ctx context.Context, blobID int64) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&artifactMetaAsset{}).
		Where("blobID = ? AND deleted = 0", blobID).Count(&count).Error; err != nil {
		return 0, database.ProcessSQLErrorf(ctx, err)
	}
	return count, nil
}

func (s *metaAssets) Update(ctx context.Context, metaAsset *model.ArtifactMetaAsset) error {
	row := metaAssetFromModel(metaAsset)
	if err := s.db.WithContext(ctx).Save(row).Error; err != nil {
		return database.ProcessSQLErrorf(ctx, err)
	}
	return nil
}

func (s *metaAssets) DeleteById(ctx context.Context, metaAssetId int64) error {
	result := s.db.WithContext(ctx).Delete(&artifactMetaAsset{}, metaAssetId)
	if result.Error != nil {
		return database.ProcessSQLErrorf(ctx, result.Error)
	}
	if result.RowsAffected == 0 {
		return model.ErrMetaAssetNoItemDeleted
	}
	return nil
}
