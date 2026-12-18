// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)
// @author      lidaogang <lidaogang@chandao.com>

package artifact

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/easysoft/gitfox-community/app/artifact/adapter"
	"github.com/easysoft/gitfox-community/app/artifact/adapter/generic"
	"github.com/easysoft/gitfox-community/app/artifact/adapter/raw"
	"github.com/easysoft/gitfox-community/app/constant"
	model "github.com/easysoft/gitfox-community/app/model/artifact"
	"github.com/easysoft/gitfox-community/pkg/database"
	pkgErrors "github.com/easysoft/gitfox-community/pkg/errors"
	"github.com/easysoft/gitfox-community/pkg/i18n"
	"github.com/easysoft/gitfox-community/pkg/utils/datetime"
)

// DownloadAsset 下载资产
func (s *Service) DownloadAsset(ctx context.Context, assetID int64) (io.ReadCloser, *model.ArtifactBlob, string, error) {
	asset, err := s.artStore.Assets().GetById(ctx, assetID)
	if err != nil {
		return nil, nil, "", pkgErrors.WithI18nKey(err, i18n.ArtifactAssetQueryError)
	}
	blob, err := s.artStore.Blobs().GetById(ctx, asset.BlobID)
	if err != nil {
		return nil, nil, "", pkgErrors.WithI18nKey(err, i18n.ArtifactBlobQueryError)
	}
	blobPath := adapter.BlobPath(blob.Ref)
	reader, err := s.fileStore.Open(ctx, blobPath)
	if err != nil {
		return nil, nil, "", pkgErrors.WithI18nKey(err, i18n.ArtifactDownloadOpenError)
	}
	return reader, blob, asset.Path, nil
}

// DownloadAssetByPath 按制品完整路径下载资源。
// 空间级: viewName/groupPath/packageName/version/fileName
// 代码库级: repo/repoIdentifier/viewName/groupPath/packageName/version/fileName
func (s *Service) DownloadAssetByPath(ctx context.Context, spaceCode string, filepath string) (io.ReadCloser, *model.ArtifactBlob, string, error) {
	segments := splitAndDecode(filepath)
	if len(segments) < 2 {
		return nil, nil, "", pathBadRequestError(
			pkgErrors.BadRequest.Newf("invalid filepath: need at least viewName/fileName, got %d segments", len(segments)),
			i18n.ArtifactFilepathInvalid,
		)
	}

	space, err := s.spaceStore.GetByCode(ctx, spaceCode)
	if err != nil {
		if pkgErrors.Is(err, pkgErrors.ErrResourceNotFound) {
			return nil, nil, "", pkgErrors.WithHttpStatus(err, http.StatusNotFound)
		}
		return nil, nil, "", pathInternalError(err, i18n.ArtifactSpaceQueryError)
	}

	var repoID int64
	var libName string
	var remainingPath []string

	if segments[0] == "repo" {
		if len(segments) < 4 {
			return nil, nil, "", pathBadRequestError(
				pkgErrors.BadRequest.New("invalid repo-level filepath: too few segments"),
				i18n.ArtifactFilepathInvalid,
			)
		}
		repoIdentifier := segments[1]
		repo, err := s.repoStore.GetBySpaceAndIdentifier(ctx, space.ID, repoIdentifier)
		if err != nil {
			return nil, nil, "", pathInternalError(err, i18n.ArtifactRepoQueryError)
		}
		repoID = int64(repo.ID)
		libName = segments[2]
		remainingPath = segments[3:]
	} else {
		libName = segments[0]
		remainingPath = segments[1:]
	}

	artifactLib, err := s.artStore.Views().GetByCode(ctx, int64(space.ID), repoID, libName)
	if err != nil {
		return nil, nil, "", pathInternalError(err, i18n.ArtifactLibQueryError)
	}

	asset, err := s.resolveAssetInView(ctx, artifactLib, remainingPath)
	if err != nil {
		if pkgErrors.Is(err, pkgErrors.ErrResourceNotFound) {
			return nil, nil, "", pathNotFoundError(err, i18n.ArtifactProtocolAssetNotFound)
		}
		return nil, nil, "", normalizePathDownloadError(err)
	}

	reader, blob, filename, err := s.DownloadAsset(ctx, asset.ID)
	if err != nil {
		return nil, nil, "", normalizePathDownloadError(err)
	}
	return reader, blob, filename, nil
}

func (s *Service) resolveAssetInView(ctx context.Context, view *model.ArtifactView, remainingPath []string) (*model.ArtifactAsset, error) {
	switch view.Format {
	case model.ArtifactFileFormat:
		return s.resolveFileFormatAsset(ctx, view.ID, view.Format, remainingPath)
	default:
		return s.pathResolver.ResolvePathAsset(ctx, view, remainingPath)
	}
}

func (s *Service) resolveFileFormatAsset(ctx context.Context, artifactID int64, format model.ArtifactFormat, remainingPath []string) (*model.ArtifactAsset, error) {
	if len(remainingPath) == 0 {
		return nil, pathBadRequestError(
			pkgErrors.BadRequest.New("empty remaining path"),
			i18n.ArtifactFilepathInvalid,
		)
	}

	fileName := remainingPath[len(remainingPath)-1]
	prefixSegments := remainingPath[:len(remainingPath)-1]

	if len(prefixSegments) == 0 {
		return nil, pathBadRequestError(
			pkgErrors.BadRequest.New("empty prefix path"),
			i18n.ArtifactFilepathInvalid,
		)
	}

	for i := len(prefixSegments); i > 0; i-- {
		treePath := "/" + strings.Join(prefixSegments[:i], "/")
		node, err := s.artStore.Nodes().GetByPath(ctx, artifactID, treePath, format)
		if err != nil {
			continue
		}
		if !(node.TargetID > 0) {
			continue
		}

		switch node.Type {
		case model.ArtifactTreeNodeTypeVersion:
			asset, err := s.artStore.Assets().GetVersionAsset(ctx, fileName, node.TargetID)
			return asset, mapPathAssetNotFound(err, i18n.ArtifactProtocolAssetNotFound)
		default:
			asset, err := s.artStore.Assets().GetGroupAsset(ctx, fileName, node.TargetID)
			return asset, mapPathAssetNotFound(err, i18n.ArtifactProtocolAssetNotFound)
		}
	}

	return nil, pathNotFoundError(
		pkgErrors.NotFound.Newf("artifact not found in tree: %s", strings.Join(prefixSegments, "/")),
		i18n.ArtifactProtocolAssetNotFound,
	)
}

// mapPathAssetNotFound 将 Store 的未找到错误映射为带 HTTP 404 状态的业务错误。
func mapPathAssetNotFound(err error, key i18n.I18nKey) error {
	if err == nil {
		return nil
	}
	if pkgErrors.Is(err, pkgErrors.ErrResourceNotFound) {
		return pathNotFoundError(pkgErrors.NotFound.New("artifact asset not found"), key)
	}
	return normalizePathDownloadError(err)
}

// pathBadRequestError 为路径解析错误设置 HTTP 400。
func pathBadRequestError(err error, key i18n.I18nKey) error {
	return pkgErrors.WithHttpStatus(pkgErrors.WithI18nKey(err, key), http.StatusBadRequest)
}

// pathNotFoundError 为资产未找到错误设置 HTTP 404。
func pathNotFoundError(err error, key i18n.I18nKey) error {
	return pkgErrors.WithHttpStatus(pkgErrors.WithI18nKey(err, key), http.StatusNotFound)
}

// normalizePathDownloadError 确保未知错误具有安全的状态码和 i18n key。
func normalizePathDownloadError(err error) error {
	if err == nil {
		return nil
	}

	httpStatus := pkgErrors.GetHttpStatus(err)
	if httpStatus >= http.StatusBadRequest && httpStatus < 600 {
		return err
	}
	if pkgErrors.GetI18nKey(err) == i18n.ErrorDefault || pkgErrors.GetType(err) == pkgErrors.DBError {
		return pathInternalError(err, i18n.ArtifactAssetQueryError)
	}
	return pkgErrors.WithHttpStatus(err, http.StatusInternalServerError)
}

// pathInternalError 为路径下载内部错误设置安全的 i18n key 和 HTTP 500。
func pathInternalError(err error, key i18n.I18nKey) error {
	return pkgErrors.WithHttpStatus(pkgErrors.WithI18nKey(err, key), http.StatusInternalServerError)
}

func splitAndDecode(filepath string) []string {
	trimmed := strings.Trim(filepath, "/")
	parts := strings.Split(trimmed, "/")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		decoded, err := url.PathUnescape(p)
		if err != nil {
			result = append(result, p)
		} else {
			result = append(result, decoded)
		}
	}
	return result
}

// Upload 上传资产
func (s *Service) Upload(ctx context.Context, view *adapter.ViewDescriptor, format model.ArtifactFormat, req *http.Request) ([]*adapter.SavedAsset, error) {
	var uploader adapter.ArtifactPackageUploader

	switch format {
	case model.ArtifactRawFormat:
		uploader = raw.NewUploader(s.fileStore, s.artStore, view)
	case model.ArtifactFileFormat:
		uploader = generic.NewUploader(s.fileStore, s.artStore, view)
	default:
		return nil, pkgErrors.WithI18nKey(
			errors.New("unsupported artifact format"),
			i18n.ArtifactUnsupportedFormat,
		)
	}

	if _, err := uploader.Serve(ctx, req); err != nil {
		return nil, wrapUploadError(err, i18n.ArtifactUploadServeError)
	}
	if err := uploader.IsValid(ctx); err != nil {
		_ = uploader.Cancel(ctx)
		return nil, wrapUploadError(err, i18n.ArtifactUploadValidateError)
	}
	if err := uploader.Save(ctx); err != nil {
		return nil, wrapUploadError(err, i18n.ArtifactUploadSaveError)
	}
	return uploader.GetAssets(), nil
}

func (s *Service) GetAsset(ctx context.Context, assetID int64) (*model.ArtifactAssetInfo, error) {
	return s.getAssetNodeInfo(ctx, assetID)
}

func (s *Service) ListAssetPage(ctx context.Context, req *model.ListAssetReq) (*database.PageResult[*model.ArtifactAssetInfo], error) {
	splitEntityID := req.EntityID.GetEntityID()

	if splitEntityID.Kind != constant.ArtifactEntityKindGroup &&
		splitEntityID.Kind != constant.ArtifactEntityKindVersion &&
		splitEntityID.Kind != constant.ArtifactEntityKindPackage &&
		splitEntityID.Kind != constant.ArtifactEntityKindAsset {
		return nil, pkgErrors.WithI18nKey(
			fmt.Errorf("entityID must be group.{id}, version.{id}, package.{id} or asset.{id}, got %s", req.EntityID),
			i18n.ArtifactEntityIdInvalid,
		)
	}

	pageResult, err := s.artStore.ListAssetsPage(ctx, req)
	if err != nil {
		return nil, pkgErrors.WithI18nKey(err, i18n.ArtifactAssetListError)
	}

	currentGroupPath := ""
	if splitEntityID.Kind == constant.ArtifactEntityKindGroup {
		group, err := s.artStore.Groups().GetEndpointById(ctx, splitEntityID.ID)
		if err != nil {
			return nil, pkgErrors.WithI18nKey(err, i18n.ArtifactGroupQueryError)
		}
		currentGroupPath = group.GroupPath()
	}

	results := make([]*model.ArtifactAssetInfo, 0, len(pageResult.Data))
	for _, a := range pageResult.Data {
		if info := s.toActiveAssetNodeInfo(ctx, a.Id); info != nil {
			if info.Metadata != nil {
				info.Metadata.AbsoluteGroup = info.Metadata.Group
				if currentGroupPath != "" {
					info.Metadata.Group = relativeListGroupPath(info.Metadata.Group, currentGroupPath)
				}
			}
			results = append(results, info)
		}
	}

	return &database.PageResult[*model.ArtifactAssetInfo]{
		Data:      results,
		Total:     pageResult.Total,
		Page:      pageResult.Page,
		PageSize:  pageResult.PageSize,
		TotalPage: pageResult.TotalPage,
	}, nil
}

// relativeListGroupPath 返回当前目录以下的子目录路径。
func relativeListGroupPath(groupPath, currentGroupPath string) string {
	group := strings.Trim(strings.ReplaceAll(groupPath, "\\", "/"), "/")
	current := strings.Trim(strings.ReplaceAll(currentGroupPath, "\\", "/"), "/")
	if group == "" {
		return "/"
	}
	if current == "" {
		return group
	}
	if group == current {
		return "/"
	}
	if strings.HasPrefix(group, current+"/") {
		return strings.TrimPrefix(group, current+"/")
	}
	return group
}

func (s *Service) toActiveAssetNodeInfo(ctx context.Context, assetID int64) *model.ArtifactAssetInfo {
	info, err := s.getAssetNodeInfo(ctx, assetID)
	if err != nil || info == nil || info.Status != string(model.ArtifactStatusOK) {
		return nil
	}
	return info
}

func (s *Service) getAssetNodeInfo(ctx context.Context, assetID int64) (*model.ArtifactAssetInfo, error) {
	dbAsset, err := s.artStore.Assets().GetById(ctx, assetID)
	if err != nil {
		if pkgErrors.Is(err, pkgErrors.ErrResourceNotFound) {
			return notFoundNodeInfo(), nil
		}
		return nil, pkgErrors.WithI18nKey(err, i18n.ArtifactAssetQueryError)
	}

	assetRes, err := s.artStore.GetAsset(ctx, assetID)
	if err != nil {
		if pkgErrors.Is(err, pkgErrors.ErrResourceNotFound) {
			return notFoundNodeInfo(), nil
		}
		return nil, pkgErrors.WithI18nKey(err, i18n.ArtifactAssetQueryError)
	}

	if dbAsset.VersionID.Valid && dbAsset.VersionID.Int64 > 0 {
		info, err := s.getVersionNodeInfo(ctx, dbAsset.VersionID.Int64)
		if err != nil {
			return nil, err
		}
		if info.Status != string(model.ArtifactStatusOK) {
			return info, nil
		}

		isContainer := info.Format == model.ArtifactContainerFormat
		var savedSize int64
		var savedOS, savedArch, savedLink string
		var savedImages []*model.ArtifactContainerImage
		var savedCreated, savedUpdated *datetime.Local
		if isContainer {
			savedSize = info.Size
			savedOS = info.OS
			savedArch = info.Arch
			savedLink = info.Link
			savedImages = info.Images
			savedCreated = info.Created
			savedUpdated = info.Updated
		} else {
			savedLink = info.Link
		}

		populateNodeInfoAssetFields(info, assetRes)

		if isContainer {
			info.Size = savedSize
			info.OS = savedOS
			info.Arch = savedArch
			info.Link = savedLink
			info.Images = savedImages
			info.Created = savedCreated
			info.Updated = savedUpdated
		} else {
			info.Link = savedLink
		}
		return info, nil
	}

	if dbAsset.GroupID.Valid && dbAsset.GroupID.Int64 > 0 {
		return s.getGroupAssetNodeInfo(ctx, dbAsset, assetRes)
	}

	if dbAsset.ArtifactID.Valid && dbAsset.ArtifactID.Int64 > 0 {
		return s.getStandaloneAssetNodeInfo(ctx, dbAsset, assetRes)
	}

	info := &model.ArtifactAssetInfo{
		Status: string(model.ArtifactStatusOK),
		Format: dbAsset.Format,
	}
	populateNodeInfoAssetFields(info, assetRes)
	return info, nil
}

func (s *Service) getStandaloneAssetNodeInfo(ctx context.Context, dbAsset *model.ArtifactAsset, assetRes *model.ArtifactAssetsRes) (*model.ArtifactAssetInfo, error) {
	lib, err := s.ParseSpaceLib(ctx, &model.SpaceRepoReq{ArtifactID: dbAsset.ArtifactID.Int64})
	if err != nil {
		return nil, err
	}

	info := &model.ArtifactAssetInfo{
		Status: string(model.ArtifactStatusOK),
		Format: dbAsset.Format,
		Metadata: &model.ArtifactPkgVerMetadata{
			Space: nodeInfoSpaceName(lib),
			Name:  filepath.Base(assetRes.Path),
		},
	}
	populateNodeInfoAssetFields(info, assetRes)
	info.ArtifactLibID = lib.ArtifactID
	info.Link = buildArtifactAssetLink(nodeInfoSpaceCode(lib), nodeInfoRepoIdentifier(lib), lib.ArtifactCode, string(dbAsset.Format), "", "", "", assetRes.Path)
	return info, nil
}

// BatchDownloadArchive 描述已校验、可按 ZIP 流写出的批量下载快照。
type BatchDownloadArchive interface {
	Name() string
}

// IBatchDownload 是批量下载付费能力的扩展点。
type IBatchDownload interface {
	PrepareBatchDownload(ctx context.Context, assetIDs []int64) (BatchDownloadArchive, error)
	WriteBatchDownload(ctx context.Context, archive BatchDownloadArchive, output io.Writer) error
}

// NoopBatchDownloader 是社区版的批量下载实现。
type NoopBatchDownloader struct{}

var _ IBatchDownload = (*NoopBatchDownloader)(nil)

// NewNoopBatchDownloader 创建社区版批量下载实现。
func NewNoopBatchDownloader() *NoopBatchDownloader {
	return &NoopBatchDownloader{}
}

// PrepareBatchDownload 在社区版中返回付费功能不可用错误。
func (s *NoopBatchDownloader) PrepareBatchDownload(ctx context.Context, _ []int64) (BatchDownloadArchive, error) {
	return nil, batchDownloadUnavailableError(ctx)
}

// WriteBatchDownload 在社区版中返回付费功能不可用错误。
func (s *NoopBatchDownloader) WriteBatchDownload(ctx context.Context, _ BatchDownloadArchive, _ io.Writer) error {
	return batchDownloadUnavailableError(ctx)
}

func batchDownloadUnavailableError(ctx context.Context) error {
	key := i18n.ArtifactBatchDownloadPaidOnly
	return pkgErrors.WithHttpStatus(
		pkgErrors.WithI18nKey(
			pkgErrors.BadRequest.New(i18n.TWithContext(ctx, string(key))),
			key,
		),
		http.StatusBadRequest,
	)
}
