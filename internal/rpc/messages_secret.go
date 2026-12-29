package rpc

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/crypto"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerMessagesSecret() {
	r.register(&tl.MessagesGetDhConfigRequest{}, r.messagesGetDhConfig)
	r.register(&tl.MessagesRequestEncryptionRequest{}, r.messagesRequestEncryption)
	r.register(&tl.MessagesAcceptEncryptionRequest{}, r.messagesAcceptEncryption)
	r.register(&tl.MessagesDiscardEncryptionRequest{}, r.messagesDiscardEncryption)
	r.register(&tl.MessagesSetEncryptedTypingRequest{}, r.messagesSetEncryptedTyping)
	r.register(&tl.MessagesReadEncryptedHistoryRequest{}, r.messagesReadEncryptedHistory)
	r.register(&tl.MessagesSendEncryptedRequest{}, r.messagesSendEncrypted)
	r.register(&tl.MessagesSendEncryptedFileRequest{}, r.messagesSendEncryptedFile)
	r.register(&tl.MessagesSendEncryptedServiceRequest{}, r.messagesSendEncryptedService)
	r.register(&tl.MessagesReceivedQueueRequest{}, r.messagesReceivedQueue)
	r.register(&tl.MessagesReportEncryptedSpamRequest{}, r.messagesReportEncryptedSpam)
	r.register(&tl.MessagesUploadEncryptedFileRequest{}, r.messagesUploadEncryptedFile)
}

func (r *Router) messagesGetDhConfig(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesGetDhConfigRequest)
	randLen := int(in.RandomLength)
	if randLen <= 0 || randLen > 4096 {
		randLen = 256
	}
	rnd := make([]byte, randLen)
	_, _ = rand.Read(rnd)
	if in.Version == 1 {
		return &tl.MessagesDhConfigNotModified{Random: rnd}, nil
	}
	pCopy := make([]byte, len(crypto.TelegramGoodPrimeBytes))
	copy(pCopy, crypto.TelegramGoodPrimeBytes)
	return &tl.MessagesDhConfig{
		G:       crypto.TelegramDHGenerator,
		P:       pCopy,
		Version: 1,
		Random:  rnd,
	}, nil
}

func (r *Router) messagesRequestEncryption(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesRequestEncryptionRequest)
	targetID, err := resolveInputUserID(sc, in.UserId)
	if err != nil || targetID == 0 {
		return nil, &session.RPCError{Code: 400, Message: "USER_ID_INVALID"}
	}
	if err := r.checkUserBlocked(ctx, uid, targetID); err != nil {
		return nil, err
	}
	row, err := r.store.CreateSecretChat(ctx, uid, targetID, in.GA)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "ENCRYPTION_CREATE_FAILED"}
	}
	now := int32(row.Date.Unix())
	if r.bus != nil {
		adminUser, _ := r.store.GetUserByID(ctx, uid)
		r.bus.PublishToUser(targetID, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateEncryption{
					Chat: &tl.EncryptedChatRequested{
						Id:            row.ID,
						AccessHash:    row.AccessHash,
						Date:          now,
						AdminId:       row.AdminID,
						ParticipantId: row.ParticipantID,
						GA:            row.GA,
					},
					Date: now,
				},
			},
			Users: []tl.UserClass{r.userToTL(ctx, adminUser, targetID)},
			Date:  now,
		})
	}
	return &tl.EncryptedChatWaiting{
		Id:            row.ID,
		AccessHash:    row.AccessHash,
		Date:          now,
		AdminId:       row.AdminID,
		ParticipantId: row.ParticipantID,
	}, nil
}

func (r *Router) messagesAcceptEncryption(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesAcceptEncryptionRequest)
	iec, ok := in.Peer.(*tl.InputEncryptedChat)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_ID_INVALID"}
	}
	row, err := r.store.AcceptSecretChat(ctx, iec.ChatId, in.GB, in.KeyFingerprint)
	if err != nil {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_ID_INVALID"}
	}
	now := int32(row.Date.Unix())
	toAdmin := &tl.EncryptedChat{
		Id:             row.ID,
		AccessHash:     row.AccessHash,
		Date:           now,
		AdminId:        row.AdminID,
		ParticipantId:  row.ParticipantID,
		GAOrB:          row.GAOrB, // Bob's g_b delivered to initiator Alice
		KeyFingerprint: row.KeyFingerprint,
	}
	toParticipant := &tl.EncryptedChat{
		Id:             row.ID,
		AccessHash:     row.AccessHash,
		Date:           now,
		AdminId:        row.AdminID,
		ParticipantId:  row.ParticipantID,
		GAOrB:          row.GA, // Alice's g_a returned to accepting participant Bob
		KeyFingerprint: row.KeyFingerprint,
	}
	if r.bus != nil {
		partUser, _ := r.store.GetUserByID(ctx, uid)
		r.bus.PublishToUser(row.AdminID, 0, &tl.Updates{
			Updates: []tl.UpdateClass{
				&tl.UpdateEncryption{
					Chat: toAdmin,
					Date: now,
				},
			},
			Users: []tl.UserClass{r.userToTL(ctx, partUser, row.AdminID)},
			Date:  now,
		})
	}
	return toParticipant, nil
}

func (r *Router) messagesDiscardEncryption(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesDiscardEncryptionRequest)
	row, _ := r.store.GetSecretChat(ctx, in.ChatId)
	if err := r.store.DiscardSecretChat(ctx, in.ChatId); err != nil {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_ID_INVALID"}
	}
	if row != nil && r.bus != nil {
		other := secretChatCounterparty(row, uid)
		if other != 0 {
			r.bus.PublishToUser(other, 0, &tl.UpdateShort{
				Update: &tl.UpdateEncryption{
					Chat: &tl.EncryptedChatDiscarded{
						Id:             in.ChatId,
						HistoryDeleted: in.DeleteHistory,
					},
					Date: int32(time.Now().Unix()),
				},
				Date: int32(time.Now().Unix()),
			})
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesSetEncryptedTyping(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSetEncryptedTypingRequest)
	if iec, ok := in.Peer.(*tl.InputEncryptedChat); ok {
		if row, _ := r.store.GetSecretChat(ctx, iec.ChatId); row != nil && r.bus != nil && tl.IsTrue(in.Typing) {
			if other := secretChatCounterparty(row, uid); other != 0 {
				r.bus.PublishToUser(other, 0, &tl.UpdateShort{
					Update: &tl.UpdateEncryptedChatTyping{ChatId: iec.ChatId},
					Date:   int32(time.Now().Unix()),
				})
			}
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesReadEncryptedHistory(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReadEncryptedHistoryRequest)
	if iec, ok := in.Peer.(*tl.InputEncryptedChat); ok {
		if row, _ := r.store.GetSecretChat(ctx, iec.ChatId); row != nil && r.bus != nil {
			if other := secretChatCounterparty(row, uid); other != 0 {
				now := int32(time.Now().Unix())
				r.bus.PublishToUser(other, 0, &tl.UpdateShort{
					Update: &tl.UpdateEncryptedMessagesRead{
						ChatId:  iec.ChatId,
						MaxDate: in.MaxDate,
						Date:    now,
					},
					Date: now,
				})
			}
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesSendEncrypted(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendEncryptedRequest)
	return r.deliverEncryptedMessage(ctx, uid, in.Peer, in.RandomId, in.Data, nil, false)
}

func (r *Router) messagesSendEncryptedFile(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendEncryptedFileRequest)
	ef := r.resolveInputEncryptedFile(ctx, sc, in.File)
	res, err := r.deliverEncryptedMessage(ctx, uid, in.Peer, in.RandomId, in.Data, ef, false)
	if err != nil {
		return nil, err
	}
	now := int32(time.Now().Unix())
	if sm, ok := res.(*tl.MessagesSentEncryptedMessage); ok {
		now = sm.Date
	}
	return &tl.MessagesSentEncryptedFile{
		Date: now,
		File: ef,
	}, nil
}

func (r *Router) messagesSendEncryptedService(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesSendEncryptedServiceRequest)
	return r.deliverEncryptedMessage(ctx, uid, in.Peer, in.RandomId, in.Data, nil, true)
}

func (r *Router) deliverEncryptedMessage(
	ctx context.Context,
	senderID int64,
	peer tl.InputEncryptedChatClass,
	randomID int64,
	data []byte,
	file tl.EncryptedFileClass,
	isService bool,
) (tl.Object, error) {
	iec, ok := peer.(*tl.InputEncryptedChat)
	if !ok {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_ID_INVALID"}
	}
	row, err := r.store.GetSecretChat(ctx, iec.ChatId)
	if err != nil || row == nil {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_ID_INVALID"}
	}
	if row.State == "discarded" {
		return nil, &session.RPCError{Code: 400, Message: "ENCRYPTION_DECLINED"}
	}
	now := int32(time.Now().Unix())
	if file == nil {
		file = &tl.EncryptedFileEmpty{}
	}
	var encMsg tl.EncryptedMessageClass
	if isService {
		encMsg = &tl.EncryptedMessageService{
			RandomId: randomID,
			ChatId:   iec.ChatId,
			Date:     now,
			Bytes:    data,
		}
	} else {
		encMsg = &tl.EncryptedMessage{
			RandomId: randomID,
			ChatId:   iec.ChatId,
			Date:     now,
			Bytes:    data,
			File:     file,
		}
	}
	if other := secretChatCounterparty(row, senderID); other != 0 {
		qts, qerr := r.store.AppendSecretQTSUpdate(ctx, other, func(qts int32) ([]byte, error) {
			return tl.Marshal(&tl.UpdateNewEncryptedMessage{
				Message: encMsg,
				Qts:     qts,
			})
		})
		if qerr == nil && r.bus != nil {
			r.bus.PublishToUser(other, 0, &tl.Updates{
				Updates: []tl.UpdateClass{
					&tl.UpdateNewEncryptedMessage{
						Message: encMsg,
						Qts:     qts,
					},
				},
				Date: now,
			})
		}
	}
	return &tl.MessagesSentEncryptedMessage{Date: now}, nil
}

func (r *Router) resolveInputEncryptedFile(ctx context.Context, sc *session.SessionContext, f tl.InputEncryptedFileClass) tl.EncryptedFileClass {
	dc := int32(r.cfg.DCID)
	switch v := f.(type) {
	case *tl.InputEncryptedFile:
		return &tl.EncryptedFile{
			Id:         v.Id,
			AccessHash: v.AccessHash,
			DcId:       dc,
		}
	case *tl.InputEncryptedFileUploaded:
		return r.assembleEncryptedParts(ctx, sc, v.Id, v.Md5Checksum, v.KeyFingerprint, dc)
	case *tl.InputEncryptedFileBigUploaded:
		return r.assembleEncryptedParts(ctx, sc, v.Id, "", v.KeyFingerprint, dc)
	default:
		return &tl.EncryptedFileEmpty{}
	}
}

func (r *Router) assembleEncryptedParts(ctx context.Context, sc *session.SessionContext, clientFileID int64, md5sum string, keyFP int32, dc int32) tl.EncryptedFileClass {
	parts, _ := r.store.ListUploadParts(ctx, sc.AuthKeyID, clientFileID)
	if len(parts) > 0 {
		partPaths := make([]string, len(parts))
		for i, p := range parts {
			partPaths[i] = p.DataPath
		}
		if blobKey, totalSize, err := r.blob.AssembleParts(ctx, partPaths); err == nil {
			_ = r.store.DeleteUploadParts(ctx, sc.AuthKeyID, clientFileID)
			if fr, serr := r.store.SaveFile(ctx, store.FileRow{
				OwnerID:     sc.UserID,
				Kind:        "encrypted",
				MimeType:    "application/octet-stream",
				FileName:    "encrypted.bin",
				Size:        totalSize,
				MD5Checksum: md5sum,
				BlobKey:     blobKey,
				DCID:        dc,
			}); serr == nil && fr != nil {
				return &tl.EncryptedFile{
					Id:             fr.ID,
					AccessHash:     fr.AccessHash,
					Size:           fr.Size,
					DcId:           dc,
					KeyFingerprint: keyFP,
				}
			}
		}
	}
	return &tl.EncryptedFile{
		Id:             clientFileID,
		AccessHash:     clientFileID ^ 0x51a7,
		DcId:           dc,
		KeyFingerprint: keyFP,
	}
}

func secretChatCounterparty(row *store.SecretChatRow, selfID int64) int64 {
	if row.AdminID == selfID {
		return row.ParticipantID
	}
	return row.AdminID
}

func (r *Router) messagesReceivedQueue(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesReceivedQueueRequest)
	blobs, aerr := r.store.AckSecretQueue(ctx, uid, in.MaxQts)
	if aerr != nil {
		return &tl.VectorInt64{}, nil
	}
	randomIDs := make([]int64, 0, len(blobs))
	for _, b := range blobs {
		obj, uerr := tl.Unmarshal(b)
		if uerr != nil {
			continue
		}
		var em tl.EncryptedMessageClass
		switch v := obj.(type) {
		case *tl.UpdateNewEncryptedMessage:
			em = v.Message
		case tl.EncryptedMessageClass:
			em = v
		}
		switch m := em.(type) {
		case *tl.EncryptedMessage:
			randomIDs = append(randomIDs, m.RandomId)
		case *tl.EncryptedMessageService:
			randomIDs = append(randomIDs, m.RandomId)
		}
	}
	return &tl.VectorInt64{Items: randomIDs}, nil
}

func (r *Router) messagesReportEncryptedSpam(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

func (r *Router) messagesUploadEncryptedFile(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.MessagesUploadEncryptedFileRequest)
	return r.resolveInputEncryptedFile(ctx, sc, in.File), nil
}
