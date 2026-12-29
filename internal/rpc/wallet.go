package rpc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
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
	r.register(&tl.WalletReplaceWalletRequest{}, r.walletGetState)
	r.register(&tl.WalletDisableBackupRequest{}, r.walletSetBackup(false))
	r.register(&tl.WalletGetBackupHolderDcsRequest{}, r.walletGetBackupHolderDcs)
	r.register(&tl.WalletEnableBackupRequest{}, r.walletSetBackup(true))
	r.register(&tl.WalletGetProofChallengeRequest{}, r.walletGetProofChallenge)
	r.register(&tl.WalletSendTransferRequest{}, r.walletSendTransfer)
	r.register(&tl.WalletGetGaslessInfoRequest{}, r.walletEmptyUpdates)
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
	return &tl.WalletState{
		BackupEnabled:   w.BackupEnabled,
		CanExportPhrase: true,
		CanEnableBackup: !w.BackupEnabled,
		Address:         w.Address,
		PublicKey:       w.PublicKey,
		Balance:         w.BalanceNano,
	}, nil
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

func (r *Router) walletExportSecretPhrase(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletSecretPhraseParts{
		Token: randomHex(16),
		Dcs:   []int32{int32(r.cfg.DCID)},
	}, nil
}

func (r *Router) walletFetchEncryptedSecretPhrasePart(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletEncryptedSecretPhrasePart{Data: []byte("margelet-seed-part")}, nil
}

func (r *Router) walletGetBackupHolderDcs(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.VectorObject[tl.WalletHolderDcClass]{}, nil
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
		return &tl.WalletState{
			BackupEnabled:   w.BackupEnabled,
			CanExportPhrase: true,
			CanEnableBackup: !w.BackupEnabled,
			Address:         w.Address,
			PublicKey:       w.PublicKey,
			Balance:         w.BalanceNano,
		}, nil
	}
}

func (r *Router) walletSendTransfer(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.WalletSendTransferRequest)
	targetID, _ := resolveInputUserID(sc, in.UserId)

	destUQ, amount, msgHash, parsed := store.ParseTONTransferBOC(in.DataNormal)
	if !parsed && len(in.DataNormal) == 8 {
		amount = int64(binary.BigEndian.Uint64(in.DataNormal))
	}
	if amount <= 0 {
		return nil, &session.RPCError{Code: 400, Message: "AMOUNT_INVALID"}
	}

	const defaultFee int64 = 5000000
	var txErr error
	switch {
	case targetID != 0:
		_, txErr = r.store.TransferWalletFunds(ctx, uid, targetID, amount, defaultFee, "transfer", msgHash)
	case destUQ != "":
		_, txErr = r.store.TransferWalletByAddress(ctx, uid, destUQ, amount, defaultFee, "transfer", msgHash)
	default:
		return nil, &session.RPCError{Code: 400, Message: "PEER_ID_INVALID"}
	}
	if txErr != nil {
		return nil, walletErrToRPC(txErr)
	}
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) walletGetExistingBalance(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletExistingBalance{HasBalance: true, Url: r.httpBaseURL() + "/wallet"}, nil
}

func (r *Router) walletGetNfts(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletNftItems{}, nil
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
			addToAddressBook(book, rw.Address)
			ws = append(ws, map[string]any{
				"address":             rw.Address,
				"balance":             strconv.FormatInt(rw.BalanceNano, 10),
				"status":              st,
				"wallet_type":         "wallet v4 r2",
				"seqno":               rw.Seqno,
				"wallet_id":           698983191,
				"last_transaction_lt": strconv.FormatInt(now, 10),
			})
		}
		resp = map[string]any{"wallets": ws, "address_book": book}
	case strings.Contains(ep, "accountstates"):
		accts := make([]map[string]any, 0, len(resolvedWallets))
		book := map[string]any{}
		for _, rw := range resolvedWallets {
			st := "uninit"
			if rw.UserID != 0 {
				st = "active"
			}
			addToAddressBook(book, rw.Address)
			accts = append(accts, map[string]any{
				"address":             rw.Address,
				"account_state_hash":  "0000000000000000000000000000000000000000000000000000000000000000",
				"balance":             strconv.FormatInt(rw.BalanceNano, 10),
				"status":              st,
				"last_transaction_lt": strconv.FormatInt(now, 10),
			})
		}
		resp = map[string]any{"accounts": accts, "address_book": book}
	case strings.Contains(ep, "walletinformation"):
		resp = map[string]any{
			"ok": true,
			"result": map[string]any{
				"wallet":              primaryW != nil && primaryW.UserID != 0,
				"balance":             balStr,
				"account_state":       status,
				"wallet_type":         "wallet v4 r2",
				"seqno":               seqno,
				"wallet_id":           698983191,
				"last_transaction_id": map[string]any{"lt": strconv.FormatInt(now, 10), "hash": "0000000000000000000000000000000000000000000000000000000000000000"},
			},
		}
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
		seqHex := fmt.Sprintf("0x%x", seqno)
		resp = map[string]any{
			"ok":        true,
			"exit_code": 0,
			"stack":     []any{[]any{"num", seqHex}},
			"result": map[string]any{
				"exit_code": 0,
				"stack":     []any{[]any{"num", seqHex}},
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
		var bocBytes []byte
		if bocStr, ok := payloadMap["boc"].(string); ok && strings.TrimSpace(bocStr) != "" {
			if b, berr := base64.StdEncoding.DecodeString(strings.TrimSpace(bocStr)); berr == nil {
				bocBytes = b
			}
		}
		var hashHex string
		var hashB64 string
		if len(bocBytes) > 0 {
			sum := sha256.Sum256(bocBytes)
			hashHex = hex.EncodeToString(sum[:])
			hashB64 = base64.StdEncoding.EncodeToString(sum[:])
			if destUQ, amt, mh, ok := store.ParseTONTransferBOC(bocBytes); ok && destUQ != "" && amt > 0 {
				if _, txErr := r.store.TransferWalletByAddress(ctx, uid, destUQ, amt, 5000000, "toncenter", mh); txErr != nil {
					return nil, walletErrToRPC(txErr)
				}
			}
		} else {
			hashHex = randomHex(32)
			rawH, _ := hex.DecodeString(hashHex)
			hashB64 = base64.StdEncoding.EncodeToString(rawH)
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
