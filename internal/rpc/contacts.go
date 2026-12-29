package rpc

import (
	"context"
	"strings"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerContacts() {
	r.register(&tl.ContactsGetContactsRequest{}, r.contactsGetContacts)
	r.register(&tl.ContactsGetContactIDsRequest{}, r.contactsGetContactIDs)
	r.register(&tl.ContactsImportContactsRequest{}, r.contactsImportContacts)
	r.register(&tl.ContactsDeleteContactsRequest{}, r.contactsDeleteContacts)
	r.register(&tl.ContactsAddContactRequest{}, r.contactsAddContact)
	r.register(&tl.ContactsResolveUsernameRequest{}, r.contactsResolveUsername)
	r.register(&tl.ContactsResolvePhoneRequest{}, r.contactsResolvePhone)
	r.register(&tl.ContactsSearchRequest{}, r.contactsSearch)
	r.register(&tl.ContactsGetTopPeersRequest{}, r.contactsGetTopPeers)
	r.register(&tl.ContactsGetStatusesRequest{}, r.contactsGetStatuses)
	r.register(&tl.ContactsGetBlockedRequest{}, r.contactsGetBlocked)
	r.register(&tl.ContactsBlockRequest{}, r.contactsBlock)
	r.register(&tl.ContactsUnblockRequest{}, r.contactsUnblock)
}

func (r *Router) contactsGetContacts(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListContacts(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	ids := make([]int64, 0, len(rows))
	contacts := make([]tl.ContactClass, 0, len(rows))
	for _, c := range rows {
		ids = append(ids, c.ContactUserID)
		contacts = append(contacts, &tl.Contact{
			UserId: c.ContactUserID,
			Mutual: tl.FromBool(false),
		})
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, ids)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ContactsContacts{
		Contacts:   contacts,
		SavedCount: int32(len(contacts)),
		Users:      users,
	}, nil
}

func (r *Router) contactsGetContactIDs(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListContacts(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	// contacts.getContactIDs returns Vector<int> (user IDs truncated or int32 in older schema? Actually in Layer 237 let's check!)
	ids := make([]int32, 0, len(rows))
	for _, c := range rows {
		ids = append(ids, int32(c.ContactUserID))
	}
	return &tl.VectorInt32{Items: ids}, nil
}

func (r *Router) contactsImportContacts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsImportContactsRequest)
	var imported []tl.ImportedContactClass
	var users []tl.UserClass
	for _, ic := range in.Contacts {
		c, ok := ic.(*tl.InputPhoneContact)
		if !ok {
			continue
		}
		phone := normalizePhone(c.Phone)
		if phone == "" {
			continue
		}
		u, _ := r.store.GetUserByPhone(ctx, phone)
		if u == nil {
			continue
		}
		_ = r.store.UpsertContact(ctx, store.ContactRow{
			OwnerID:       uid,
			ContactUserID: u.ID,
			FirstName:     c.FirstName,
			LastName:      c.LastName,
			Phone:         phone,
		})
		imported = append(imported, &tl.ImportedContact{
			UserId:   u.ID,
			ClientId: c.ClientId,
		})
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ContactsImportedContacts{
		Imported: imported,
		Users:    users,
	}, nil
}

func (r *Router) contactsDeleteContacts(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsDeleteContactsRequest)
	var ids []int64
	for _, iu := range in.Id {
		if id, err := resolveInputUserID(sc, iu); err == nil {
			ids = append(ids, id)
		}
	}
	_ = r.store.DeleteContacts(ctx, uid, ids)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) contactsAddContact(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsAddContactRequest)
	targetID, err := resolveInputUserID(sc, in.Id)
	if err != nil {
		return nil, err
	}
	u, err := r.store.GetUserByID(ctx, targetID)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
	_ = r.store.UpsertContact(ctx, store.ContactRow{
		OwnerID:       uid,
		ContactUserID: targetID,
		FirstName:     in.FirstName,
		LastName:      in.LastName,
		Phone:         normalizePhone(in.Phone),
	})
	return &tl.Updates{
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
		Date:  int32(time.Now().Unix()),
	}, nil
}

func (r *Router) contactsResolveUsername(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsResolveUsernameRequest)
	uname := strings.TrimPrefix(strings.TrimSpace(in.Username), "@")
	if uname == "" {
		return nil, &session.RPCError{Code: 400, Message: "USERNAME_INVALID"}
	}
	u, err := r.store.GetUserByUsername(ctx, uname)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "USERNAME_NOT_OCCUPIED"}
	}
	return &tl.ContactsResolvedPeer{
		Peer:  &tl.PeerUser{UserId: u.ID},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) contactsResolvePhone(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsResolvePhoneRequest)
	phone := normalizePhone(in.Phone)
	u, err := r.store.GetUserByPhone(ctx, phone)
	if err != nil || u == nil {
		return nil, &session.RPCError{Code: 400, Message: "PHONE_NOT_OCCUPIED"}
	}
	return &tl.ContactsResolvedPeer{
		Peer:  &tl.PeerUser{UserId: u.ID},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) contactsSearch(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsSearchRequest)
	q := strings.TrimPrefix(strings.TrimSpace(in.Q), "@")
	rows, err := r.store.SearchUsers(ctx, q, int(in.Limit))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	results := make([]tl.PeerClass, 0, len(rows))
	users := make([]tl.UserClass, 0, len(rows))
	for _, u := range rows {
		results = append(results, &tl.PeerUser{UserId: u.ID})
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ContactsFound{
		Results: results,
		Users:   users,
	}, nil
}

func (r *Router) contactsGetTopPeers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ContactsTopPeers{}, nil
}

func (r *Router) contactsGetStatuses(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, err := r.store.ListContacts(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	ids := make([]int64, 0, len(rows))
	for _, c := range rows {
		ids = append(ids, c.ContactUserID)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, ids)
	out := make([]tl.ContactStatusClass, 0, len(uRows))
	for _, u := range uRows {
		var status tl.UserStatusClass = &tl.UserStatusOffline{WasOnline: int32(u.LastSeenAt.Unix())}
		if u.OnlineExpiresAt.After(time.Now()) {
			status = &tl.UserStatusOnline{Expires: int32(u.OnlineExpiresAt.Unix())}
		}
		out = append(out, &tl.ContactStatus{UserId: u.ID, Status: status})
	}
	return &tl.VectorObject[tl.ContactStatusClass]{Items: out}, nil
}

func (r *Router) contactsGetBlocked(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	ids, err := r.store.ListBlocked(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
	}
	blocked := make([]tl.PeerBlockedClass, 0, len(ids))
	for _, id := range ids {
		blocked = append(blocked, &tl.PeerBlocked{PeerId: &tl.PeerUser{UserId: id}, Date: int32(time.Now().Unix())})
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, ids)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ContactsBlocked{
		Blocked: blocked,
		Users:   users,
	}, nil
}

func (r *Router) contactsBlock(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsBlockRequest)
	_, targetID, err := resolveInputPeer(sc, in.Id)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetBlocked(ctx, uid, targetID, true)
	return tl.FromBool(true), nil
}

func (r *Router) contactsUnblock(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsUnblockRequest)
	_, targetID, err := resolveInputPeer(sc, in.Id)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetBlocked(ctx, uid, targetID, false)
	return tl.FromBool(true), nil
}
