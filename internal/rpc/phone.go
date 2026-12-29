package rpc

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerPhone() {
	r.register(&tl.PhoneGetCallConfigRequest{}, r.phoneGetCallConfig)
	r.register(&tl.PhoneRequestCallRequest{}, r.phoneRequestCall)
	r.register(&tl.PhoneAcceptCallRequest{}, r.phoneAcceptCall)
	r.register(&tl.PhoneConfirmCallRequest{}, r.phoneConfirmCall)
	r.register(&tl.PhoneReceivedCallRequest{}, r.phoneReceivedCall)
	r.register(&tl.PhoneDiscardCallRequest{}, r.phoneDiscardCall)
	r.register(&tl.PhoneSetCallRatingRequest{}, r.phoneSetCallRating)
	r.register(&tl.PhoneSaveCallDebugRequest{}, r.phoneBoolOK)
	r.register(&tl.PhoneSendSignalingDataRequest{}, r.phoneSendSignalingData)
	r.register(&tl.PhoneSaveCallLogRequest{}, r.phoneBoolOK)

	// Group Calls, Livestreams, and Conference Calls
	r.register(&tl.PhoneCreateGroupCallRequest{}, r.phoneCreateGroupCall)
	r.register(&tl.PhoneJoinGroupCallRequest{}, r.phoneJoinGroupCall)
	r.register(&tl.PhoneLeaveGroupCallRequest{}, r.phoneLeaveGroupCall)
	r.register(&tl.PhoneInviteToGroupCallRequest{}, r.phoneInviteToGroupCall)
	r.register(&tl.PhoneDiscardGroupCallRequest{}, r.phoneDiscardGroupCall)
	r.register(&tl.PhoneToggleGroupCallSettingsRequest{}, r.phoneToggleGroupCallSettings)
	r.register(&tl.PhoneGetGroupCallRequest{}, r.phoneGetGroupCall)
	r.register(&tl.PhoneGetGroupParticipantsRequest{}, r.phoneGetGroupParticipants)
	r.register(&tl.PhoneCheckGroupCallRequest{}, r.phoneCheckGroupCall)
	r.register(&tl.PhoneToggleGroupCallRecordRequest{}, r.phoneToggleGroupCallRecord)
	r.register(&tl.PhoneEditGroupCallParticipantRequest{}, r.phoneEditGroupCallParticipant)
	r.register(&tl.PhoneEditGroupCallTitleRequest{}, r.phoneEditGroupCallTitle)
	r.register(&tl.PhoneGetGroupCallJoinAsRequest{}, r.phoneGetGroupCallJoinAs)
	r.register(&tl.PhoneExportGroupCallInviteRequest{}, r.phoneExportGroupCallInvite)
	r.register(&tl.PhoneToggleGroupCallStartSubscriptionRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneStartScheduledGroupCallRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneSaveDefaultGroupCallJoinAsRequest{}, r.phoneBoolOK)
	r.register(&tl.PhoneJoinGroupCallPresentationRequest{}, r.phoneJoinGroupCallPresentation)
	r.register(&tl.PhoneLeaveGroupCallPresentationRequest{}, r.phoneLeaveGroupCallPresentation)
	r.register(&tl.PhoneGetGroupCallStreamChannelsRequest{}, r.phoneGetGroupCallStreamChannels)
	r.register(&tl.PhoneGetGroupCallStreamRtmpUrlRequest{}, r.phoneGetGroupCallStreamRtmpUrl)
	r.register(&tl.PhoneCreateConferenceCallRequest{}, r.phoneCreateConferenceCall)
	r.register(&tl.PhoneDeleteConferenceCallParticipantsRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneSendConferenceCallBroadcastRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneInviteConferenceCallParticipantRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneDeclineConferenceCallInviteRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneGetGroupCallChainBlocksRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneSendGroupCallMessageRequest{}, r.phoneSendGroupCallMessage)
	r.register(&tl.PhoneSendGroupCallEncryptedMessageRequest{}, r.phoneBoolOK)
	r.register(&tl.PhoneDeleteGroupCallMessagesRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneDeleteGroupCallParticipantMessagesRequest{}, r.phoneEmptyUpdates)
	r.register(&tl.PhoneGetGroupCallStarsRequest{}, r.phoneGetGroupCallStars)
	r.register(&tl.PhoneSaveDefaultSendAsRequest{}, r.phoneBoolOK)
}

func defaultCallProtocol() *tl.PhoneCallProtocol {
	return &tl.PhoneCallProtocol{
		UdpP2p:          true,
		UdpReflector:    true,
		MinLayer:        65,
		MaxLayer:        92,
		LibraryVersions: []string{"5.0.0", "4.0.0"},
	}
}

type storedCallProtocol struct {
	UdpP2p          bool     `json:"udp_p2p"`
	UdpReflector    bool     `json:"udp_reflector"`
	MinLayer        int32    `json:"min_layer"`
	MaxLayer        int32    `json:"max_layer"`
	LibraryVersions []string `json:"library_versions"`
}

func marshalCallProtocol(p tl.PhoneCallProtocolClass) []byte {
	pr, ok := p.(*tl.PhoneCallProtocol)
	if !ok || pr == nil {
		pr = defaultCallProtocol()
	}
	b, _ := json.Marshal(storedCallProtocol{
		UdpP2p:          pr.UdpP2p,
		UdpReflector:    pr.UdpReflector,
		MinLayer:        pr.MinLayer,
		MaxLayer:        pr.MaxLayer,
		LibraryVersions: pr.LibraryVersions,
	})
	return b
}

func unmarshalCallProtocol(raw []byte) *tl.PhoneCallProtocol {
	if len(raw) == 0 {
		return nil
	}
	var sp storedCallProtocol
	if err := json.Unmarshal(raw, &sp); err != nil || sp.MaxLayer == 0 {
		return nil
	}
	return &tl.PhoneCallProtocol{
		UdpP2p:          sp.UdpP2p,
		UdpReflector:    sp.UdpReflector,
		MinLayer:        sp.MinLayer,
		MaxLayer:        sp.MaxLayer,
		LibraryVersions: sp.LibraryVersions,
	}
}

func negotiateCallProtocol(admin, part *tl.PhoneCallProtocol) *tl.PhoneCallProtocol {
	if admin == nil && part == nil {
		return defaultCallProtocol()
	}
	if admin == nil {
		return part
	}
	if part == nil {
		return admin
	}
	minL := admin.MinLayer
	if part.MinLayer > minL {
		minL = part.MinLayer
	}
	if minL == 0 {
		minL = 65
	}
	maxL := admin.MaxLayer
	if part.MaxLayer > 0 && (maxL == 0 || part.MaxLayer < maxL) {
		maxL = part.MaxLayer
	}
	if maxL < minL {
		maxL = minL
	}
	partSet := make(map[string]bool, len(part.LibraryVersions))
	for _, v := range part.LibraryVersions {
		partSet[v] = true
	}
	var vers []string
	for _, v := range admin.LibraryVersions {
		if partSet[v] {
			vers = append(vers, v)
		}
	}
	if len(vers) == 0 {
		if len(part.LibraryVersions) > 0 {
			vers = append(vers, part.LibraryVersions...)
		} else if len(admin.LibraryVersions) > 0 {
			vers = append(vers, admin.LibraryVersions...)
		} else {
			vers = defaultCallProtocol().LibraryVersions
		}
	}
	return &tl.PhoneCallProtocol{
		UdpP2p:          admin.UdpP2p && part.UdpP2p,
		UdpReflector:    admin.UdpReflector && part.UdpReflector,
		MinLayer:        minL,
		MaxLayer:        maxL,
		LibraryVersions: vers,
	}
}

func (r *Router) stunTurnHostPort() (string, int32) {
	host := "127.0.0.1"
	if r.cfg != nil && r.cfg.AdvertiseHost != "" {
		host = r.cfg.AdvertiseHost
	}
	port := int32(3478)
	if r.stunTurn != nil {
		port = int32(r.stunTurn.Port())
	}
	return host, port
}

func resolveInputGroupCallID(c tl.InputGroupCallClass) int64 {
	if igc, ok := c.(*tl.InputGroupCall); ok {
		return igc.Id
	}
	return 0
}

func (r *Router) reflectorHostPort() (string, int32) {
	host := "127.0.0.1"
	if r.cfg != nil && r.cfg.AdvertiseHost != "" {
		host = r.cfg.AdvertiseHost
	}
	port := int32(32000)
	if r.reflector != nil {
		port = int32(r.reflector.Port())
	}
	return host, port
}

func (r *Router) phoneBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) phoneEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneGetCallConfig(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	host, port := r.reflectorHostPort()
	cfgJSON, _ := json.Marshal(map[string]any{
		"audio_frame_size":         60,
		"jitter_min_delay_60":      2,
		"jitter_max_delay_60":      10,
		"use_ios_vpio_agc":         true,
		"reflector_host":           host,
		"reflector_port":           port,
		"webrtc_sfu_enabled":       true,
	})
	return &tl.DataJSON{Data: string(cfgJSON)}, nil
}

func (r *Router) phoneRequestCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneRequestCallRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
	if err := r.checkUserBlocked(ctx, uid, targetID); err != nil {
		return nil, err
	}
	var tagA, tagB [16]byte
	if r.reflector != nil {
		tagA, tagB, _ = r.reflector.RegisterCall()
	} else {
		copy(tagA[:], []byte("MARGELET_TAG_AA1"))
		copy(tagB[:], []byte("MARGELET_TAG_BB2"))
	}
	proto := in.Protocol
	if proto == nil {
		proto = defaultCallProtocol()
	}
	row, err := r.store.CreatePhoneCallWithProtocol(ctx, uid, targetID, in.Video, in.GAHash, tagA[:], tagB[:], marshalCallProtocol(proto))
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "PHONE_CALL_CREATE_FAILED"}
	}
	now := int32(row.Date.Unix())
	adminU, _ := r.store.GetUserByID(ctx, uid)
	partU, _ := r.store.GetUserByID(ctx, targetID)
	if r.bus != nil {
		r.bus.PublishToUser(targetID, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdatePhoneCall{
					PhoneCall: &tl.PhoneCallRequested{
						Video:         row.Video,
						Id:            row.ID,
						AccessHash:    row.AccessHash,
						Date:          now,
						AdminId:       row.AdminID,
						ParticipantId: row.ParticipantID,
						GAHash:        row.GAHash,
						Protocol:      proto,
					},
				},
			},
			Users: []tl.UserClass{r.userToTL(ctx, adminU, targetID), r.userToTL(ctx, partU, targetID)},
			Date:  now,
		})
	}
	return &tl.PhonePhoneCall{
		PhoneCall: &tl.PhoneCallWaiting{
			Video:         row.Video,
			Id:            row.ID,
			AccessHash:    row.AccessHash,
			Date:          now,
			AdminId:       row.AdminID,
			ParticipantId: row.ParticipantID,
			Protocol:      proto,
		},
		Users: []tl.UserClass{r.userToTL(ctx, adminU, uid), r.userToTL(ctx, partU, uid)},
	}, nil
}

func (r *Router) phoneAcceptCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneAcceptCallRequest)
	ipc, ok := in.Peer.(*tl.InputPhoneCall)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "CALL_ID_INVALID"}
	}
	proto := in.Protocol
	if proto == nil {
		proto = defaultCallProtocol()
	}
	row, err := r.store.AcceptPhoneCall(ctx, ipc.Id, in.GB, marshalCallProtocol(proto))
	if err != nil || row == nil {
		return nil, &session.RPCError{Code: 400, Message: "CALL_ALREADY_DECLINED"}
	}
	now := int32(row.Date.Unix())
	adminU, _ := r.store.GetUserByID(ctx, row.AdminID)
	partU, _ := r.store.GetUserByID(ctx, row.ParticipantID)
	negProto := negotiateCallProtocol(unmarshalCallProtocol(row.AdminProtocolJSON), unmarshalCallProtocol(row.ParticipantProtocolJSON))
	if r.bus != nil {
		r.bus.PublishToUser(row.AdminID, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdatePhoneCall{
					PhoneCall: &tl.PhoneCallAccepted{
						Video:         row.Video,
						Id:            row.ID,
						AccessHash:    row.AccessHash,
						Date:          now,
						AdminId:       row.AdminID,
						ParticipantId: row.ParticipantID,
						GB:            in.GB,
						Protocol:      negProto,
					},
				},
			},
			Users: []tl.UserClass{r.userToTL(ctx, adminU, row.AdminID), r.userToTL(ctx, partU, row.AdminID)},
			Date:  now,
		})
	}
	return &tl.PhonePhoneCall{
		PhoneCall: &tl.PhoneCallWaiting{
			Video:         row.Video,
			Id:            row.ID,
			AccessHash:    row.AccessHash,
			Date:          now,
			AdminId:       row.AdminID,
			ParticipantId: row.ParticipantID,
			Protocol:      negProto,
			ReceiveDate:   tl.Ptr(int32(time.Now().Unix())),
		},
		Users: []tl.UserClass{r.userToTL(ctx, adminU, uid), r.userToTL(ctx, partU, uid)},
	}, nil
}

func (r *Router) phoneConfirmCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneConfirmCallRequest)
	ipc, ok := in.Peer.(*tl.InputPhoneCall)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "CALL_ID_INVALID"}
	}
	var adminProtoJSON []byte
	if in.Protocol != nil {
		adminProtoJSON = marshalCallProtocol(in.Protocol)
	}
	row, err := r.store.ConfirmPhoneCall(ctx, ipc.Id, in.GA, in.KeyFingerprint, adminProtoJSON)
	if err != nil || row == nil {
		return nil, &session.RPCError{Code: 400, Message: "CALL_ID_INVALID"}
	}
	if r.reflector != nil && len(row.PeerTagAdmin) == 16 && len(row.PeerTagParticipant) == 16 {
		var ta, tb [16]byte
		copy(ta[:], row.PeerTagAdmin)
		copy(tb[:], row.PeerTagParticipant)
		r.reflector.RegisterPair(ta, tb)
	}
	now := int32(time.Now().Unix())
	host, port := r.reflectorHostPort()
	stunHost, stunPort := r.stunTurnHostPort()
	var turnUser, turnPass string
	if r.stunTurn != nil {
		turnUser, turnPass = r.stunTurn.RegisterCallCredentials(row.ID)
	} else {
		turnUser = fmt.Sprintf("u%d", row.ID)
		turnPass = randomHex(8)
	}
	negProto := negotiateCallProtocol(unmarshalCallProtocol(row.AdminProtocolJSON), unmarshalCallProtocol(row.ParticipantProtocolJSON))
	mkCall := func(tag []byte, peerKey []byte) *tl.PhoneCall {
		return &tl.PhoneCall{
			P2pAllowed:          true,
			Video:               row.Video,
			ConferenceSupported: true,
			Id:                  row.ID,
			AccessHash:          row.AccessHash,
			Date:                int32(row.Date.Unix()),
			AdminId:             row.AdminID,
			ParticipantId:       row.ParticipantID,
			GAOrB:               peerKey,
			KeyFingerprint:      row.KeyFingerprint,
			Protocol:            negProto,
			Connections: []tl.PhoneConnectionClass{
				&tl.PhoneConnection{
					Id:      row.ID,
					Ip:      host,
					Port:    port,
					PeerTag: tag,
				},
				&tl.PhoneConnectionWebrtc{
					Turn:     true,
					Stun:     true,
					Id:       row.ID*10 + 1,
					Ip:       stunHost,
					Port:     stunPort,
					Username: turnUser,
					Password: turnPass,
				},
			},
			StartDate: now,
		}
	}
	adminKey := row.GB
	if len(adminKey) == 0 {
		adminKey = row.GAOrB
	}
	partKey := row.GAOrB
	adminU, _ := r.store.GetUserByID(ctx, row.AdminID)
	partU, _ := r.store.GetUserByID(ctx, row.ParticipantID)
	if r.bus != nil {
		r.bus.PublishToUser(row.ParticipantID, 0, &tl.Updates{
			Updates: []tl.UpdateClass{&tl.UpdatePhoneCall{PhoneCall: mkCall(row.PeerTagParticipant, partKey)}},
			Users:   []tl.UserClass{r.userToTL(ctx, adminU, row.ParticipantID), r.userToTL(ctx, partU, row.ParticipantID)},
			Date:    now,
		})
	}
	return &tl.PhonePhoneCall{
		PhoneCall: mkCall(row.PeerTagAdmin, adminKey),
		Users:     []tl.UserClass{r.userToTL(ctx, adminU, uid), r.userToTL(ctx, partU, uid)},
	}, nil
}

func (r *Router) phoneReceivedCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneReceivedCallRequest)
	if ipc, ok := in.Peer.(*tl.InputPhoneCall); ok {
		if row, err := r.store.UpdatePhoneCallState(ctx, ipc.Id, "ringing", nil, 0); err == nil && row != nil && r.bus != nil {
			now := int32(time.Now().Unix())
			proto := unmarshalCallProtocol(row.AdminProtocolJSON)
			if proto == nil {
				proto = defaultCallProtocol()
			}
			r.bus.PublishToUser(row.AdminID, 0, &tl.Updates{
				Updates: []tl.UpdateClass{
					&tl.UpdatePhoneCall{
						PhoneCall: &tl.PhoneCallWaiting{
							Video:         row.Video,
							Id:            row.ID,
							AccessHash:    row.AccessHash,
							Date:          int32(row.Date.Unix()),
							AdminId:       row.AdminID,
							ParticipantId: row.ParticipantID,
							Protocol:      proto,
							ReceiveDate:   tl.Ptr(now),
						},
					},
				},
				Date: now,
			})
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) phoneDiscardCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneDiscardCallRequest)
	ipc, ok := in.Peer.(*tl.InputPhoneCall)
	if !ok {
		return &tl.Updates{Date: int32(time.Now().Unix())}, nil
	}
	row, _ := r.store.UpdatePhoneCallState(ctx, ipc.Id, "discarded", nil, 0)
	upd := &tl.UpdatePhoneCall{
		PhoneCall: &tl.PhoneCallDiscarded{
			Video:    in.Video,
			Id:       ipc.Id,
			Reason:   in.Reason,
			Duration: tl.Ptr(in.Duration),
		},
	}
	now := int32(time.Now().Unix())
	upds := []tl.UpdateClass{upd}
	var users []tl.UserClass
	if row != nil {
		if r.bus != nil {
			other := row.AdminID
			if other == uid {
				other = row.ParticipantID
			}
			r.bus.PublishToUser(other, 0, &tl.Updates{Updates: []tl.UpdateClass{upd}, Date: now})
		}
		var durPtr *int32
		if in.Duration > 0 {
			durPtr = tl.Ptr(in.Duration)
		}
		act := &tl.MessageActionPhoneCall{
			Video:    row.Video || in.Video,
			CallId:   row.ID,
			Reason:   in.Reason,
			Duration: durPtr,
		}
		svcUpds, svcUsers := r.deliverServiceAction(ctx, sc, row.AdminID, row.ParticipantID, time.Now().UnixNano(), act)
		upds = append(upds, svcUpds...)
		users = append(users, svcUsers...)
	}
	return &tl.Updates{Updates: upds, Users: users, Date: now}, nil
}

func (r *Router) phoneSendSignalingData(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneSendSignalingDataRequest)
	if ipc, ok := in.Peer.(*tl.InputPhoneCall); ok && r.bus != nil {
		if row, _ := r.store.GetPhoneCall(ctx, ipc.Id); row != nil {
			other := row.AdminID
			if other == uid {
				other = row.ParticipantID
			}
			r.bus.PublishToUser(other, 0, &tl.UpdateShort{
				Update: &tl.UpdatePhoneCallSignalingData{PhoneCallId: ipc.Id, Data: in.Data},
				Date:   int32(time.Now().Unix()),
			})
		}
	}
	return tl.FromBool(true), nil
}

func groupCallRowToTL(row *store.GroupCallRow) *tl.GroupCall {
	var title *string
	if row.Title != "" {
		title = tl.Ptr(row.Title)
	}
	return &tl.GroupCall{
		CanChangeJoinMuted:     true,
		CanStartVideo:          true,
		RecordVideoActive:      row.RecordActive,
		RtmpStream:             row.RTMPStream,
		Id:                     row.ID,
		AccessHash:             row.AccessHash,
		ParticipantsCount:      row.ParticipantsCount,
		Title:                  title,
		UnmutedVideoLimit:      20,
		Version:                row.Version,
	}
}

func (r *Router) phoneCreateGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneCreateGroupCallRequest)
	pt, pid, err := resolveInputPeer(sc, in.Peer)
	if err != nil {
		return nil, err
	}
	title := "Voice Chat"
	if in.Title != nil && *in.Title != "" {
		title = *in.Title
	}
	row, err := r.store.CreateGroupCall(ctx, pt, pid, title, in.RtmpStream)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "GROUPCALL_CREATE_FAILED"}
	}
	if r.sfu != nil {
		r.sfu.GetOrCreateRoom(row.ID, row.AccessHash, row.Title, row.RTMPStream)
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateGroupCall{
				Peer: peerToTL(pt, pid),
				Call: groupCallRowToTL(row),
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) phoneCreateConferenceCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	row, err := r.store.CreateGroupCall(ctx, store.PeerTypeUser, uid, "Conference Call", false)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "GROUPCALL_CREATE_FAILED"}
	}
	if r.sfu != nil {
		r.sfu.GetOrCreateRoom(row.ID, row.AccessHash, row.Title, false)
	}
	in := req.(*tl.PhoneCreateConferenceCallRequest)
	gc := groupCallRowToTL(row)
	gc.Conference = true
	upds := []tl.UpdateClass{&tl.UpdateGroupCall{Call: gc}}
	if in.Params != nil {
		if dj, ok := in.Params.(*tl.DataJSON); ok && r.sfu != nil {
			rm := r.sfu.GetOrCreateRoom(row.ID, row.AccessHash, row.Title, false)
			ans, _ := rm.NegotiateParticipant(uid, 1, dj.Data)
			upds = append(upds, &tl.UpdateGroupCallConnection{Params: &tl.DataJSON{Data: ans}})
		}
	}
	return &tl.Updates{Updates: upds, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneJoinGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneJoinGroupCallRequest)
	callID := resolveInputGroupCallID(in.Call)
	row, _ := r.store.GetGroupCall(ctx, callID)
	if row == nil {
		return nil, &session.RPCError{Code: 400, Message: "GROUPCALL_INVALID"}
	}
	pt, pid, err := resolveInputPeer(sc, in.JoinAs)
	if err != nil {
		pt, pid = store.PeerTypeUser, uid
	}
	src := int32((uid & 0x0fffffff) | 1)
	_ = r.store.JoinGroupCall(ctx, callID, pt, pid, src, in.Muted)

	rawParams := "{}"
	if dj, ok := in.Params.(*tl.DataJSON); ok {
		rawParams = dj.Data
	}
	ansJSON := "{}"
	if r.sfu != nil {
		rm := r.sfu.GetOrCreateRoom(row.ID, row.AccessHash, row.Title, row.RTMPStream)
		ans, nerr := rm.NegotiateParticipant(uid, src, rawParams)
		if nerr == nil {
			ansJSON = ans
		}
	}
	row, _ = r.store.GetGroupCall(ctx, callID)
	now := int32(time.Now().Unix())
	selfPart := &tl.GroupCallParticipant{
		Muted:  in.Muted,
		Self:   true,
		Peer:   peerToTL(pt, pid),
		Date:   now,
		Source: src,
	}
	otherPart := &tl.GroupCallParticipant{
		Muted:      in.Muted,
		JustJoined: true,
		Peer:       peerToTL(pt, pid),
		Date:       now,
		Source:     src,
	}
	r.broadcastGroupCallParticipants(ctx, row.ID, row.AccessHash, row.Version, uid, []tl.GroupCallParticipantClass{otherPart})
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateGroupCallConnection{Params: &tl.DataJSON{Data: ansJSON}},
			&tl.UpdateGroupCall{Call: groupCallRowToTL(row)},
			&tl.UpdateGroupCallParticipants{
				Call:         &tl.InputGroupCall{Id: row.ID, AccessHash: row.AccessHash},
				Participants: []tl.GroupCallParticipantClass{selfPart},
				Version:      row.Version,
			},
		},
		Date: now,
	}, nil
}

func (r *Router) broadcastGroupCallParticipants(ctx context.Context, callID, accessHash int64, version int32, excludeUID int64, participants []tl.GroupCallParticipantClass) {
	if r.bus == nil || len(participants) == 0 {
		return
	}
	rows, err := r.store.ListGroupCallParticipants(ctx, callID)
	if err != nil {
		return
	}
	now := int32(time.Now().Unix())
	upd := &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateGroupCallParticipants{
				Call:         &tl.InputGroupCall{Id: callID, AccessHash: accessHash},
				Participants: participants,
				Version:      version,
			},
		},
		Date: now,
	}
	for _, p := range rows {
		if p.PeerType == store.PeerTypeUser && p.PeerID != 0 && p.PeerID != excludeUID {
			r.bus.PublishToUser(p.PeerID, 0, upd)
		}
	}
}

func (r *Router) phoneLeaveGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneLeaveGroupCallRequest)
	callID := resolveInputGroupCallID(in.Call)
	_ = r.store.LeaveGroupCall(ctx, callID, in.Source)
	if r.sfu != nil {
		if rm, ok := r.sfu.GetRoom(callID); ok {
			rm.RemoveParticipant(uid)
		}
	}
	if row, _ := r.store.GetGroupCall(ctx, callID); row != nil {
		leftPart := &tl.GroupCallParticipant{
			Left:   true,
			Peer:   &tl.PeerUser{UserId: uid},
			Date:   int32(time.Now().Unix()),
			Source: in.Source,
		}
		r.broadcastGroupCallParticipants(ctx, row.ID, row.AccessHash, row.Version, uid, []tl.GroupCallParticipantClass{leftPart})
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneDiscardGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneDiscardGroupCallRequest)
	callID := resolveInputGroupCallID(in.Call)
	_ = r.store.DiscardGroupCall(ctx, callID)
	if r.sfu != nil {
		r.sfu.CloseRoom(callID)
	}
	var ah int64
	if igc, ok := in.Call.(*tl.InputGroupCall); ok {
		ah = igc.AccessHash
	}
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateGroupCall{Call: &tl.GroupCallDiscarded{Id: callID, AccessHash: ah}},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) phoneGetGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneGetGroupCallRequest)
	callID := resolveInputGroupCallID(in.Call)
	row, _ := r.store.GetGroupCall(ctx, callID)
	if row == nil {
		return nil, &session.RPCError{Code: 400, Message: "GROUPCALL_INVALID"}
	}
	parts, _ := r.store.ListGroupCallParticipants(ctx, callID)
	tlParts := make([]tl.GroupCallParticipantClass, 0, len(parts))
	for _, p := range parts {
		tlParts = append(tlParts, &tl.GroupCallParticipant{
			Muted:  p.Muted,
			Self:   p.PeerID == uid,
			Peer:   peerToTL(p.PeerType, p.PeerID),
			Date:   int32(p.JoinedAt.Unix()),
			Source: p.Source,
		})
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PhoneGroupCall{
		Call:                   groupCallRowToTL(row),
		Participants:           tlParts,
		ParticipantsNextOffset: "",
		Users:                  []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) phoneGetGroupParticipants(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneGetGroupParticipantsRequest)
	callID := resolveInputGroupCallID(in.Call)
	parts, _ := r.store.ListGroupCallParticipants(ctx, callID)
	tlParts := make([]tl.GroupCallParticipantClass, 0, len(parts))
	for _, p := range parts {
		tlParts = append(tlParts, &tl.GroupCallParticipant{
			Muted:  p.Muted,
			Self:   p.PeerID == uid,
			Peer:   peerToTL(p.PeerType, p.PeerID),
			Date:   int32(p.JoinedAt.Unix()),
			Source: p.Source,
		})
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PhoneGroupParticipants{
		Count:        int32(len(tlParts)),
		Participants: tlParts,
		NextOffset:   "",
		Users:        []tl.UserClass{r.userToTL(ctx, u, uid)},
		Version:      1,
	}, nil
}

func (r *Router) phoneCheckGroupCall(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneCheckGroupCallRequest)
	return &tl.VectorInt32{Items: in.Sources}, nil
}

func (r *Router) phoneToggleGroupCallRecord(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneToggleGroupCallRecordRequest)
	callID := resolveInputGroupCallID(in.Call)
	_ = r.store.UpdateGroupCallField(ctx, callID, "record_active = $2", in.Start)
	if r.sfu != nil {
		if rm, ok := r.sfu.GetRoom(callID); ok {
			rm.RecordActive = in.Start
		}
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneEditGroupCallTitle(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneEditGroupCallTitleRequest)
	callID := resolveInputGroupCallID(in.Call)
	_ = r.store.UpdateGroupCallField(ctx, callID, "title = $2", in.Title)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneGetGroupCallJoinAs(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	u, _ := r.store.GetUserByID(ctx, uid)
	return &tl.PhoneJoinAsPeers{
		Peers: []tl.PeerClass{&tl.PeerUser{UserId: uid}},
		Users: []tl.UserClass{r.userToTL(ctx, u, uid)},
	}, nil
}

func (r *Router) phoneExportGroupCallInvite(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneExportGroupCallInviteRequest)
	callID := resolveInputGroupCallID(in.Call)
	hash, err := r.store.SetGroupCallInviteHash(ctx, callID, randomHex(8))
	if err != nil || hash == "" {
		hash = randomHex(8)
	}
	return &tl.PhoneExportedGroupCallInvite{Link: "https://t.me/+call_" + hash}, nil
}

func (r *Router) phoneSetCallRating(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	_ = r.store.SetKV(ctx, uid, "phone", "last_call_rating", req)
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneInviteToGroupCall(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneInviteToGroupCallRequest)
	callID := resolveInputGroupCallID(in.Call)
	var userIDs []int64
	var users []tl.UserClass
	for _, iu := range in.Users {
		if id, err := resolveInputUserID(sc, iu); err == nil && id != 0 {
			userIDs = append(userIDs, id)
			if u, err := r.store.GetUserByID(ctx, id); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}
	if callID != 0 && len(userIDs) > 0 {
		_ = r.store.InviteGroupCallParticipants(ctx, callID, userIDs)
	}
	return &tl.Updates{Users: users, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneJoinGroupCallPresentation(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneJoinGroupCallPresentationRequest)
	callID := resolveInputGroupCallID(in.Call)
	if callID != 0 {
		_ = r.store.SetGroupCallPresentation(ctx, callID, uid, true)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneLeaveGroupCallPresentation(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneLeaveGroupCallPresentationRequest)
	callID := resolveInputGroupCallID(in.Call)
	if callID != 0 {
		_ = r.store.SetGroupCallPresentation(ctx, callID, uid, false)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneGetGroupCallStreamChannels(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PhoneGroupCallStreamChannels{}, nil
}

func (r *Router) phoneGetGroupCallStreamRtmpUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	host, _ := r.reflectorHostPort()
	return &tl.PhoneGroupCallStreamRtmpUrl{
		Url: fmt.Sprintf("rtmp://%s:1935/live", host),
		Key: "margelet_stream_" + randomHex(8),
	}, nil
}

func (r *Router) phoneToggleGroupCallSettings(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneToggleGroupCallSettingsRequest)
	callID := resolveInputGroupCallID(in.Call)
	if in.JoinMuted != nil {
		_ = r.store.UpdateGroupCallField(ctx, callID, "join_muted = $2", tl.IsTrue(in.JoinMuted))
	}
	row, _ := r.store.GetGroupCall(ctx, callID)
	var upds []tl.UpdateClass
	if row != nil {
		upds = append(upds, &tl.UpdateGroupCall{Call: groupCallRowToTL(row)})
	}
	return &tl.Updates{Updates: upds, Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneEditGroupCallParticipant(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneEditGroupCallParticipantRequest)
	callID := resolveInputGroupCallID(in.Call)
	pt, pid, perr := resolveInputPeer(sc, in.Participant)
	if perr != nil || pid == 0 {
		pt, pid = store.PeerTypeUser, uid
	}
	var mutedPtr, raisePtr *bool
	if in.Muted != nil {
		b := tl.IsTrue(in.Muted)
		mutedPtr = &b
	}
	if in.RaiseHand != nil {
		b := tl.IsTrue(in.RaiseHand)
		raisePtr = &b
	}
	_ = r.store.EditGroupCallParticipant(ctx, callID, pt, pid, mutedPtr, in.Volume, raisePtr)
	row, _ := r.store.GetGroupCall(ctx, callID)
	ver := int32(1)
	var ah int64
	if row != nil {
		ver = row.Version
		ah = row.AccessHash
	}
	var updatedParts []tl.GroupCallParticipantClass
	if parts, perr := r.store.ListGroupCallParticipants(ctx, callID); perr == nil {
		for _, p := range parts {
			if p.PeerType == pt && p.PeerID == pid {
				updatedParts = append(updatedParts, &tl.GroupCallParticipant{
					Muted:  p.Muted,
					Self:   p.PeerID == uid,
					Peer:   peerToTL(p.PeerType, p.PeerID),
					Date:   int32(p.JoinedAt.Unix()),
					Source: p.Source,
					Volume: tl.Ptr(p.Volume),
				})
				break
			}
		}
	}
	r.broadcastGroupCallParticipants(ctx, callID, ah, ver, uid, updatedParts)
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateGroupCallParticipants{
				Call:         &tl.InputGroupCall{Id: callID, AccessHash: ah},
				Participants: updatedParts,
				Version:      ver,
			},
		},
		Date: int32(time.Now().Unix()),
	}, nil
}

func (r *Router) phoneSendGroupCallMessage(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.PhoneSendGroupCallMessageRequest)
	callID := resolveInputGroupCallID(in.Call)
	txt := ""
	if tw, ok := in.Message.(*tl.TextWithEntities); ok {
		txt = tw.Text
	}
	_ = r.store.SetKV(ctx, uid, "groupcall_msg", fmt.Sprintf("%d:%d", callID, time.Now().UnixNano()), map[string]any{"call_id": callID, "user_id": uid, "text": txt})
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) phoneGetGroupCallStars(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.PhoneGroupCallStars{TotalStars: 0}, nil
}
