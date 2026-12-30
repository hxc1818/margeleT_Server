package tl

import "fmt"

// Android Layer-237 compatibility constructor IDs emitted by DrKLO/Telegram (which sets
// LAYER = 237 while keeping older constructor IDs on select methods and types).
const (
	AndroidMessagesCreateChatID              uint32 = 0x0034a818
	AndroidMessagesAddChatUserID             uint32 = 0xf24753e3
	AndroidChannelsInviteToChannelID         uint32 = 0x199f3a6c
	AndroidMessagesGetMessagesID             uint32 = 0x4222fa74
	AndroidChannelsGetMessagesID             uint32 = 0x93d7b347
	AndroidMessagesForwardMessageID          uint32 = 0x33963bf9
	AndroidMessagesGetAllChatsID             uint32 = 0x875f74be
	AndroidMessagesUploadMediaID             uint32 = 0x519bc2b1
	AndroidChannelsEditCreatorID             uint32 = 0x8f38cd1f
	AndroidMessagesReportReactionID          uint32 = 0x61422a48
	AndroidFoldersDeleteFolderID             uint32 = 0x1c295881
	AndroidHelpGetAppChangelogID             uint32 = 0x9010ef6f
	AndroidUploadGetFileHashesID             uint32 = 0xc7025931
	AndroidMessagesGetDocumentByHashID       uint32 = 0x338e2464
	AndroidMessagesGetStatsURLID             uint32 = 0x812c2ae6
	AndroidPaymentsRequestRecurringPaymentID uint32 = 0x146e958d
	AndroidInputStickerSetItemID             uint32 = 0xffa0a496
)

func init() {
	ManualConstructors[AndroidMessagesCreateChatID] = func() Object { return &AndroidMessagesCreateChatRequest{} }
	ManualConstructors[AndroidMessagesAddChatUserID] = func() Object { return &AndroidMessagesAddChatUserRequest{} }
	ManualConstructors[AndroidChannelsInviteToChannelID] = func() Object { return &AndroidChannelsInviteToChannelRequest{} }
	ManualConstructors[AndroidMessagesGetMessagesID] = func() Object { return &AndroidMessagesGetMessagesRequest{} }
	ManualConstructors[AndroidChannelsGetMessagesID] = func() Object { return &AndroidChannelsGetMessagesRequest{} }
	ManualConstructors[AndroidMessagesForwardMessageID] = func() Object { return &AndroidMessagesForwardMessageRequest{} }
	ManualConstructors[AndroidMessagesGetAllChatsID] = func() Object { return &AndroidMessagesGetAllChatsRequest{} }
	ManualConstructors[AndroidMessagesUploadMediaID] = func() Object { return &AndroidMessagesUploadMediaRequest{} }
	ManualConstructors[AndroidChannelsEditCreatorID] = func() Object { return &AndroidChannelsEditCreatorRequest{} }
	ManualConstructors[AndroidMessagesReportReactionID] = func() Object { return &AndroidMessagesReportReactionRequest{} }
	ManualConstructors[AndroidFoldersDeleteFolderID] = func() Object { return &AndroidFoldersDeleteFolderRequest{} }
	ManualConstructors[AndroidHelpGetAppChangelogID] = func() Object { return &AndroidHelpGetAppChangelogRequest{} }
	ManualConstructors[AndroidUploadGetFileHashesID] = func() Object { return &AndroidUploadGetFileHashesRequest{} }
	ManualConstructors[AndroidMessagesGetDocumentByHashID] = func() Object { return &AndroidMessagesGetDocumentByHashRequest{} }
	ManualConstructors[AndroidMessagesGetStatsURLID] = func() Object { return &AndroidMessagesGetStatsURLRequest{} }
	ManualConstructors[AndroidPaymentsRequestRecurringPaymentID] = func() Object { return &AndroidPaymentsRequestRecurringPaymentRequest{} }
	ManualConstructors[AndroidInputStickerSetItemID] = func() Object { return &AndroidInputStickerSetItem{} }
}

func encodeInputUserVector(b *Buffer, users []InputUserClass) error {
	EncodeVectorHeader(b, len(users))
	for _, u := range users {
		if err := EncodeObject(b, u); err != nil {
			return err
		}
	}
	return nil
}

func decodeInputUserVector(b *Buffer, where string) ([]InputUserClass, error) {
	n, err := DecodeVectorHeader(b)
	if err != nil {
		return nil, err
	}
	out := make([]InputUserClass, n)
	for i := 0; i < n; i++ {
		obj, err := DecodeObject(b)
		if err != nil {
			return nil, err
		}
		u, ok := obj.(InputUserClass)
		if !ok {
			return nil, fmt.Errorf("tl: %s[%d] expected InputUserClass, got %T", where, i, obj)
		}
		out[i] = u
	}
	return out, nil
}

func encodeInt32Vector(b *Buffer, vals []int32) {
	EncodeVectorHeader(b, len(vals))
	for _, v := range vals {
		b.PutInt32(v)
	}
}

func decodeInt32Vector(b *Buffer) ([]int32, error) {
	n, err := DecodeVectorHeader(b)
	if err != nil {
		return nil, err
	}
	out := make([]int32, n)
	for i := 0; i < n; i++ {
		v, err := b.Int32()
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// AndroidMessagesCreateChatRequest implements legacy Android messages.createChat#0x0034a818.
type AndroidMessagesCreateChatRequest struct {
	Users     []InputUserClass
	Title     string
	TtlPeriod *int32
}

func (*AndroidMessagesCreateChatRequest) TypeID() uint32     { return AndroidMessagesCreateChatID }
func (*AndroidMessagesCreateChatRequest) MethodName() string { return "messages.createChat" }
func (x *AndroidMessagesCreateChatRequest) Encode(b *Buffer) error {
	var flags uint32
	if x.TtlPeriod != nil {
		flags |= 1 << 0
	}
	b.PutUint32(flags)
	if err := encodeInputUserVector(b, x.Users); err != nil {
		return err
	}
	if err := b.PutString(x.Title); err != nil {
		return err
	}
	if x.TtlPeriod != nil {
		b.PutInt32(*x.TtlPeriod)
	}
	return nil
}
func (x *AndroidMessagesCreateChatRequest) Decode(b *Buffer) error {
	flags, err := b.Uint32()
	if err != nil {
		return err
	}
	if x.Users, err = decodeInputUserVector(b, "AndroidMessagesCreateChatRequest.Users"); err != nil {
		return err
	}
	if x.Title, err = b.String(); err != nil {
		return err
	}
	if flags&(1<<0) != 0 {
		v, err := b.Int32()
		if err != nil {
			return err
		}
		x.TtlPeriod = &v
	}
	return nil
}

// AndroidMessagesAddChatUserRequest implements Android messages.addChatUser#0xf24753e3.
type AndroidMessagesAddChatUserRequest struct {
	ChatId   int64
	UserId   InputUserClass
	FwdLimit int32
}

func (*AndroidMessagesAddChatUserRequest) TypeID() uint32     { return AndroidMessagesAddChatUserID }
func (*AndroidMessagesAddChatUserRequest) MethodName() string { return "messages.addChatUser" }
func (x *AndroidMessagesAddChatUserRequest) Encode(b *Buffer) error {
	b.PutInt64(x.ChatId)
	if err := EncodeObject(b, x.UserId); err != nil {
		return err
	}
	b.PutInt32(x.FwdLimit)
	return nil
}
func (x *AndroidMessagesAddChatUserRequest) Decode(b *Buffer) error {
	var err error
	if x.ChatId, err = b.Int64(); err != nil {
		return err
	}
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	u, ok := obj.(InputUserClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesAddChatUserRequest.UserId expected InputUserClass, got %T", obj)
	}
	x.UserId = u
	x.FwdLimit, err = b.Int32()
	return err
}

// AndroidChannelsInviteToChannelRequest implements Android channels.inviteToChannel#0x199f3a6c.
type AndroidChannelsInviteToChannelRequest struct {
	Channel InputChannelClass
	Users   []InputUserClass
}

func (*AndroidChannelsInviteToChannelRequest) TypeID() uint32 {
	return AndroidChannelsInviteToChannelID
}
func (*AndroidChannelsInviteToChannelRequest) MethodName() string { return "channels.inviteToChannel" }
func (x *AndroidChannelsInviteToChannelRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Channel); err != nil {
		return err
	}
	return encodeInputUserVector(b, x.Users)
}
func (x *AndroidChannelsInviteToChannelRequest) Decode(b *Buffer) error {
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	ch, ok := obj.(InputChannelClass)
	if !ok {
		return fmt.Errorf("tl: AndroidChannelsInviteToChannelRequest.Channel expected InputChannelClass, got %T", obj)
	}
	x.Channel = ch
	x.Users, err = decodeInputUserVector(b, "AndroidChannelsInviteToChannelRequest.Users")
	return err
}

// AndroidMessagesGetMessagesRequest implements Android messages.getMessages#0x4222fa74.
type AndroidMessagesGetMessagesRequest struct {
	Id []int32
}

func (*AndroidMessagesGetMessagesRequest) TypeID() uint32     { return AndroidMessagesGetMessagesID }
func (*AndroidMessagesGetMessagesRequest) MethodName() string { return "messages.getMessages" }
func (x *AndroidMessagesGetMessagesRequest) Encode(b *Buffer) error {
	encodeInt32Vector(b, x.Id)
	return nil
}
func (x *AndroidMessagesGetMessagesRequest) Decode(b *Buffer) error {
	var err error
	x.Id, err = decodeInt32Vector(b)
	return err
}

// AndroidChannelsGetMessagesRequest implements Android channels.getMessages#0x93d7b347.
type AndroidChannelsGetMessagesRequest struct {
	Channel InputChannelClass
	Id      []int32
}

func (*AndroidChannelsGetMessagesRequest) TypeID() uint32     { return AndroidChannelsGetMessagesID }
func (*AndroidChannelsGetMessagesRequest) MethodName() string { return "channels.getMessages" }
func (x *AndroidChannelsGetMessagesRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Channel); err != nil {
		return err
	}
	encodeInt32Vector(b, x.Id)
	return nil
}
func (x *AndroidChannelsGetMessagesRequest) Decode(b *Buffer) error {
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	ch, ok := obj.(InputChannelClass)
	if !ok {
		return fmt.Errorf("tl: AndroidChannelsGetMessagesRequest.Channel expected InputChannelClass, got %T", obj)
	}
	x.Channel = ch
	x.Id, err = decodeInt32Vector(b)
	return err
}

// AndroidMessagesForwardMessageRequest implements Android messages.forwardMessage#0x33963bf9.
type AndroidMessagesForwardMessageRequest struct {
	Peer     InputPeerClass
	Id       int32
	RandomId int64
}

func (*AndroidMessagesForwardMessageRequest) TypeID() uint32     { return AndroidMessagesForwardMessageID }
func (*AndroidMessagesForwardMessageRequest) MethodName() string { return "messages.forwardMessage" }
func (x *AndroidMessagesForwardMessageRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Peer); err != nil {
		return err
	}
	b.PutInt32(x.Id)
	b.PutInt64(x.RandomId)
	return nil
}
func (x *AndroidMessagesForwardMessageRequest) Decode(b *Buffer) error {
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	peer, ok := obj.(InputPeerClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesForwardMessageRequest.Peer expected InputPeerClass, got %T", obj)
	}
	x.Peer = peer
	if x.Id, err = b.Int32(); err != nil {
		return err
	}
	x.RandomId, err = b.Int64()
	return err
}

// AndroidMessagesGetAllChatsRequest implements Android messages.getAllChats#0x875f74be.
type AndroidMessagesGetAllChatsRequest struct {
	ExceptIds []int64
}

func (*AndroidMessagesGetAllChatsRequest) TypeID() uint32     { return AndroidMessagesGetAllChatsID }
func (*AndroidMessagesGetAllChatsRequest) MethodName() string { return "messages.getAllChats" }
func (x *AndroidMessagesGetAllChatsRequest) Encode(b *Buffer) error {
	EncodeVectorHeader(b, len(x.ExceptIds))
	for _, id := range x.ExceptIds {
		b.PutInt64(id)
	}
	return nil
}
func (x *AndroidMessagesGetAllChatsRequest) Decode(b *Buffer) error {
	n, err := DecodeVectorHeader(b)
	if err != nil {
		return err
	}
	x.ExceptIds = make([]int64, n)
	for i := 0; i < n; i++ {
		v, err := b.Int64()
		if err != nil {
			return err
		}
		x.ExceptIds[i] = v
	}
	return nil
}

// AndroidMessagesUploadMediaRequest implements Android messages.uploadMedia#0x519bc2b1.
type AndroidMessagesUploadMediaRequest struct {
	Peer  InputPeerClass
	Media InputMediaClass
}

func (*AndroidMessagesUploadMediaRequest) TypeID() uint32     { return AndroidMessagesUploadMediaID }
func (*AndroidMessagesUploadMediaRequest) MethodName() string { return "messages.uploadMedia" }
func (x *AndroidMessagesUploadMediaRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Peer); err != nil {
		return err
	}
	return EncodeObject(b, x.Media)
}
func (x *AndroidMessagesUploadMediaRequest) Decode(b *Buffer) error {
	obj1, err := DecodeObject(b)
	if err != nil {
		return err
	}
	p, ok := obj1.(InputPeerClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesUploadMediaRequest.Peer expected InputPeerClass, got %T", obj1)
	}
	obj2, err := DecodeObject(b)
	if err != nil {
		return err
	}
	m, ok := obj2.(InputMediaClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesUploadMediaRequest.Media expected InputMediaClass, got %T", obj2)
	}
	x.Peer = p
	x.Media = m
	return nil
}

// AndroidChannelsEditCreatorRequest implements Android channels.editCreator#0x8f38cd1f.
type AndroidChannelsEditCreatorRequest struct {
	Channel  InputChannelClass
	UserId   InputUserClass
	Password InputCheckPasswordSRPClass
}

func (*AndroidChannelsEditCreatorRequest) TypeID() uint32     { return AndroidChannelsEditCreatorID }
func (*AndroidChannelsEditCreatorRequest) MethodName() string { return "channels.editCreator" }
func (x *AndroidChannelsEditCreatorRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Channel); err != nil {
		return err
	}
	if err := EncodeObject(b, x.UserId); err != nil {
		return err
	}
	return EncodeObject(b, x.Password)
}
func (x *AndroidChannelsEditCreatorRequest) Decode(b *Buffer) error {
	obj1, err := DecodeObject(b)
	if err != nil {
		return err
	}
	ch, ok := obj1.(InputChannelClass)
	if !ok {
		return fmt.Errorf("tl: AndroidChannelsEditCreatorRequest.Channel expected InputChannelClass, got %T", obj1)
	}
	obj2, err := DecodeObject(b)
	if err != nil {
		return err
	}
	u, ok := obj2.(InputUserClass)
	if !ok {
		return fmt.Errorf("tl: AndroidChannelsEditCreatorRequest.UserId expected InputUserClass, got %T", obj2)
	}
	obj3, err := DecodeObject(b)
	if err != nil {
		return err
	}
	pw, ok := obj3.(InputCheckPasswordSRPClass)
	if !ok {
		return fmt.Errorf("tl: AndroidChannelsEditCreatorRequest.Password expected InputCheckPasswordSRPClass, got %T", obj3)
	}
	x.Channel = ch
	x.UserId = u
	x.Password = pw
	return nil
}

// AndroidMessagesReportReactionRequest implements Android messages.reportReaction#0x61422a48.
type AndroidMessagesReportReactionRequest struct {
	Peer   InputPeerClass
	Id     int32
	UserId InputUserClass
}

func (*AndroidMessagesReportReactionRequest) TypeID() uint32     { return AndroidMessagesReportReactionID }
func (*AndroidMessagesReportReactionRequest) MethodName() string { return "messages.reportReaction" }
func (x *AndroidMessagesReportReactionRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Peer); err != nil {
		return err
	}
	b.PutInt32(x.Id)
	return EncodeObject(b, x.UserId)
}
func (x *AndroidMessagesReportReactionRequest) Decode(b *Buffer) error {
	obj1, err := DecodeObject(b)
	if err != nil {
		return err
	}
	p, ok := obj1.(InputPeerClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesReportReactionRequest.Peer expected InputPeerClass, got %T", obj1)
	}
	id, err := b.Int32()
	if err != nil {
		return err
	}
	obj2, err := DecodeObject(b)
	if err != nil {
		return err
	}
	u, ok := obj2.(InputUserClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesReportReactionRequest.UserId expected InputUserClass, got %T", obj2)
	}
	x.Peer = p
	x.Id = id
	x.UserId = u
	return nil
}

// AndroidFoldersDeleteFolderRequest implements Android folders.deleteFolder#0x1c295881.
type AndroidFoldersDeleteFolderRequest struct {
	FolderId int32
}

func (*AndroidFoldersDeleteFolderRequest) TypeID() uint32     { return AndroidFoldersDeleteFolderID }
func (*AndroidFoldersDeleteFolderRequest) MethodName() string { return "folders.deleteFolder" }
func (x *AndroidFoldersDeleteFolderRequest) Encode(b *Buffer) error {
	b.PutInt32(x.FolderId)
	return nil
}
func (x *AndroidFoldersDeleteFolderRequest) Decode(b *Buffer) error {
	var err error
	x.FolderId, err = b.Int32()
	return err
}

// AndroidHelpGetAppChangelogRequest implements Android help.getAppChangelog#0x9010ef6f.
type AndroidHelpGetAppChangelogRequest struct {
	PrevAppVersion string
}

func (*AndroidHelpGetAppChangelogRequest) TypeID() uint32     { return AndroidHelpGetAppChangelogID }
func (*AndroidHelpGetAppChangelogRequest) MethodName() string { return "help.getAppChangelog" }
func (x *AndroidHelpGetAppChangelogRequest) Encode(b *Buffer) error {
	return b.PutString(x.PrevAppVersion)
}
func (x *AndroidHelpGetAppChangelogRequest) Decode(b *Buffer) error {
	var err error
	x.PrevAppVersion, err = b.String()
	return err
}

// AndroidUploadGetFileHashesRequest implements Android upload.getFileHashes#0xc7025931.
type AndroidUploadGetFileHashesRequest struct {
	Location InputFileLocationClass
	Offset   int32
}

func (*AndroidUploadGetFileHashesRequest) TypeID() uint32     { return AndroidUploadGetFileHashesID }
func (*AndroidUploadGetFileHashesRequest) MethodName() string { return "upload.getFileHashes" }
func (x *AndroidUploadGetFileHashesRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.Location); err != nil {
		return err
	}
	b.PutInt32(x.Offset)
	return nil
}
func (x *AndroidUploadGetFileHashesRequest) Decode(b *Buffer) error {
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	loc, ok := obj.(InputFileLocationClass)
	if !ok {
		return fmt.Errorf("tl: AndroidUploadGetFileHashesRequest.Location expected InputFileLocationClass, got %T", obj)
	}
	x.Location = loc
	x.Offset, err = b.Int32()
	return err
}

// AndroidMessagesGetDocumentByHashRequest implements Android messages.getDocumentByHash#0x338e2464.
type AndroidMessagesGetDocumentByHashRequest struct {
	Sha256   []byte
	Size     int32
	MimeType string
}

func (*AndroidMessagesGetDocumentByHashRequest) TypeID() uint32 {
	return AndroidMessagesGetDocumentByHashID
}
func (*AndroidMessagesGetDocumentByHashRequest) MethodName() string {
	return "messages.getDocumentByHash"
}
func (x *AndroidMessagesGetDocumentByHashRequest) Encode(b *Buffer) error {
	if err := b.PutBytes(x.Sha256); err != nil {
		return err
	}
	b.PutInt32(x.Size)
	return b.PutString(x.MimeType)
}
func (x *AndroidMessagesGetDocumentByHashRequest) Decode(b *Buffer) error {
	var err error
	if x.Sha256, err = b.ReadBytes(); err != nil {
		return err
	}
	if x.Size, err = b.Int32(); err != nil {
		return err
	}
	x.MimeType, err = b.String()
	return err
}

// AndroidMessagesGetStatsURLRequest implements Android messages.getStatsURL#0x812c2ae6.
type AndroidMessagesGetStatsURLRequest struct {
	Dark   bool
	Peer   InputPeerClass
	Params string
}

func (*AndroidMessagesGetStatsURLRequest) TypeID() uint32     { return AndroidMessagesGetStatsURLID }
func (*AndroidMessagesGetStatsURLRequest) MethodName() string { return "messages.getStatsURL" }
func (x *AndroidMessagesGetStatsURLRequest) Encode(b *Buffer) error {
	var flags uint32
	if x.Dark {
		flags |= 1 << 0
	}
	b.PutUint32(flags)
	if err := EncodeObject(b, x.Peer); err != nil {
		return err
	}
	return b.PutString(x.Params)
}
func (x *AndroidMessagesGetStatsURLRequest) Decode(b *Buffer) error {
	flags, err := b.Uint32()
	if err != nil {
		return err
	}
	x.Dark = flags&(1<<0) != 0
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	p, ok := obj.(InputPeerClass)
	if !ok {
		return fmt.Errorf("tl: AndroidMessagesGetStatsURLRequest.Peer expected InputPeerClass, got %T", obj)
	}
	x.Peer = p
	x.Params, err = b.String()
	return err
}

// AndroidPaymentsRequestRecurringPaymentRequest implements Android payments.requestRecurringPayment#0x146e958d.
type AndroidPaymentsRequestRecurringPaymentRequest struct {
	UserId              InputUserClass
	RecurringInitCharge string
	InvoiceMedia        InputMediaClass
}

func (*AndroidPaymentsRequestRecurringPaymentRequest) TypeID() uint32 {
	return AndroidPaymentsRequestRecurringPaymentID
}
func (*AndroidPaymentsRequestRecurringPaymentRequest) MethodName() string {
	return "payments.requestRecurringPayment"
}
func (x *AndroidPaymentsRequestRecurringPaymentRequest) Encode(b *Buffer) error {
	if err := EncodeObject(b, x.UserId); err != nil {
		return err
	}
	if err := b.PutString(x.RecurringInitCharge); err != nil {
		return err
	}
	return EncodeObject(b, x.InvoiceMedia)
}
func (x *AndroidPaymentsRequestRecurringPaymentRequest) Decode(b *Buffer) error {
	obj1, err := DecodeObject(b)
	if err != nil {
		return err
	}
	u, ok := obj1.(InputUserClass)
	if !ok {
		return fmt.Errorf("tl: AndroidPaymentsRequestRecurringPaymentRequest.UserId expected InputUserClass, got %T", obj1)
	}
	charge, err := b.String()
	if err != nil {
		return err
	}
	obj2, err := DecodeObject(b)
	if err != nil {
		return err
	}
	m, ok := obj2.(InputMediaClass)
	if !ok {
		return fmt.Errorf("tl: AndroidPaymentsRequestRecurringPaymentRequest.InvoiceMedia expected InputMediaClass, got %T", obj2)
	}
	x.UserId = u
	x.RecurringInitCharge = charge
	x.InvoiceMedia = m
	return nil
}

// AndroidInputStickerSetItem implements Android inputStickerSetItem#0xffa0a496.
type AndroidInputStickerSetItem struct {
	Document   InputDocumentClass
	Emoji      string
	MaskCoords MaskCoordsClass
}

func (*AndroidInputStickerSetItem) TypeID() uint32 { return AndroidInputStickerSetItemID }
func (*AndroidInputStickerSetItem) isInputStickerSetItemClass() {}
func (x *AndroidInputStickerSetItem) Encode(b *Buffer) error {
	var flags uint32
	if x.MaskCoords != nil {
		flags |= 1 << 0
	}
	b.PutUint32(flags)
	if err := EncodeObject(b, x.Document); err != nil {
		return err
	}
	if err := b.PutString(x.Emoji); err != nil {
		return err
	}
	if x.MaskCoords != nil {
		if err := EncodeObject(b, x.MaskCoords); err != nil {
			return err
		}
	}
	return nil
}
func (x *AndroidInputStickerSetItem) Decode(b *Buffer) error {
	flags, err := b.Uint32()
	if err != nil {
		return err
	}
	obj, err := DecodeObject(b)
	if err != nil {
		return err
	}
	doc, ok := obj.(InputDocumentClass)
	if !ok {
		return fmt.Errorf("tl: AndroidInputStickerSetItem.Document expected InputDocumentClass, got %T", obj)
	}
	x.Document = doc
	if x.Emoji, err = b.String(); err != nil {
		return err
	}
	if flags&(1<<0) != 0 {
		mobj, err := DecodeObject(b)
		if err != nil {
			return err
		}
		mc, ok := mobj.(MaskCoordsClass)
		if !ok {
			return fmt.Errorf("tl: AndroidInputStickerSetItem.MaskCoords expected MaskCoordsClass, got %T", mobj)
		}
		x.MaskCoords = mc
	}
	return nil
}
