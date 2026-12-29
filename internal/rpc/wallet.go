package rpc

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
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
	r.register(&tl.WalletTonConnectSubmitConnectResultRequest{}, r.walletBoolOK)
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

func (r *Router) walletGetTransactions(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	var bal int64
	if w != nil {
		bal = w.BalanceNano
	}
	rows, _ := r.store.ListWalletTransactions(ctx, uid, 50)
	txs := make([]tl.WalletTransactionClass, 0, len(rows))
	for _, row := range rows {
		txs = append(txs, &tl.WalletTransaction{
			Id:     row.ID,
			Amount: row.AmountNano,
			Fee:    5000000,
			Date:   int32(row.Date.Unix()),
		})
	}
	return &tl.WalletTransactions{
		Balance:      bal,
		Transactions: txs,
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
	if targetID == 0 {
		targetID = uid
	}
	amount := int64(1000000000)
	if len(in.DataNormal) == 8 {
		v := int64(binary.BigEndian.Uint64(in.DataNormal))
		if v > 0 {
			amount = v
		}
	}
	_, _ = r.store.TransferWalletFunds(ctx, uid, targetID, amount, "transfer")
	return &tl.Updates{Date: int32(time.Now().Unix())}, nil
}

func (r *Router) walletGetExistingBalance(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletExistingBalance{HasBalance: true, Url: "http://127.0.0.1:8080/wallet"}, nil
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
	return &tl.WalletTonConnectPending{
		Session: &tl.TonConnectSession{
			Id:    1,
			Nonce: []byte("nonce"),
			Date:  int32(time.Now().Unix()),
		},
	}, nil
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

func (r *Router) walletSetCardStickers(ctx context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	addr := "UQ_local"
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
		amt = 1000000000
	}
	_, _, _ = r.store.UpdateWalletStake(ctx, uid, amt)
	w, _ := r.store.EnsureWallet(ctx, uid)
	dest := "UQ_pool"
	if w != nil {
		dest = w.Address
	}
	return &tl.WalletStakingPrepared{Destination: dest, Value: amt, Body: []byte{}}, nil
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
	if amt > 0 {
		_, _, _ = r.store.UpdateWalletStake(ctx, uid, -amt)
	}
	w, _ := r.store.EnsureWallet(ctx, uid)
	dest := "UQ_pool"
	if w != nil {
		dest = w.Address
	}
	return &tl.WalletStakingPrepared{Destination: dest, Value: amt, Body: []byte{}}, nil
}

func (r *Router) toncenterPerformApiRequest(ctx context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	uid, err := requireAuth(sc)
	if err != nil {
		return nil, err
	}
	in := req.(*tl.ToncenterPerformApiRequestRequest)
	ep := strings.ToLower(strings.TrimSpace(in.Endpoint))
	w, _ := r.store.EnsureWallet(ctx, uid)
	addr := ""
	bal := int64(0)
	if w != nil {
		addr = w.Address
		bal = w.BalanceNano
	}
	balStr := strconv.FormatInt(bal, 10)
	now := time.Now().Unix()

	var resp any
	switch {
	case strings.Contains(ep, "walletstates"):
		resp = map[string]any{
			"wallets": []map[string]any{{
				"address":           addr,
				"balance":           balStr,
				"status":            "active",
				"wallet_type":       "wallet v4 r2",
				"seqno":             1,
				"wallet_id":         698983191,
				"last_transaction_lt": strconv.FormatInt(now, 10),
			}},
		}
	case strings.Contains(ep, "accountstates"):
		resp = map[string]any{
			"accounts": []map[string]any{{
				"address":             addr,
				"account_state_hash":  "0000000000000000000000000000000000000000000000000000000000000000",
				"balance":             balStr,
				"status":              "active",
				"last_transaction_lt": strconv.FormatInt(now, 10),
			}},
		}
	case strings.Contains(ep, "walletinformation"):
		resp = map[string]any{
			"ok": true,
			"result": map[string]any{
				"wallet":              true,
				"balance":             balStr,
				"account_state":       "active",
				"wallet_type":         "wallet v4 r2",
				"seqno":               1,
				"wallet_id":           698983191,
				"last_transaction_id": map[string]any{"lt": strconv.FormatInt(now, 10), "hash": "0000000000000000000000000000000000000000000000000000000000000000"},
			},
		}
	case strings.Contains(ep, "transactions"):
		rows, _ := r.store.ListWalletTransactions(ctx, uid, 50)
		txs := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			txs = append(txs, map[string]any{
				"account":    addr,
				"hash":       fmt.Sprintf("%064x", row.ID),
				"lt":         strconv.FormatInt(row.Date.Unix(), 10),
				"now":        row.Date.Unix(),
				"total_fees": "5000000",
				"in_msg": map[string]any{
					"value":       strconv.FormatInt(row.AmountNano, 10),
					"source":      addr,
					"destination": addr,
				},
				"out_msgs": []any{},
			})
		}
		resp = map[string]any{"transactions": txs, "address_book": map[string]any{}}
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
		resp = map[string]any{
			"ok":        true,
			"exit_code": 0,
			"stack":     []any{[]any{"num", "0x1"}},
			"result": map[string]any{
				"exit_code": 0,
				"stack":     []any{[]any{"num", "0x1"}},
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
	case strings.Contains(ep, "message"):
		resp = map[string]any{"message_hash": randomHex(32), "message_hash_norm": randomHex(32)}
	default:
		resp = map[string]any{
			"ok":      true,
			"result":  map[string]any{"balance": balStr, "address": addr, "status": "active"},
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
	host := r.cfg.AdvertiseHost
	if host == "" {
		host = "127.0.0.1"
	}
	addr := r.cfg.BootstrapAddr
	port := "8080"
	if idx := strings.LastIndex(addr, ":"); idx >= 0 && idx+1 < len(addr) {
		port = addr[idx+1:]
	}
	return &tl.ToncenterStreamingUrl{
		Url:     fmt.Sprintf("ws://%s:%s/toncenter/ws", host, port),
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
