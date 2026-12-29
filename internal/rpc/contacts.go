package rpc

import (
	"context"
	"encoding/json"
	"fmt"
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
	r.register(&tl.ContactsDeleteByPhonesRequest{}, r.contactsDeleteByPhones)
	r.register(&tl.ContactsAddContactRequest{}, r.contactsAddContact)
	r.register(&tl.ContactsAcceptContactRequest{}, r.contactsAcceptContact)
	r.register(&tl.ContactsResolveUsernameRequest{}, r.contactsResolveUsername)
	r.register(&tl.ContactsResolvePhoneRequest{}, r.contactsResolvePhone)
	r.register(&tl.ContactsSearchRequest{}, r.contactsSearch)
	r.register(&tl.ContactsGetTopPeersRequest{}, r.contactsGetTopPeers)
	r.register(&tl.ContactsResetTopPeerRatingRequest{}, r.contactsResetTopPeerRating)
	r.register(&tl.ContactsResetSavedRequest{}, r.contactsResetSaved)
	r.register(&tl.ContactsGetSavedRequest{}, r.contactsGetSaved)
	r.register(&tl.ContactsToggleTopPeersRequest{}, r.contactsToggleTopPeers)
	r.register(&tl.ContactsGetStatusesRequest{}, r.contactsGetStatuses)
	r.register(&tl.ContactsGetBlockedRequest{}, r.contactsGetBlocked)
	r.register(&tl.ContactsBlockRequest{}, r.contactsBlock)
	r.register(&tl.ContactsUnblockRequest{}, r.contactsUnblock)
	r.register(&tl.ContactsSetBlockedRequest{}, r.contactsSetBlocked)
	r.register(&tl.ContactsGetLocatedRequest{}, r.contactsEmptyUpdates)
	r.register(&tl.ContactsBlockFromRepliesRequest{}, r.contactsEmptyUpdates)
	r.register(&tl.ContactsExportContactTokenRequest{}, r.contactsExportContactToken)
	r.register(&tl.ContactsImportContactTokenRequest{}, r.contactsImportContactToken)
	r.register(&tl.ContactsEditCloseFriendsRequest{}, r.contactsEditCloseFriends)
	r.register(&tl.ContactsGetBirthdaysRequest{}, r.contactsGetBirthdays)
	r.register(&tl.ContactsGetSponsoredPeersRequest{}, r.contactsGetSponsoredPeers)
	r.register(&tl.ContactsUpdateContactNoteRequest{}, r.contactsUpdateContactNote)
	r.register(&tl.ContactsExportNoPaidMessagesTokenRequest{}, r.contactsExportNoPaidMessagesToken)
	r.register(&tl.ContactsImportNoPaidMessagesTokenRequest{}, r.contactsImportNoPaidMessagesToken)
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

func (r *Router) contactsDeleteByPhones(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsDeleteByPhonesRequest)
	phones := make([]string, 0, len(in.Phones))
	for _, p := range in.Phones {
		if np := normalizePhone(p); np != "" {
			phones = append(phones, np)
		}
	}
	_ = r.store.DeleteContactsByPhone(ctx, uid, phones)
	return tl.FromBool(true), nil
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
	if err == nil && u != nil {
		return &tl.ContactsResolvedPeer{
			Peer:  &tl.PeerUser{UserId: u.ID},
			Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
		}, nil
	}
	ch, err := r.store.GetChannelByUsername(ctx, uname)
	if err == nil && ch != nil {
		cnt, _ := r.store.CountChannelParticipants(ctx, ch.ID)
		return &tl.ContactsResolvedPeer{
			Peer:  &tl.PeerChannel{ChannelId: ch.ID},
			Chats: []tl.ChatClass{r.channelToTL(ch, cnt, ch.CreatorID == uid)},
		}, nil
	}
	return nil, &session.RPCError{Code: 400, Message: "USERNAME_NOT_OCCUPIED"}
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

func (r *Router) contactsGetTopPeers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	var disabled bool
	if ok, _ := r.store.GetKV(ctx, uid, "contacts", "top_peers_disabled", &disabled); ok && disabled {
		return &tl.ContactsTopPeersDisabled{}, nil
	}
	in := req.(*tl.ContactsGetTopPeersRequest)
	rows, _ := r.store.ListTopPeers(ctx, uid, int(in.Limit))
	if len(rows) == 0 {
		return &tl.ContactsTopPeers{}, nil
	}
	peers := make([]tl.TopPeerClass, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		peers = append(peers, &tl.TopPeer{
			Peer:   &tl.PeerUser{UserId: row.PeerID},
			Rating: row.Rating,
		})
		ids = append(ids, row.PeerID)
	}
	uRows, _ := r.store.GetUsersByIDs(ctx, ids)
	users := make([]tl.UserClass, 0, len(uRows))
	for _, u := range uRows {
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.ContactsTopPeers{
		Categories: []tl.TopPeerCategoryPeersClass{
			&tl.TopPeerCategoryPeers{
				Category: &tl.TopPeerCategoryCorrespondents{},
				Count:    int32(len(peers)),
				Peers:    peers,
			},
		},
		Users: users,
	}, nil
}

func (r *Router) contactsResetTopPeerRating(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsResetTopPeerRatingRequest)
	_, pid, _ := resolveInputPeer(sc, in.Peer)
	_ = r.store.SetKV(ctx, uid, "contacts", fmt.Sprintf("reset_top_%d", pid), map[string]int64{"reset_at": time.Now().Unix()})
	return tl.FromBool(true), nil
}

func (r *Router) contactsToggleTopPeers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsToggleTopPeersRequest)
	_ = r.store.SetKV(ctx, uid, "contacts", "top_peers_disabled", !tl.IsTrue(in.Enabled))
	return tl.FromBool(true), nil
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

func (r *Router) publishBlockUpdate(uid int64, targetID int64, blocked, myStoriesFrom bool) {
	if r.bus == nil || targetID == 0 {
		return
	}
	upd := &tl.UpdatePeerBlocked{
		Blocked:              blocked && !myStoriesFrom,
		BlockedMyStoriesFrom: myStoriesFrom && blocked,
		PeerId:               &tl.PeerUser{UserId: targetID},
	}
	r.bus.PublishToUser(uid, 0, &tl.Updates{
		Updates: []tl.UpdateClass{upd},
		Date:    int32(time.Now().Unix()),
	})
}

func (r *Router) contactsBlock(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsBlockRequest)
	_, targetID, err := resolveInputPeer(sc, in.Id)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	if in.MyStoriesFrom {
		_ = r.store.SetStoryPeerHidden(ctx, uid, targetID, true)
	} else {
		if err := r.store.SetBlocked(ctx, uid, targetID, true); err != nil {
			return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
		}
	}
	r.publishBlockUpdate(uid, targetID, true, in.MyStoriesFrom)
	return tl.FromBool(true), nil
}

func (r *Router) contactsUnblock(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsUnblockRequest)
	_, targetID, err := resolveInputPeer(sc, in.Id)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	if in.MyStoriesFrom {
		_ = r.store.SetStoryPeerHidden(ctx, uid, targetID, false)
	} else {
		if err := r.store.SetBlocked(ctx, uid, targetID, false); err != nil {
			return nil, &session.RPCError{Code: 500, Message: "INTERNAL_ERROR"}
		}
	}
	r.publishBlockUpdate(uid, targetID, false, in.MyStoriesFrom)
	return tl.FromBool(true), nil
}

func (r *Router) contactsSetBlocked(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsSetBlockedRequest)
	ids := make([]int64, 0, len(in.Id))
	for _, p := range in.Id {
		if _, pid, perr := resolveInputPeer(sc, p); perr == nil && pid != 0 {
			ids = append(ids, pid)
			if in.MyStoriesFrom {
				_ = r.store.SetStoryPeerHidden(ctx, uid, pid, true)
			}
		}
	}
	if !in.MyStoriesFrom {
		_ = r.store.SetBlockedList(ctx, uid, ids)
	}
	for _, pid := range ids {
		r.publishBlockUpdate(uid, pid, true, in.MyStoriesFrom)
	}
	return tl.FromBool(true), nil
}

func (r *Router) contactsBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) contactsEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) contactsAcceptContact(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsAcceptContactRequest)
	targetID, _ := resolveInputUserID(sc, in.Id)
	u, _ := r.store.GetUserByID(ctx, targetID)
	var users []tl.UserClass
	if u != nil {
		_ = r.store.UpsertContact(ctx, store.ContactRow{OwnerID: uid, ContactUserID: u.ID, FirstName: u.FirstName, LastName: u.LastName})
		users = append(users, r.userToTL(ctx, u, uid))
	}
	return &tl.Updates{Users: users, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) contactsGetSaved(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListContacts(ctx, uid)
	items := make([]tl.SavedContactClass, 0, len(rows))
	for _, c := range rows {
		items = append(items, &tl.SavedPhoneContact{
			Phone:     c.Phone,
			FirstName: c.FirstName,
			LastName:  c.LastName,
			Date:      int32(time.Now().Unix()),
		})
	}
	return &tl.VectorObject[tl.SavedContactClass]{Items: items}, nil
}

func (r *Router) contactsResetSaved(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListContacts(ctx, uid)
	var ids []int64
	for _, c := range rows {
		ids = append(ids, c.ContactUserID)
	}
	if len(ids) > 0 {
		_ = r.store.DeleteContacts(ctx, uid, ids)
	}
	return tl.FromBool(true), nil
}

func (r *Router) contactsExportContactToken(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	tok := randomHex(8)
	_ = r.store.SetKV(ctx, 0, "contact_tokens", tok, map[string]int64{"user_id": uid})
	return &tl.ExportedContactToken{
		Url:     "https://t.me/contact/" + tok,
		Expires: int32(time.Now().Unix()) + 86400,
	}, nil
}

func (r *Router) contactsImportContactToken(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsImportContactTokenRequest)
	tok := strings.TrimPrefix(strings.TrimSpace(in.Token), "https://t.me/contact/")
	var payload struct {
		UserID int64 `json:"user_id"`
	}
	targetUID := uid
	if ok, _ := r.store.GetKV(ctx, 0, "contact_tokens", tok, &payload); ok && payload.UserID != 0 {
		targetUID = payload.UserID
	}
	u, _ := r.store.GetUserByID(ctx, targetUID)
	if u != nil && u.ID != uid {
		_ = r.store.UpsertContact(ctx, store.ContactRow{OwnerID: uid, ContactUserID: u.ID, FirstName: u.FirstName, LastName: u.LastName})
	}
	return r.userToTL(ctx, u, uid), nil
}

func (r *Router) contactsEditCloseFriends(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsEditCloseFriendsRequest)
	_ = r.store.EditCloseFriends(ctx, uid, in.Id)
	return tl.FromBool(true), nil
}

func (r *Router) contactsUpdateContactNote(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsUpdateContactNoteRequest)
	targetID, err := resolveInputUserID(sc, in.Id)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
	noteText := ""
	if tw, ok := in.Note.(*tl.TextWithEntities); ok {
		noteText = tw.Text
	}
	_ = r.store.SetContactNote(ctx, uid, targetID, noteText)
	return tl.FromBool(true), nil
}

func (r *Router) contactsGetBirthdays(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListContacts(ctx, uid)
	var bdays []tl.ContactBirthdayClass
	var users []tl.UserClass
	for _, c := range rows {
		var b struct {
			Day   int32  `json:"day"`
			Month int32  `json:"month"`
			Year  *int32 `json:"year"`
		}
		if ok, _ := r.store.GetKV(ctx, c.ContactUserID, "account", "birthday", &b); ok && b.Month > 0 && b.Day > 0 {
			bdays = append(bdays, &tl.ContactBirthday{
				ContactId: c.ContactUserID,
				Birthday:  &tl.Birthday{Day: b.Day, Month: b.Month, Year: b.Year},
			})
			if u, _ := r.store.GetUserByID(ctx, c.ContactUserID); u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	// Ensure clean unused import guard
	_ = json.Marshal
	return &tl.ContactsContactBirthdays{Contacts: bdays, Users: users}, nil
}

func (r *Router) contactsGetSponsoredPeers(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ContactsSponsoredPeers{}, nil
}

func (r *Router) contactsExportNoPaidMessagesToken(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	tok := randomHex(8)
	return &tl.ExportedNoPaidMessagesToken{Token: tok, Url: "https://t.me/m/" + tok}, nil
}

func (r *Router) contactsImportNoPaidMessagesToken(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ContactsImportNoPaidMessagesTokenRequest)
	targetID, _ := resolveInputUserID(sc, in.UserId)
	u, _ := r.store.GetUserByID(ctx, targetID)
	return r.userToTL(ctx, u, uid), nil
}
