package rpc

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerPhotos() {
	r.register(&tl.PhotosUploadProfilePhotoRequest{}, r.photosUploadProfilePhoto)
	r.register(&tl.PhotosUpdateProfilePhotoRequest{}, r.photosUpdateProfilePhoto)
	r.register(&tl.PhotosDeletePhotosRequest{}, r.photosDeletePhotos)
	r.register(&tl.PhotosGetUserPhotosRequest{}, r.photosGetUserPhotos)
	r.register(&tl.PhotosUploadContactProfilePhotoRequest{}, r.photosUploadContactProfilePhoto)
}

func (r *Router) assembleInputFile(ctx context.Context, authKeyID, ownerID int64, input tl.InputFileClass, kind, mime string) (*store.FileRow, error) {
	var clientFileID int64
	var name, md5sum string
	var expectedParts int32

	switch f := input.(type) {
	case *tl.InputFile:
		clientFileID, name, md5sum, expectedParts = f.Id, f.Name, f.Md5Checksum, f.Parts
	case *tl.InputFileBig:
		clientFileID, name, expectedParts = f.Id, f.Name, f.Parts
	default:
		return nil, &session.RPCError{Code: 400, Message: "FILE_PARTS_INVALID"}
	}

	parts, err := r.store.ListUploadParts(ctx, authKeyID, clientFileID)
	if err != nil || len(parts) == 0 {
		return nil, &session.RPCError{Code: 400, Message: "FILE_PARTS_INVALID"}
	}
	if expectedParts > 0 && int32(len(parts)) != expectedParts {
		return nil, &session.RPCError{Code: 400, Message: "FILE_PARTS_INVALID"}
	}

	partPaths := make([]string, len(parts))
	for i, p := range parts {
		partPaths[i] = p.DataPath
	}
	blobKey, totalSize, err := r.blob.AssembleParts(ctx, partPaths)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "FILE_ASSEMBLE_FAILED"}
	}
	_ = r.store.DeleteUploadParts(ctx, authKeyID, clientFileID)

	if mime == "" {
		ext := strings.ToLower(filepath.Ext(name))
		switch ext {
		case ".jpg", ".jpeg":
			mime = "image/jpeg"
		case ".png":
			mime = "image/png"
		case ".webp":
			mime = "image/webp"
		case ".mp4":
			mime = "video/mp4"
		default:
			mime = "application/octet-stream"
		}
	}

	fRow, err := r.store.SaveFile(ctx, store.FileRow{
		OwnerID:     ownerID,
		Kind:        kind,
		MimeType:    mime,
		FileName:    name,
		Size:        totalSize,
		MD5Checksum: md5sum,
		BlobKey:     blobKey,
		DCID:        r.cfg.DCID,
	})
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "FILE_SAVE_FAILED"}
	}
	return fRow, nil
}

func (r *Router) photosUploadProfilePhoto(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhotosUploadProfilePhotoRequest)
	fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, in.File, "photo", "image/jpeg")
	if err != nil {
		return nil, err
	}
	if err := r.store.AddUserPhoto(ctx, uid, fRow.ID); err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PhotosPhoto{
		Photo: fileRowToPhoto(fRow),
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) photosUpdateProfilePhoto(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhotosUpdateProfilePhotoRequest)
	var photoID int64
	if ip, ok := in.Id.(*tl.InputPhoto); ok {
		photoID = ip.Id
	}
	_ = r.store.UpdateUserPhoto(ctx, uid, photoID)
	u, _ := r.store.GetUserByID(ctx, uid)
	var photoObj tl.PhotoClass = &tl.PhotoEmpty{Id: 0}
	if photoID != 0 {
		if f, err := r.store.GetFileByID(ctx, photoID); err == nil && f != nil {
			photoObj = fileRowToPhoto(f)
		}
	}
	return &tl.PhotosPhoto{
		Photo: photoObj,
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) photosDeletePhotos(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhotosDeletePhotosRequest)
	var ids []int64
	for _, p := range in.Id {
		if ip, ok := p.(*tl.InputPhoto); ok {
			ids = append(ids, ip.Id)
		}
	}
	_ = r.store.DeleteUserPhotos(ctx, uid, ids)
	return &tl.VectorInt64{Items: ids}, nil
}

func (r *Router) photosGetUserPhotos(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhotosGetUserPhotosRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListUserPhotos(ctx, targetID)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	photos := make([]tl.PhotoClass, 0, len(rows))
	for _, f := range rows {
		photos = append(photos, fileRowToPhoto(f))
	}
	u, _ := r.store.GetUserByID(ctx, targetID)
	var users []tl.UserClass
	if u != nil {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.PhotosPhotos{
		Photos: photos,
		Users:  users,
	}, nil
}

func (r *Router) photosUploadContactProfilePhoto(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhotosUploadContactProfilePhotoRequest)
	targetID, _ := resolveInputUserID(sc, in.UserId)
	var photoObj tl.PhotoClass = &tl.PhotoEmpty{Id: 0}
	if in.File != nil {
		if fRow, err := r.assembleInputFile(ctx, sc.AuthKeyID, uid, in.File, "photo", "image/jpeg"); err == nil {
			photoObj = fileRowToPhoto(fRow)
		}
	}
	u, _ := r.store.GetUserByID(ctx, targetID)
	var users []tl.UserClass
	if u != nil {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.PhotosPhoto{Photo: photoObj, Users: users}, nil
}
