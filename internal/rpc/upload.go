package rpc

import (
	"context"
	"strings"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerUpload() {
	r.register(&tl.UploadSaveFilePartRequest{}, r.uploadSaveFilePart)
	r.register(&tl.UploadSaveBigFilePartRequest{}, r.uploadSaveBigFilePart)
	r.register(&tl.UploadGetFileRequest{}, r.uploadGetFile)
	r.register(&tl.UploadGetWebFileRequest{}, r.uploadGetWebFile)
	r.register(&tl.UploadGetCdnFileRequest{}, r.uploadGetCdnFile)
	r.register(&tl.UploadReuploadCdnFileRequest{}, r.uploadEmptyHashes)
	r.register(&tl.UploadGetCdnFileHashesRequest{}, r.uploadEmptyHashes)
	r.register(&tl.UploadGetFileHashesRequest{}, r.uploadEmptyHashes)
}

func (r *Router) uploadSaveFilePart(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.UploadSaveFilePartRequest)
	partPath, err := r.blob.WritePart(ctx, sc.AuthKeyID, in.FileId, in.FilePart, in.Bytes)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "UPLOAD_PART_FAILED"}
	}
	err = r.store.SaveUploadPart(ctx, store.UploadPartRow{
		OwnerAuthKeyID: sc.AuthKeyID,
		FileID:         in.FileId,
		FilePart:       in.FilePart,
		DataPath:       partPath,
		Size:           int32(len(in.Bytes)),
		IsBig:          false,
	})
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "UPLOAD_PART_DB_FAILED"}
	}
	return tl.FromBool(true), nil
}

func (r *Router) uploadSaveBigFilePart(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.UploadSaveBigFilePartRequest)
	partPath, err := r.blob.WritePart(ctx, sc.AuthKeyID, in.FileId, in.FilePart, in.Bytes)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "UPLOAD_PART_FAILED"}
	}
	err = r.store.SaveUploadPart(ctx, store.UploadPartRow{
		OwnerAuthKeyID: sc.AuthKeyID,
		FileID:         in.FileId,
		FilePart:       in.FilePart,
		DataPath:       partPath,
		Size:           int32(len(in.Bytes)),
		IsBig:          true,
		TotalParts:     in.FileTotalParts,
	})
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "UPLOAD_PART_DB_FAILED"}
	}
	return tl.FromBool(true), nil
}

func (r *Router) uploadGetFile(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.UploadGetFileRequest)
	var fileID int64
	switch loc := in.Location.(type) {
	case *tl.InputDocumentFileLocation:
		fileID = loc.Id
	case *tl.InputPhotoFileLocation:
		fileID = loc.Id
	case *tl.InputPhotoLegacyFileLocation:
		fileID = loc.Id
	case *tl.InputPeerPhotoFileLocation:
		fileID = loc.PhotoId
	case *tl.InputEncryptedFileLocation:
		fileID = loc.Id
	case *tl.InputSecureFileLocation:
		fileID = loc.Id
	case *tl.InputStickerSetThumb:
		return &tl.UploadFile{
			Type:  &tl.StorageFileWebp{},
			Mtime: 1700000000,
			Bytes: starGiftStickerBytes(1),
		}, nil
	default:
		return nil, &session.RPCError{Code: 400, Message: "LOCATION_INVALID"}
	}

	f, err := r.store.GetFileByID(ctx, fileID)
	if err != nil || f == nil {
		if data := starGiftStickerBytes(fileID); len(data) > 0 {
			off := in.Offset
			if off < 0 {
				off = 0
			}
			if off >= int64(len(data)) {
				return &tl.UploadFile{
					Type:  &tl.StorageFileWebp{},
					Mtime: 1700000000,
					Bytes: []byte{},
				}, nil
			}
			limit := in.Limit
			if limit <= 0 || limit > 1024*1024 {
				limit = 512 * 1024
			}
			end := off + int64(limit)
			if end > int64(len(data)) {
				end = int64(len(data))
			}
			return &tl.UploadFile{
				Type:  &tl.StorageFileWebp{},
				Mtime: 1700000000,
				Bytes: data[off:end],
			}, nil
		}
		return nil, &session.RPCError{Code: 400, Message: "FILE_REFERENCE_EXPIRED"}
	}
	limit := int64(in.Limit)
	if limit <= 0 || limit > 1024*1024 {
		limit = 512 * 1024
	}
	data, err := r.blob.ReadRange(ctx, f.BlobKey, in.Offset, limit)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "FILE_READ_FAILED"}
	}
	return &tl.UploadFile{
		Type:  mimeToStorageFileType(f.MimeType),
		Mtime: int32(f.CreatedAt.Unix()),
		Bytes: data,
	}, nil
}

func (r *Router) uploadGetWebFile(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return nil, &session.RPCError{Code: 400, Message: "WEBFILE_NOT_AVAILABLE"}
}

func (r *Router) uploadGetCdnFile(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.UploadCdnFile{}, nil
}

func (r *Router) uploadEmptyHashes(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.FileHashClass]{}, nil
}

func mimeToStorageFileType(mime string) tl.StorageFileTypeClass {
	m := strings.ToLower(mime)
	switch {
	case strings.Contains(m, "jpeg"), strings.Contains(m, "jpg"):
		return &tl.StorageFileJpeg{}
	case strings.Contains(m, "png"):
		return &tl.StorageFilePng{}
	case strings.Contains(m, "gif"):
		return &tl.StorageFileGif{}
	case strings.Contains(m, "webp"):
		return &tl.StorageFileWebp{}
	case strings.Contains(m, "mp4"):
		return &tl.StorageFileMp4{}
	case strings.Contains(m, "mp3"), strings.Contains(m, "mpeg"):
		return &tl.StorageFileMp3{}
	case strings.Contains(m, "pdf"):
		return &tl.StorageFilePdf{}
	default:
		return &tl.StorageFileUnknown{}
	}
}
