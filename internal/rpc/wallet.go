package rpc

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hxc1818/margeleT_Server/internal/store"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerWallet() {
	r.register(&tl.WalletGetStateRequest{}, r.walletGetState)
	r.register(&tl.WalletGetUserAddressesRequest{}, r.walletGetUserAddresses)
	r.register(&tl.WalletGetTransactionsRequest{}, r.walletGetTransactions)
	r.register(&tl.WalletGetTransactionsByIDsRequest{}, r.walletGetTransactions)
	r.register(&tl.WalletGetTransactionsByMsgHashRequest{}, r.walletGetTransactions)
	r.register(&tl.WalletExportSecretPhraseRequest{}, r.walletExportSecretPhrase)
	r.register(&tl.WalletFetchEncryptedSecretPhrasePartRequest{}, r.walletFetchEncryptedSecretPhrasePart)
	r.register(&tl.WalletReplaceWalletRequest{}, r.walletReplaceWallet)
	r.register(&tl.WalletDisableBackupRequest{}, r.walletSetBackup(false))
	r.register(&tl.WalletGetBackupHolderDcsRequest{}, r.walletGetBackupHolderDcs)
	r.register(&tl.WalletEnableBackupRequest{}, r.walletEnableBackup)
	r.register(&tl.WalletGetProofChallengeRequest{}, r.walletGetProofChallenge)
	r.register(&tl.WalletSendTransferRequest{}, r.walletSendTransfer)
	r.register(&tl.WalletGetGaslessInfoRequest{}, r.walletGetGaslessInfo)
	r.register(&tl.WalletGetExistingWaltBalanceRequest{}, r.walletGetExistingBalance)
	r.register(&tl.WalletGetNftsRequest{}, r.walletGetNfts)
	r.register(&tl.WalletTonConnectCreateSessionRequest{}, r.walletTonConnectCreateSession)
	r.register(&tl.WalletTonConnectRegisterKeyRequest{}, r.walletTonConnectRegisterKey)
	r.register(&tl.WalletTonConnectSubmitConnectResultRequest{}, r.walletTonConnectSubmitConnectResult)
	r.register(&tl.WalletTonConnectGetPendingRequest{}, r.walletTonConnectGetPending)
	r.register(&tl.WalletTonConnectClaimRequestRequest{}, r.walletBoolOK)
	r.register(&tl.WalletTonConnectSubmitResponseRequest{}, r.walletBoolOK)
	r.register(&tl.WalletTonConnectNextEventIdRequest{}, r.walletTonConnectNextEventId)
	r.register(&tl.WalletTonConnectCloseSessionRequest{}, r.walletTonConnectCloseSession)
	r.register(&tl.WalletTonConnectGetSessionsRequest{}, r.walletTonConnectGetSessions)
	r.register(&tl.WalletSetCardStickersRequest{}, r.walletSetCardStickers)
	r.register(&tl.WalletGetStakingInfoRequest{}, r.walletGetStakingInfo)
	r.register(&tl.WalletStakeRequest{}, r.walletStake)
	r.register(&tl.WalletUnstakeRequest{}, r.walletUnstake)

	// Toncenter & Fragment
	r.register(&tl.ToncenterPerformApiRequestRequest{}, r.toncenterPerformApiRequest)
	r.register(&tl.ToncenterGetStreamingUrlRequest{}, r.toncenterGetStreamingUrl)
	r.register(&tl.FragmentGetCollectibleInfoRequest{}, r.fragmentGetCollectibleInfo)
}

func (r *Router) walletBoolOK(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return tl.FromBool(true), nil
}

type walletExportEntry struct {
	userID    int64
	mnemonic  string
	shares    [3][]byte
	nextDC    int
	expiresAt time.Time
}

var (
	walletExportMu sync.Mutex
	walletExports  = make(map[string]*walletExportEntry)
)

func walletBackupHolderDCKey(dc int32) ([ed25519.SeedSize]byte, ed25519.PublicKey) {
	seed := sha256.Sum256([]byte(fmt.Sprintf("margelet-wallet-backup-holder-dc-%d", dc)))
	priv := ed25519.NewKeyFromSeed(seed[:])
	return seed, priv.Public().(ed25519.PublicKey)
}

func walletRowToStateTL(w *store.WalletRow) *tl.WalletState {
	if w == nil {
		return &tl.WalletState{}
	}
	return &tl.WalletState{
		BackupEnabled:   w.BackupEnabled,
		CanExportPhrase: w.BackupEnabled && strings.TrimSpace(w.Mnemonic) != "",
		CanEnableBackup: !w.BackupEnabled,
		Address:         w.Address,
		PublicKey:       w.PublicKey,
		Balance:         w.BalanceNano,
	}
}

func (r *Router) walletEmptyUpdates(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) walletGetState(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	w, err := r.store.EnsureWallet(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	return walletRowToStateTL(w), nil
}

func (r *Router) walletGetUserAddresses(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in, _ := req.(*tl.WalletGetUserAddressesRequest)
	addrs := make([]tl.WalletUserAddressClass, 0)
	seenUsers := make(map[int64]bool)
	seenAddrs := make(map[string]bool)
	users := make([]tl.UserClass, 0)

	addWallet := func(w *store.WalletRow) {
		if w == nil || seenAddrs[w.Address] {
			return
		}
		seenAddrs[w.Address] = true
		targetUID := w.UserID
		addrs = append(addrs, &tl.WalletUserAddress{
			UserId:    tl.Ptr(targetUID),
			Address:   w.Address,
			PublicKey: w.PublicKey,
		})
		if !seenUsers[targetUID] {
			seenUsers[targetUID] = true
			if u, err := r.store.GetUserByID(ctx, targetUID); err == nil && u != nil {
				users = append(users, r.userToTL(ctx, u, uid))
			}
		}
	}

	if in != nil {
		for _, iu := range in.Id {
			var targetUID int64
			switch v := iu.(type) {
			case *tl.InputUserSelf:
				targetUID = uid
			case *tl.InputUser:
				targetUID = v.UserId
			case *tl.InputUserFromMessage:
				targetUID = v.UserId
			}
			if targetUID == 0 {
				continue
			}
			if w, err := r.store.EnsureWallet(ctx, targetUID); err == nil {
				addWallet(w)
			}
		}
		for _, addr := range in.Addresses {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			if w, err := r.store.GetWalletByAddress(ctx, addr); err == nil {
				addWallet(w)
			}
		}
	}
	return &tl.WalletUserAddresses{
		Addresses: addrs,
		Users:     users,
	}, nil
}

func (r *Router) httpBaseURL() string {
	host := strings.TrimSpace(r.cfg.AdvertiseHost)
	if host == "" {
		host = "127.0.0.1"
	}
	port := "8080"
	if idx := strings.LastIndex(r.cfg.BootstrapAddr, ":"); idx >= 0 && idx+1 < len(r.cfg.BootstrapAddr) {
		port = r.cfg.BootstrapAddr[idx+1:]
	}
	return fmt.Sprintf("http://%s:%s", host, port)
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func walletErrToRPC(err error) error {
	switch {
	case errors.Is(err, store.ErrInsufficientFunds):
		return &session.RPCError{Code: 400, Message: "BALANCE_TOO_LOW"}
	case errors.Is(err, store.ErrInvalidAmount):
		return &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	default:
		return &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
}

func (r *Router) walletGetTransactions(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	var bal int64
	if w != nil {
		bal = w.BalanceNano
	}

	var rows []store.WalletTxRow
	switch in := req.(type) {
	case *tl.WalletGetTransactionsByIDsRequest:
		rows, _ = r.store.ListWalletTransactionsByIDs(ctx, uid, in.Id)
	case *tl.WalletGetTransactionsByMsgHashRequest:
		rows, _ = r.store.ListWalletTransactionsByMsgHash(ctx, in.MsgHash)
	case *tl.WalletGetTransactionsRequest:
		limit := int(in.Limit)
		if limit <= 0 {
			limit = 50
		}
		rows, _ = r.store.ListWalletTransactionsFiltered(ctx, uid, in.Inbound, in.Outbound, limit)
	default:
		rows, _ = r.store.ListWalletTransactions(ctx, uid, 50)
	}

	txs := make([]tl.WalletTransactionClass, 0, len(rows))
	var users []tl.UserClass
	seenUsers := make(map[int64]bool)
	for _, row := range rows {
		incoming := row.Incoming || row.AmountNano > 0
		peerUID := row.ToUserID
		peerAddr := row.ToAddress
		if incoming {
			peerUID = row.FromUserID
			peerAddr = row.FromAddress
		}
		if peerAddr == "" {
			peerAddr = row.ToAddress
		}
		var peer tl.WalletTransactionPeerClass
		if peerUID != 0 {
			peer = &tl.WalletTransactionPeerUser{UserId: peerUID, Address: peerAddr}
			if !seenUsers[peerUID] {
				seenUsers[peerUID] = true
				if u, err := r.store.GetUserByID(ctx, peerUID); err == nil && u != nil {
					users = append(users, r.userToTL(ctx, u, uid))
				}
			}
		} else if peerAddr != "" {
			peer = &tl.WalletTransactionPeerAddress{Address: peerAddr}
		}
		var comment *string
		if row.Comment != "" {
			comment = tl.Ptr(row.Comment)
		}
		var txHash *string
		if row.MsgHash != "" {
			txHash = tl.Ptr(row.MsgHash)
		}
		txs = append(txs, &tl.WalletTransaction{
			Incoming: incoming,
			Id:       row.ID,
			Amount:   abs64(row.AmountNano),
			Fee:      row.FeeNano,
			Date:     int32(row.Date.Unix()),
			Peer:     peer,
			Comment:  comment,
			TxHash:   txHash,
		})
	}
	return &tl.WalletTransactions{
		Balance:      bal,
		Transactions: txs,
		Users:        users,
	}, nil
}

func (r *Router) walletExportSecretPhrase(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	w, err := r.store.EnsureWallet(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	if !w.BackupEnabled || strings.TrimSpace(w.Mnemonic) == "" {
		return nil, &session.RPCError{Code: 400, Message: "BACKUP_NOT_ENABLED"}
	}
	seed215, err := store.FormatWalletPhraseSeed215(w.Mnemonic)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	parts, err := store.SplitWalletSeedXOR(seed215, 3)
	if err != nil || len(parts) != 3 {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	token := randomHex(16)
	now := time.Now()
	walletExportMu.Lock()
	for k, v := range walletExports {
		if now.After(v.expiresAt) {
			delete(walletExports, k)
		}
	}
	walletExports[token] = &walletExportEntry{
		userID:    uid,
		mnemonic:  w.Mnemonic,
		shares:    [3][]byte{parts[0], parts[1], parts[2]},
		expiresAt: now.Add(5 * time.Minute),
	}
	walletExportMu.Unlock()

	r.logger.Printf("[WALLET] exportSecretPhrase uid=%d addr=%s backup=%v canExport=%v token=%s", uid, w.Address, w.BackupEnabled, true, token)
	return &tl.WalletSecretPhraseParts{
		Token: token,
		Dcs:   []int32{1, 2, 3},
	}, nil
}

func (r *Router) walletFetchEncryptedSecretPhrasePart(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletFetchEncryptedSecretPhrasePartRequest)
	if len(in.PublicKey) != ed25519.PublicKeySize {
		r.logger.Printf("[WALLET] fetchEncryptedSecretPhrasePart invalid pubkey len=%d uid=%d", len(in.PublicKey), uid)
		return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
	}
	walletExportMu.Lock()
	entry, ok := walletExports[in.Token]
	var share []byte
	var idx int
	valid := ok && entry != nil && entry.userID == uid && !time.Now().After(entry.expiresAt)
	if valid {
		idx = entry.nextDC % len(entry.shares)
		entry.nextDC++
		share = entry.shares[idx]
	}
	walletExportMu.Unlock()
	if !valid || len(share) == 0 {
		r.logger.Printf("[WALLET] fetchEncryptedSecretPhrasePart invalid token uid=%d ok=%v", uid, ok)
		return nil, &session.RPCError{Code: 400, Message: "TOKEN_INVALID"}
	}
	sealed, err := store.SealWalletPhrasePart(in.PublicKey, share)
	if err != nil {
		r.logger.Printf("[WALLET] fetchEncryptedSecretPhrasePart seal error uid=%d err=%v", uid, err)
		return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
	}
	r.logger.Printf("[WALLET] fetchEncryptedSecretPhrasePart uid=%d auth=%d sess=%d partIdx=%d token=%s", uid, sc.AuthKeyID, sc.SessionID, idx, in.Token)
	return &tl.WalletEncryptedSecretPhrasePart{Data: sealed}, nil
}

func (r *Router) walletGetBackupHolderDcs(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	items := make([]tl.WalletHolderDcClass, 0, 3)
	for dc := int32(1); dc <= 3; dc++ {
		_, pub := walletBackupHolderDCKey(dc)
		items = append(items, &tl.WalletHolderDc{
			Dc:        dc,
			PublicKey: []byte(pub),
		})
	}
	return &tl.VectorObject[tl.WalletHolderDcClass]{Items: items}, nil
}

func (r *Router) walletGetProofChallenge(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletProofChallenge{
		Payload: randomHex(16),
		Expires: int32(time.Now().Unix()) + 300,
		Domain:  "margelet.local",
	}, nil
}

func (r *Router) walletSetBackup(enabled bool) HandlerFunc {
	return func(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
		uid, err := requireAuth(sc)
		if err != nil {
			return nil, err
		}
		w, err := r.store.SetWalletBackup(ctx, uid, enabled)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		return walletRowToStateTL(w), nil
	}
}

func (r *Router) walletEnableBackup(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletEnableBackupRequest)
	curW, err := r.store.EnsureWallet(ctx, uid)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	mnemonic := curW.Mnemonic
	if len(in.Parts) > 0 {
		opened := make([][]byte, 0, len(in.Parts))
		for i, part := range in.Parts {
			dc := int32(i + 1)
			seed, _ := walletBackupHolderDCKey(dc)
			share, derr := store.OpenWalletPhrasePart(seed[:], part)
			if derr != nil {
				return nil, &session.RPCError{Code: 400, Message: "BACKUP_PARTS_INVALID"}
			}
			opened = append(opened, share)
		}
		combined, cerr := store.CombineWalletSeedXOR(opened)
		if cerr != nil {
			return nil, &session.RPCError{Code: 400, Message: "BACKUP_PARTS_INVALID"}
		}
		mnemonic = strings.Join(strings.Fields(strings.TrimSpace(string(combined))), " ")
		if !store.ValidateMnemonic(mnemonic) {
			return nil, &session.RPCError{Code: 400, Message: "BACKUP_PARTS_INVALID"}
		}
	}
	var newPub []byte
	if in.NewPublicKey != nil && len(*in.NewPublicKey) > 0 {
		if len(*in.NewPublicKey) != ed25519.PublicKeySize {
			return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
		}
		newPub = *in.NewPublicKey
	}
	w, err := r.store.UpdateWalletBackup(ctx, uid, mnemonic, newPub, true)
	if err != nil {
		return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
	}
	return walletRowToStateTL(w), nil
}

func (r *Router) walletReplaceWallet(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletReplaceWalletRequest)
	switch v := in.Wallet.(type) {
	case *tl.InputWalletNew:
		mnemonic, err := store.RandomRotationMnemonic12()
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		_, pub, _, err := store.DeriveRotationHalfKey(mnemonic)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		addr, _, err := store.DeriveWalletRev00Address(pub)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		w, err := r.store.ReplaceWallet(ctx, uid, addr, []byte(pub), []byte(pub), mnemonic, true)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		return walletRowToStateTL(w), nil
	case *tl.InputWalletImported:
		if len(v.PublicKey) != ed25519.PublicKeySize {
			return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
		}
		anchor := v.PublicKey
		if v.AnchorPublicKey != nil && len(*v.AnchorPublicKey) > 0 {
			if len(*v.AnchorPublicKey) != ed25519.PublicKeySize {
				return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
			}
			anchor = *v.AnchorPublicKey
		}
		addr, _, err := store.DeriveWalletRev00Address(anchor)
		if err != nil {
			return nil, &session.RPCError{Code: 400, Message: "PUBLIC_KEY_INVALID"}
		}
		w, err := r.store.ReplaceWallet(ctx, uid, addr, v.PublicKey, anchor, "", false)
		if err != nil {
			return nil, &session.RPCError{Code: 500, Message: "WALLET_ERROR"}
		}
		return walletRowToStateTL(w), nil
	default:
		return nil, &session.RPCError{Code: 400, Message: "WALLET_REPLACEMENT_INVALID"}
	}
}

func (r *Router) walletGetGaslessInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	now := time.Now()
	return &tl.Updates{
		Updates: []tl.UpdateClass{
			&tl.UpdateWalletGaslessInfo{
				Available:      false,
				Left:           0,
				ResetAt:        int32(now.Add(24 * time.Hour).Unix()),
				MinAmount:      100000000,
				RelayerAddress: store.FormatTONAddressBounceable("margelet-relayer"),
			},
		},
		Date: int32(now.Unix()),
	}, nil
}

func (r *Router) walletSendTransfer(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletSendTransferRequest)
	targetID, _ := resolveInputUserID(sc, in.UserId)

	destUQ, amount, _, parsed := store.ParseTONTransferBOC(in.DataNormal)
	bodyHash, _ := store.ComputeTONMessageBodyHashB64(in.DataNormal)
	if !parsed && len(in.DataNormal) == 8 {
		amount = int64(binary.BigEndian.Uint64(in.DataNormal))
	}
	if amount <= 0 {
		r.logger.Printf("[WALLET] sendTransfer invalid amount uid=%d target=%d bocLen=%d parsed=%v", uid, targetID, len(in.DataNormal), parsed)
		return nil, &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	}

	const defaultFee int64 = 5000000
	var txRow *store.WalletTxRow
	var txErr error
	switch {
	case targetID != 0:
		txRow, txErr = r.store.TransferWalletFunds(ctx, uid, targetID, amount, defaultFee, "transfer", bodyHash)
	case destUQ != "":
		txRow, txErr = r.store.TransferWalletByAddress(ctx, uid, destUQ, amount, defaultFee, "transfer", bodyHash)
	default:
		r.logger.Printf("[WALLET] sendTransfer missing recipient uid=%d dest=%q amt=%d", uid, destUQ, amount)
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	if txErr != nil {
		r.logger.Printf("[WALLET] sendTransfer failed uid=%d target=%d dest=%q amt=%d err=%v", uid, targetID, destUQ, amount, txErr)
		return nil, walletErrToRPC(txErr)
	}

	nowSec := int32(time.Now().Unix())
	updatedW, _ := r.store.EnsureWallet(ctx, uid)
	var updates []tl.UpdateClass
	var users []tl.UserClass

	if txRow != nil {
		var peer tl.WalletTransactionPeerClass
		if txRow.ToUserID != 0 {
			peer = &tl.WalletTransactionPeerUser{UserId: txRow.ToUserID, Address: txRow.ToAddress}
		} else {
			peer = &tl.WalletTransactionPeerAddress{Address: txRow.ToAddress}
		}
		var commentPtr *string
		if txRow.Comment != "" {
			commentPtr = tl.Ptr(txRow.Comment)
		}
		wtl := &tl.WalletTransaction{
			Incoming: false,
			Id:       txRow.ID,
			Amount:   abs64(txRow.AmountNano),
			Fee:      txRow.FeeNano,
			Date:     int32(txRow.Date.Unix()),
			Peer:     peer,
			Comment:  commentPtr,
			TxHash:   tl.Ptr(txRow.MsgHash),
		}
		updates = append(updates, &tl.UpdateSentWalletTransaction{
			Gasless:     false,
			MsgHash:     txRow.MsgHash,
			Transaction: wtl,
		})
	}
	if updatedW != nil {
		updates = append(updates, &tl.UpdateWalletState{
			State: walletRowToStateTL(updatedW),
		})
	}

	effTargetID := targetID
	if effTargetID == 0 && txRow != nil {
		effTargetID = txRow.ToUserID
	}
	if effTargetID != 0 && effTargetID != uid && txRow != nil {
		act := &tl.MessageActionGramTransfer{
			Amount:        abs64(txRow.AmountNano),
			PeerAddress:   txRow.ToAddress,
			TransactionId: txRow.ID,
		}
		svcUpds, svcUsers := r.deliverServiceAction(ctx, sc, uid, effTargetID, in.RandomId, act)
		updates = append(updates, svcUpds...)
		users = append(users, svcUsers...)
		if r.bus != nil {
			if targetW, terr := r.store.EnsureWallet(ctx, effTargetID); terr == nil && targetW != nil {
				r.bus.PublishToUser(effTargetID, 0, &tl.Updates{
					Updates: []tl.UpdateClass{&tl.UpdateWalletState{State: walletRowToStateTL(targetW)}},
					Date:    nowSec,
				})
			}
		}
	}

	r.logger.Printf("[WALLET] sendTransfer ok uid=%d target=%d dest=%q amt=%d bodyHash=%q", uid, effTargetID, destUQ, amount, bodyHash)
	return &tl.Updates{Updates: updates, Users: users, Date: nowSec}, nil
}

func (r *Router) walletGetExistingBalance(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletExistingBalance{HasBalance: true, Url: r.httpBaseURL() + "/wallet"}, nil
}

func (r *Router) walletGetNfts(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListWalletNFTs(ctx, uid)
	w, _ := r.store.EnsureWallet(ctx, uid)
	ownerAddr := ""
	if w != nil {
		ownerAddr = w.Address
	}
	items := make([]tl.WalletNftItemClass, 0, len(rows))
	for i, nft := range rows {
		col := nft.CollectionAddress
		name := nft.Name
		item := &tl.WalletNftItem{
			Address:      nft.Address,
			OwnerAddress: ownerAddr,
			Index:        strconv.Itoa(i),
		}
		if col != "" {
			item.CollectionAddress = &col
		}
		if name != "" {
			item.Name = &name
		}
		items = append(items, item)
	}
	return &tl.WalletNftItems{Items: items}, nil
}

func (r *Router) walletTonConnectCreateSession(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletTonConnectCreateSessionRequest)
	nonce := []byte(randomHex(8))
	id, err := r.store.CreateTonConnectSession(ctx, uid, in.DappClientId, in.ManifestUrl, nonce)
	if err != nil {
		id = mediaRandomSeq.Add(1)
	}
	return &tl.TonConnectSession{
		Id:           id,
		DappClientId: in.DappClientId,
		Nonce:        nonce,
		Date:         int32(time.Now().Unix()),
	}, nil
}

func (r *Router) walletTonConnectSubmitConnectResult(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	if in, ok := req.(*tl.WalletTonConnectSubmitConnectResultRequest); ok {
		if in.Error {
			_ = r.store.CloseTonConnectSession(ctx, in.SessionId)
		} else if len(in.ChallengeAnswer) > 0 {
			_ = r.store.UpdateTonConnectClientID(ctx, in.SessionId, fmt.Sprintf("%x", in.ChallengeAnswer))
		}
	}
	return tl.FromBool(true), nil
}

func (r *Router) walletTonConnectRegisterKey(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletTonConnectChallenge{
		Challenge: []byte(randomHex(16)),
		EventId:   mediaRandomSeq.Add(1),
	}, nil
}

func (r *Router) walletTonConnectGetPending(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListTonConnectSessions(ctx, uid)
	for _, s := range rows {
		if !s.Closed {
			return &tl.WalletTonConnectPending{
				Session: &tl.TonConnectSession{
					Pending:      true,
					Id:           s.ID,
					DappClientId: s.DappClientID,
					Nonce:        s.Nonce,
					Date:         int32(s.Date.Unix()),
				},
			}, nil
		}
	}
	return &tl.WalletTonConnectPending{}, nil
}

func (r *Router) walletTonConnectNextEventId(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.WalletTonConnectNextEventIdRequest)
	seq, _ := r.store.NextTonConnectEventID(ctx, in.SessionId)
	return &tl.TonConnectNextEventId{EventId: seq}, nil
}

func (r *Router) walletTonConnectCloseSession(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	in := req.(*tl.WalletTonConnectCloseSessionRequest)
	_ = r.store.CloseTonConnectSession(ctx, in.SessionId)
	return tl.FromBool(true), nil
}

func (r *Router) walletTonConnectGetSessions(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	rows, _ := r.store.ListTonConnectSessions(ctx, uid)
	out := make([]tl.TonConnectSessionClass, 0, len(rows))
	for _, s := range rows {
		var cid *string
		if s.ClientID != "" {
			c := s.ClientID
			cid = &c
		}
		out = append(out, &tl.TonConnectSession{
			Closed:       s.Closed,
			Id:           s.ID,
			DappClientId: s.DappClientID,
			ClientId:     cid,
			Nonce:        s.Nonce,
			Date:         int32(s.Date.Unix()),
		})
	}
	return &tl.WalletTonConnectSessions{Sessions: out}, nil
}

func (r *Router) walletSetCardStickers(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	if in, ok := req.(*tl.WalletSetCardStickersRequest); ok {
		b, _ := json.Marshal(in.Stickers)
		_ = r.store.SetWalletCardStickers(ctx, uid, b)
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	addr := store.FormatTONAddress(uid)
	var bal int64
	if w != nil {
		addr = w.Address
		bal = w.BalanceNano
	}
	return &tl.WalletCard{Address: addr, Balance: bal}, nil
}

func (r *Router) walletGetStakingInfo(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	staked, avail, _ := r.store.UpdateWalletStake(ctx, uid, 0)
	return &tl.WalletStakingInfo{
		Apr:           4.2,
		Staked:        staked,
		Available:     avail,
		RoundClosesAt: int32(time.Now().Unix()) + 86400,
	}, nil
}

func (r *Router) walletStake(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletStakeRequest)
	amt := in.Amount
	if in.StakeAll {
		if w, _ := r.store.EnsureWallet(ctx, uid); w != nil && w.BalanceNano > 0 {
			amt = w.BalanceNano
		}
	}
	if amt <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	}
	if _, _, err := r.store.UpdateWalletStake(ctx, uid, amt); err != nil {
		return nil, walletErrToRPC(err)
	}
	return &tl.WalletStakingPrepared{
		Destination: store.FormatTONAddressBounceable("margelet-staking-pool"),
		Value:       amt,
		Body:        []byte{},
	}, nil
}

func (r *Router) walletUnstake(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletUnstakeRequest)
	amt := in.Amount
	if in.WithdrawAll {
		staked, _, _ := r.store.UpdateWalletStake(ctx, uid, 0)
		amt = staked
	}
	if amt <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	}
	if _, _, err := r.store.UpdateWalletStake(ctx, uid, -amt); err != nil {
		return nil, walletErrToRPC(err)
	}
	return &tl.WalletStakingPrepared{
		Destination: store.FormatTONAddressBounceable("margelet-staking-pool"),
		Value:       amt,
		Body:        []byte{},
	}, nil
}

func extractToncenterAddresses(q url.Values, body map[string]any) []string {
	var raw []string
	for _, key := range []string{"address", "account"} {
		for _, v := range q[key] {
			for _, part := range strings.Split(v, ",") {
				if p := strings.TrimSpace(part); p != "" {
					raw = append(raw, p)
				}
			}
		}
	}
	if body != nil {
		if v, ok := body["address"].(string); ok && strings.TrimSpace(v) != "" {
			raw = append(raw, strings.TrimSpace(v))
		}
		if arr, ok := body["addresses"].([]any); ok {
			for _, item := range arr {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					raw = append(raw, strings.TrimSpace(s))
				}
			}
		}
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, a := range raw {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	return out
}

func upperRawTONAddress(addr string) string {
	raw, _, ok := store.NormalizeTONAddress(addr)
	if !ok || raw == "" {
		return "0:" + strings.Repeat("0", 64)
	}
	if idx := strings.IndexByte(raw, ':'); idx >= 0 {
		return raw[:idx+1] + strings.ToUpper(raw[idx+1:])
	}
	return strings.ToUpper(raw)
}

func walletAccountCodeData(w *store.WalletRow) (codeB64, dataB64, codeHashB64, dataHashB64 string) {
	if w == nil || w.UserID == 0 {
		return "", "", "", ""
	}
	codeB64 = store.WalletTrampolineCodeB64
	codeHashB64 = store.WalletTrampolineCodeHashB64()
	if len(w.PublicKey) == ed25519.PublicKeySize {
		if dboc, dhash, err := store.BuildWalletRev00DataBOC(uint32(max(0, int(w.Seqno))), w.PublicKey); err == nil {
			dataB64 = dboc
			dataHashB64 = dhash
		}
	}
	return codeB64, dataB64, codeHashB64, dataHashB64
}

func buildRunGetMethodStack(fnName string, w *store.WalletRow) []any {
	seqno := int32(0)
	var pub []byte
	if w != nil {
		seqno = w.Seqno
		pub = w.PublicKey
	}
	seqHex := fmt.Sprintf("0x%x", seqno)
	subwalletHex := fmt.Sprintf("0x%x", store.WalletSubwalletIDDefault)
	pubHex := "0x0"
	if len(pub) > 0 {
		pubHex = "0x" + new(big.Int).SetBytes(pub).Text(16)
	}
	switch strings.ToLower(strings.TrimSpace(fnName)) {
	case "get_public_key":
		return []any{[]any{"num", pubHex}}
	case "get_subwallet_id":
		return []any{[]any{"num", subwalletHex}}
	case "get_wallet_data":
		return []any{
			[]any{"num", seqHex},
			[]any{"num", subwalletHex},
			[]any{"num", pubHex},
		}
	default:
		return []any{[]any{"num", seqHex}}
	}
}

func addToAddressBook(book map[string]any, uqAddr string) {
	if uqAddr == "" {
		return
	}
	raw, uq, ok := store.NormalizeTONAddress(uqAddr)
	if !ok {
		book[uqAddr] = map[string]any{"user_friendly": uqAddr}
		return
	}
	entry := map[string]any{"user_friendly": uq}
	book[raw] = entry
	book[upperRawTONAddress(raw)] = entry
	book[uq] = entry
}

func (r *Router) toncenterPerformApiRequest(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ToncenterPerformApiRequestRequest)
	ep := strings.ToLower(strings.TrimSpace(in.Endpoint))
	qStr := ""
	if in.Query != nil {
		qStr = strings.TrimPrefix(*in.Query, "?")
	}
	r.logger.Printf("[WALLET] toncenter ep=%q query=%q uid=%d", ep, qStr, uid)
	q, _ := url.ParseQuery(qStr)

	var payloadMap map[string]any
	if in.Payload != nil && strings.TrimSpace(*in.Payload) != "" {
		_ = json.Unmarshal([]byte(*in.Payload), &payloadMap)
	}

	callerW, _ := r.store.EnsureWallet(ctx, uid)
	reqAddrs := extractToncenterAddresses(q, payloadMap)

	// Resolve queried wallet states independently from caller's own wallet.
	var resolvedWallets []*store.WalletRow
	if len(reqAddrs) == 0 {
		if callerW != nil {
			resolvedWallets = []*store.WalletRow{callerW}
		}
	} else {
		for _, a := range reqAddrs {
			if w, err := r.store.GetWalletByAddress(ctx, a); err == nil && w != nil {
				resolvedWallets = append(resolvedWallets, w)
			} else {
				_, uq, ok := store.NormalizeTONAddress(a)
				disp := a
				if ok && uq != "" {
					disp = uq
				}
				resolvedWallets = append(resolvedWallets, &store.WalletRow{
					UserID:      0,
					Address:     disp,
					BalanceNano: 0,
					Seqno:       0,
				})
			}
		}
	}

	primaryW := callerW
	if len(resolvedWallets) > 0 {
		primaryW = resolvedWallets[0]
	}
	addr := ""
	bal := int64(0)
	seqno := int32(0)
	status := "uninit"
	if primaryW != nil {
		addr = primaryW.Address
		bal = primaryW.BalanceNano
		seqno = primaryW.Seqno
		if primaryW.UserID != 0 {
			status = "active"
		}
	}
	balStr := strconv.FormatInt(bal, 10)
	now := time.Now().Unix()

	var resp any
	switch {
	case strings.Contains(ep, "walletstates"):
		ws := make([]map[string]any, 0, len(resolvedWallets))
		book := map[string]any{}
		for _, rw := range resolvedWallets {
			st := "uninit"
			if rw.UserID != 0 {
				st = "active"
			}
			_, _, codeHashB64, dataHashB64 := walletAccountCodeData(rw)
			addToAddressBook(book, rw.Address)
			ws = append(ws, map[string]any{
				"address":               upperRawTONAddress(rw.Address),
				"is_wallet":             rw.UserID != 0,
				"balance":               strconv.FormatInt(rw.BalanceNano, 10),
				"status":                st,
				"wallet_type":           "wallet",
				"seqno":                 rw.Seqno,
				"wallet_id":             int64(store.WalletSubwalletIDDefault),
				"code_hash":             codeHashB64,
				"data_hash":             dataHashB64,
				"last_transaction_lt":   strconv.FormatInt(now, 10),
				"last_transaction_hash": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			})
		}
		resp = map[string]any{"wallets": ws, "address_book": book, "metadata": map[string]any{}}
	case strings.Contains(ep, "accountstates"):
		accts := make([]map[string]any, 0, len(resolvedWallets))
		book := map[string]any{}
		for _, rw := range resolvedWallets {
			st := "uninit"
			if rw.UserID != 0 {
				st = "active"
			}
			codeB64, dataB64, codeHashB64, dataHashB64 := walletAccountCodeData(rw)
			addToAddressBook(book, rw.Address)
			accts = append(accts, map[string]any{
				"address":               upperRawTONAddress(rw.Address),
				"account_state_hash":    "0000000000000000000000000000000000000000000000000000000000000000",
				"balance":               strconv.FormatInt(rw.BalanceNano, 10),
				"status":                st,
				"code_hash":             codeHashB64,
				"data_hash":             dataHashB64,
				"code_boc":              codeB64,
				"data_boc":              dataB64,
				"last_transaction_lt":   strconv.FormatInt(now, 10),
				"last_transaction_hash": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			})
		}
		resp = map[string]any{"accounts": accts, "address_book": book, "metadata": map[string]any{}}
	case strings.Contains(ep, "walletinformation"):
		resp = map[string]any{
			"ok": true,
			"result": map[string]any{
				"wallet":              primaryW != nil && primaryW.UserID != 0,
				"balance":             balStr,
				"account_state":       status,
				"wallet_type":         "wallet",
				"seqno":               seqno,
				"wallet_id":           int64(store.WalletSubwalletIDDefault),
				"last_transaction_id": map[string]any{"lt": strconv.FormatInt(now, 10), "hash": "0000000000000000000000000000000000000000000000000000000000000000"},
			},
		}
	case strings.Contains(ep, "getaddressinformation"):
		v2State := "uninitialized"
		if status == "active" {
			v2State = "active"
		}
		codeB64, dataB64, codeHashB64, dataHashB64 := walletAccountCodeData(primaryW)
		resp = map[string]any{
			"ok": true,
			"result": map[string]any{
				"@type":       "raw.fullAccountState",
				"balance":     balStr,
				"state":       v2State,
				"code":        codeB64,
				"data":        dataB64,
				"code_hash":   codeHashB64,
				"data_hash":   dataHashB64,
				"frozen_hash": "",
				"sync_utime":  now,
				"last_transaction_id": map[string]any{
					"@type": "internal.transactionId",
					"lt":    strconv.FormatInt(now, 10),
					"hash":  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
				},
			},
		}
	case strings.Contains(ep, "emulatetrace"):
		txHash := base64.StdEncoding.EncodeToString([]byte(randomHex(16)))
		inMsgBodyHash := txHash
		var parsedDestUQ string
		var parsedAmt int64
		if bocStr, ok := payloadMap["boc"].(string); ok && strings.TrimSpace(bocStr) != "" {
			if b, berr := base64.StdEncoding.DecodeString(strings.TrimSpace(bocStr)); berr == nil && len(b) > 0 {
				sum := sha256.Sum256(b)
				txHash = base64.StdEncoding.EncodeToString(sum[:])
				if bh, okBH := store.ComputeTONMessageBodyHashB64(b); okBH && bh != "" {
					inMsgBodyHash = bh
				}
				if dq, amt, _, found := store.ParseTONTransferBOC(b); found {
					parsedDestUQ = dq
					parsedAmt = amt
				}
			}
		}
		rawUpper := upperRawTONAddress(addr)
		_, _, codeHashB64, dataHashB64 := walletAccountCodeData(primaryW)
		book := map[string]any{}
		if addr != "" {
			_, uq, ok := store.NormalizeTONAddress(addr)
			if !ok {
				uq = addr
			}
			book[rawUpper] = map[string]any{"user_friendly": uq}
		}
		inMsgObj := map[string]any{
			"hash":          inMsgBodyHash,
			"source":        nil,
			"destination":   rawUpper,
			"value":         nil,
			"fwd_fee":       nil,
			"ihr_fee":       nil,
			"created_lt":    nil,
			"created_at":    strconv.FormatInt(now, 10),
			"opcode":        "0xfbba99c8",
			"ihr_disabled":  nil,
			"bounce":        nil,
			"bounced":       nil,
			"import_fee":    "0",
			"message_content": map[string]any{"hash": inMsgBodyHash, "body": "", "decoded": nil},
		}
		outMsgs := []any{}
		afterBal := bal
		if parsedDestUQ != "" && parsedAmt > 0 {
			destUpper := upperRawTONAddress(parsedDestUQ)
			book[destUpper] = map[string]any{"user_friendly": parsedDestUQ}
			if afterBal >= parsedAmt {
				afterBal -= parsedAmt
			}
			outHashSum := sha256.Sum256([]byte(txHash + ":" + destUpper))
			outMsgs = append(outMsgs, map[string]any{
				"hash":        base64.StdEncoding.EncodeToString(outHashSum[:]),
				"source":      rawUpper,
				"destination": destUpper,
				"value":       strconv.FormatInt(parsedAmt, 10),
				"fwd_fee":     "200000",
				"ihr_fee":     "0",
				"created_lt":  strconv.FormatInt(now+1, 10),
				"opcode":      "0x00000000",
				"bounced":     false,
				"bounce":      true,
			})
		}
		zeroB64 := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		resp = map[string]any{
			"mc_block_seqno":     42000000,
			"transactions_order": []any{txHash},
			"trace": map[string]any{
				"tx_hash":  txHash,
				"in_msg":   inMsgObj,
				"children": []any{},
			},
			"transactions": map[string]any{
				txHash: map[string]any{
					"account":       rawUpper,
					"hash":          txHash,
					"lt":            strconv.FormatInt(now, 10),
					"now":           now,
					"total_fees":    "5000000",
					"orig_status":   status,
					"end_status":    status,
					"prev_trans_hash": zeroB64,
					"prev_trans_lt":   strconv.FormatInt(now-1, 10),
					"in_msg":        inMsgObj,
					"out_msgs":      outMsgs,
					"account_state_before": map[string]any{
						"hash":           zeroB64,
						"balance":        balStr,
						"account_status": status,
						"frozen_hash":    nil,
						"code_hash":      codeHashB64,
						"data_hash":      dataHashB64,
					},
					"account_state_after": map[string]any{
						"hash":           zeroB64,
						"balance":        strconv.FormatInt(afterBal, 10),
						"account_status": status,
						"frozen_hash":    nil,
						"code_hash":      codeHashB64,
						"data_hash":      dataHashB64,
					},
					"description": map[string]any{
						"type":         "ord",
						"aborted":      false,
						"destroyed":    false,
						"credit_first": true,
						"storage_ph": map[string]any{
							"storage_fees_collected": "1000",
							"status_change":          "unchanged",
						},
						"compute_ph": map[string]any{
							"skipped":          false,
							"success":          true,
							"msg_state_used":   false,
							"account_activated": false,
							"gas_fees":         "2500000",
							"gas_used":         "2500",
							"gas_limit":        "100000",
							"gas_credit":       "10000",
							"mode":             0,
							"exit_code":        0,
							"vm_steps":         32,
						},
						"action": map[string]any{
							"success":          true,
							"valid":            true,
							"no_funds":         false,
							"status_change":    "unchanged",
							"total_fwd_fees":   "200000",
							"total_action_fees": "100000",
							"result_code":      0,
							"tot_actions":      len(outMsgs),
							"spec_actions":     0,
							"skipped_actions":  0,
							"msgs_created":     len(outMsgs),
						},
					},
				},
			},
			"address_book":  book,
			"actions":       []any{},
			"is_incomplete": false,
		}
	case strings.Contains(ep, "jsonrpc"):
		method, _ := payloadMap["method"].(string)
		params, _ := payloadMap["params"].(map[string]any)
		rpcID, hasID := payloadMap["id"]
		if !hasID {
			rpcID = 1
		}
		targetW := primaryW
		if params != nil {
			if pAddr, ok := params["address"].(string); ok && strings.TrimSpace(pAddr) != "" {
				if tw, terr := r.store.GetWalletByAddress(ctx, pAddr); terr == nil && tw != nil {
					targetW = tw
				}
			}
		}
		tBalStr := balStr
		tState := "uninitialized"
		if targetW != nil {
			tBalStr = strconv.FormatInt(targetW.BalanceNano, 10)
			if targetW.UserID != 0 {
				tState = "active"
			}
		}
		switch strings.ToLower(strings.TrimSpace(method)) {
		case "rungetmethod":
			fnName, _ := params["method"].(string)
			resp = map[string]any{
				"ok":      true,
				"id":      rpcID,
				"jsonrpc": "2.0",
				"result": map[string]any{
					"@type":     "smc.runResult",
					"gas_used":  1000,
					"exit_code": 0,
					"stack":     buildRunGetMethodStack(fnName, targetW),
				},
			}
		case "sendboc", "sendbocreturnhash":
			bocStr := ""
			if params != nil {
				bocStr, _ = params["boc"].(string)
			}
			if bocStr == "" {
				bocStr, _ = payloadMap["boc"].(string)
			}
			_, hashB64, serr := r.execToncenterSendBOC(ctx, uid, bocStr)
			if serr != nil {
				return nil, serr
			}
			resp = map[string]any{
				"ok":      true,
				"id":      rpcID,
				"jsonrpc": "2.0",
				"result": map[string]any{
					"@type": "ok",
					"hash":  hashB64,
				},
			}
		case "estimatefee":
			resp = map[string]any{
				"ok":      true,
				"id":      rpcID,
				"jsonrpc": "2.0",
				"result": map[string]any{
					"@type": "query.fees",
					"source_fees": map[string]any{
						"@type":       "fees",
						"in_fwd_fee":  1000000,
						"storage_fee": 500000,
						"gas_fee":     2500000,
						"fwd_fee":     1000000,
					},
					"destination_fees": []any{},
				},
			}
		case "getaddressinformation":
			codeB64, dataB64, codeHashB64, dataHashB64 := walletAccountCodeData(targetW)
			resp = map[string]any{
				"ok":      true,
				"id":      rpcID,
				"jsonrpc": "2.0",
				"result": map[string]any{
					"@type":       "raw.fullAccountState",
					"balance":     tBalStr,
					"state":       tState,
					"code":        codeB64,
					"data":        dataB64,
					"code_hash":   codeHashB64,
					"data_hash":   dataHashB64,
					"frozen_hash": "",
					"sync_utime":  now,
					"last_transaction_id": map[string]any{
						"@type": "internal.transactionId",
						"lt":    strconv.FormatInt(now, 10),
						"hash":  "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
					},
				},
			}
		default:
			resp = map[string]any{
				"ok":      true,
				"id":      rpcID,
				"jsonrpc": "2.0",
				"result": map[string]any{
					"balance": tBalStr,
					"state":   tState,
				},
			}
		}
	case strings.Contains(ep, "pendingtransactions"):
		resp = map[string]any{"transactions": []any{}, "address_book": map[string]any{}}
	case strings.Contains(ep, "transactions"):
		var rows []store.WalletTxRow
		if h := strings.TrimSpace(q.Get("hash")); h != "" {
			rows, _ = r.store.ListWalletTransactionsByMsgHash(ctx, []string{h})
		} else if primaryW != nil && primaryW.UserID != 0 {
			limit := 50
			if l, err := strconv.Atoi(q.Get("limit")); err == nil && l > 0 && l <= 100 {
				limit = l
			}
			rows, _ = r.store.ListWalletTransactions(ctx, primaryW.UserID, limit)
		}
		book := map[string]any{}
		txs := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			fromAddr := row.FromAddress
			if fromAddr == "" {
				fromAddr = addr
			}
			toAddr := row.ToAddress
			if toAddr == "" {
				toAddr = addr
			}
			addToAddressBook(book, fromAddr)
			addToAddressBook(book, toAddr)
			msgHash := row.MsgHash
			if len(msgHash) != 64 {
				sum := sha256.Sum256([]byte(row.ID))
				msgHash = hex.EncodeToString(sum[:])
			}
			ltStr := strconv.FormatInt(row.LT, 10)
			if row.LT == 0 {
				ltStr = strconv.FormatInt(row.Date.Unix(), 10)
			}
			valStr := strconv.FormatInt(abs64(row.AmountNano), 10)
			msgObj := map[string]any{
				"hash":        msgHash,
				"value":       valStr,
				"source":      fromAddr,
				"destination": toAddr,
			}
			var inMsg any
			outMsgs := []any{}
			if row.Incoming || row.AmountNano > 0 {
				inMsg = msgObj
			} else {
				inMsg = map[string]any{"hash": msgHash, "value": "0", "source": "", "destination": addr}
				outMsgs = append(outMsgs, msgObj)
			}
			txs = append(txs, map[string]any{
				"account":     addr,
				"hash":        msgHash,
				"lt":          ltStr,
				"now":         row.Date.Unix(),
				"total_fees":  strconv.FormatInt(row.FeeNano, 10),
				"description": map[string]any{"aborted": false, "destroyed": false},
				"in_msg":      inMsg,
				"out_msgs":    outMsgs,
			})
		}
		resp = map[string]any{"transactions": txs, "address_book": book}
	case strings.Contains(ep, "estimatefee"):
		srcFees := map[string]any{
			"in_fwd_fee":  100000,
			"storage_fee": 1000,
			"gas_fee":     500000,
			"fwd_fee":     200000,
		}
		resp = map[string]any{
			"ok":               true,
			"source_fees":      srcFees,
			"destination_fees": []any{},
			"extra_currencies": map[string]any{},
			"result": map[string]any{
				"source_fees":      srcFees,
				"destination_fees": []any{},
				"extra_currencies": map[string]any{},
			},
		}
	case strings.Contains(ep, "rungetmethod"):
		fnName, _ := payloadMap["method"].(string)
		if strings.TrimSpace(fnName) == "" {
			fnName, _ = payloadMap["method_name"].(string)
		}
		if strings.TrimSpace(fnName) == "" {
			fnName = q.Get("method")
		}
		stack := buildRunGetMethodStack(fnName, primaryW)
		resp = map[string]any{
			"ok":        true,
			"gas_used":  1000,
			"exit_code": 0,
			"stack":     stack,
			"result": map[string]any{
				"@type":     "smc.runResult",
				"gas_used":  1000,
				"exit_code": 0,
				"stack":     stack,
			},
		}
	case strings.Contains(ep, "nft/items"):
		resp = map[string]any{"nft_items": []any{}, "address_book": map[string]any{}}
	case strings.Contains(ep, "jetton/wallets"):
		resp = map[string]any{"jetton_wallets": []any{}, "address_book": map[string]any{}}
	case strings.Contains(ep, "events"):
		resp = map[string]any{"events": []any{}, "address_book": map[string]any{}}
	case strings.Contains(ep, "traces"):
		resp = map[string]any{"traces": []any{}, "address_book": map[string]any{}}
	case strings.Contains(ep, "masterchaininfo"):
		zeroHash := "0000000000000000000000000000000000000000000000000000000000000000"
		blk := map[string]any{
			"workchain": -1,
			"shard":     "-9223372036854775808",
			"seqno":     now,
			"root_hash": zeroHash,
			"file_hash": zeroHash,
		}
		resp = map[string]any{
			"last":       blk,
			"init":       blk,
			"sync_utime": now,
		}
	case strings.Contains(ep, "message") || strings.Contains(ep, "sendboc"):
		bocStr, _ := payloadMap["boc"].(string)
		hashHex, hashB64, serr := r.execToncenterSendBOC(ctx, uid, bocStr)
		if serr != nil {
			return nil, serr
		}
		resp = map[string]any{
			"message_hash":      hashB64,
			"message_hash_norm": hashHex,
		}
	default:
		resp = map[string]any{
			"ok":      true,
			"result":  map[string]any{"balance": balStr, "address": addr, "status": status},
			"balance": balStr,
			"address": addr,
		}
	}
	b, _ := json.Marshal(resp)
	return &tl.ToncenterApiResponse{Response: &tl.DataJSON{Data: string(b)}}, nil
}

func (r *Router) execToncenterSendBOC(ctx context.Context, uid int64, bocStr string) (hashHex string, hashB64 string, err error) {
	var bocBytes []byte
	if strings.TrimSpace(bocStr) != "" {
		if b, berr := base64.StdEncoding.DecodeString(strings.TrimSpace(bocStr)); berr == nil {
			bocBytes = b
		}
	}
	if len(bocBytes) > 0 {
		sum := sha256.Sum256(bocBytes)
		hashHex = hex.EncodeToString(sum[:])
		hashB64 = base64.StdEncoding.EncodeToString(sum[:])
		if destUQ, amt, mh, ok := store.ParseTONTransferBOC(bocBytes); ok && destUQ != "" && amt > 0 {
			if _, txErr := r.store.TransferWalletByAddress(ctx, uid, destUQ, amt, 5000000, "toncenter", mh); txErr != nil {
				return "", "", walletErrToRPC(txErr)
			}
		}
	} else {
		hashHex = randomHex(32)
		rawH, _ := hex.DecodeString(hashHex)
		hashB64 = base64.StdEncoding.EncodeToString(rawH)
	}
	return hashHex, hashB64, nil
}

func (r *Router) toncenterGetStreamingUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	wsURL := strings.Replace(r.httpBaseURL(), "http://", "ws://", 1) + "/toncenter/ws"
	return &tl.ToncenterStreamingUrl{
		Url:     wsURL,
		Expires: int32(time.Now().Unix()) + 3600,
	}, nil
}

func (r *Router) fragmentGetCollectibleInfo(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.FragmentCollectibleInfo{
		PurchaseDate:   int32(time.Now().Unix()) - 86400,
		Currency:       "USD",
		Amount:         1000,
		CryptoCurrency: "TON",
		CryptoAmount:   2000000000,
		Url:            "https://fragment.com",
	}, nil
}
