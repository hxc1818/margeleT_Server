package rpc

import (
	"context"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerUsers() {
	r.register(&tl.UsersGetUsersRequest{}, r.usersGetUsers)
	r.register(&tl.UsersGetFullUserRequest{}, r.usersGetFullUser)
}

func (r *Router) usersGetUsers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.UsersGetUsersRequest)
	ids := make([]int64, 0, len(in.Id))
	for _, iu := range in.Id {
		if id, err := resolveInputUserID(sc, iu); err == nil && id != 0 {
			ids = append(ids, id)
		}
	}
	rows, err := r.store.GetUsersByIDs(ctx, ids)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	byID := make(map[int64]tl.UserClass, len(rows))
	for _, u := range rows {
		byID[u.ID] = r.userToTL(ctx, u, uid)
	}
	out := make([]tl.UserClass, 0, len(ids))
	for _, id := range ids {
		if u, ok := byID[id]; ok {
			out = append(out, u)
		} else {
			out = append(out, &tl.UserEmpty{Id: id})
		}
	}
	return &tl.VectorObject[tl.UserClass]{Items: out}, nil
}

func (r *Router) usersGetFullUser(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.UsersGetFullUserRequest)
	targetID, err := resolveInputUserID(sc, in.Id)
	if err != nil {
		return nil, err
	}
	u, err := r.store.GetUserByID(ctx, targetID)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}

	var profilePhoto tl.PhotoClass
	if u.PhotoID != 0 {
		if f, err := r.store.GetFileByID(ctx, u.PhotoID); err == nil && f != nil {
			profilePhoto = fileRowToPhoto(f)
		}
	}
	var about *string
	if u.Bio != "" {
		about = &u.Bio
	}

	return &tl.UsersUserFull{
		FullUser: &tl.UserFull{
			PhoneCallsAvailable: true,
			VideoCallsAvailable: true,
			CanPinMessage:       true,
			Id:                  u.ID,
			About:               about,
			Settings:            &tl.PeerSettings{},
			ProfilePhoto:        profilePhoto,
			NotifySettings:      defaultNotifySettings(),
		},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}
