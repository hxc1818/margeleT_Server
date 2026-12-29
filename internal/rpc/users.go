package rpc

import (
	"context"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerUsers() {
	r.register(&tl.UsersGetUsersRequest{}, r.usersGetUsers)
	r.register(&tl.UsersGetFullUserRequest{}, r.usersGetFullUser)
	r.register(&tl.UsersSetSecureValueErrorsRequest{}, r.usersSetSecureValueErrors)
	r.register(&tl.UsersGetRequirementsToContactRequest{}, r.usersGetRequirementsToContact)
	r.register(&tl.UsersGetSavedMusicRequest{}, r.usersGetSavedMusic)
	r.register(&tl.UsersGetSavedMusicByIDRequest{}, r.usersGetSavedMusic)
	r.register(&tl.UsersSuggestBirthdayRequest{}, r.usersSuggestBirthday)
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
	var stargiftsCount *int32
	if gifts, gerr := r.store.ListUserStarGifts(ctx, u.ID); gerr == nil && len(gifts) > 0 {
		stargiftsCount = tl.Ptr(int32(len(gifts)))
	}

	fullUser := &tl.UserFull{
		PhoneCallsAvailable: true,
		VideoCallsAvailable: true,
		CanPinMessage:       true,
		DisplayGiftsButton:  true,
		Id:                  u.ID,
		About:               about,
		Settings:            &tl.PeerSettings{},
		ProfilePhoto:        profilePhoto,
		NotifySettings:      defaultNotifySettings(),
		StargiftsCount:      stargiftsCount,
	}
	r.hydrateUserFull(ctx, uid, u.ID, fullUser)
	return &tl.UsersUserFull{
		FullUser: fullUser,
		Users:    []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) usersSetSecureValueErrors(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.UsersSetSecureValueErrorsRequest)
	targetID, _ := resolveInputUserID(sc, in.Id)
	if targetID != 0 {
		_ = r.store.SetKV(ctx, targetID, "secure_value_errors", "latest", len(in.Errors))
	}
	return tl.FromBool(true), nil
}

func (r *Router) usersGetRequirementsToContact(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.usersGetRequirementsToContactImpl(ctx, sc, uid, req.(*tl.UsersGetRequirementsToContactRequest))
}

func (r *Router) usersGetSavedMusic(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.usersGetSavedMusicImpl(ctx, sc, uid, req.(*tl.UsersGetSavedMusicRequest))
}

func (r *Router) usersSuggestBirthday(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	return r.usersSuggestBirthdayImpl(ctx, sc, uid, req.(*tl.UsersSuggestBirthdayRequest))
}
