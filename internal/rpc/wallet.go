package rpc

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"time"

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

func (r *Router) walletGetUserAddresses(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.WalletUserAddresses{}, nil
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

func (r *Router) toncenterPerformApiRequest(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	b, _ := json.Marshal(map[string]any{"ok": true, "result": map[string]any{}})
	return &tl.ToncenterApiResponse{Response: &tl.DataJSON{Data: string(b)}}, nil
}

func (r *Router) toncenterGetStreamingUrl(_ context.Context, sc *session.SessionContext, _ tl.Function) (tl.Object, error) {
	if _, err := requireAuth(sc); err != nil {
		return nil, err
	}
	return &tl.ToncenterStreamingUrl{
		Url:     "ws://127.0.0.1:8080/toncenter/ws",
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
