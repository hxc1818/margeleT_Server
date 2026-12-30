package rpc

import (
	"embed"
	"fmt"
)

//go:embed assets/gifts/*.webp
var giftWebPFS embed.FS

var starGiftEmojis = map[int64]string{
	5001: "🎂",
	5002: "🌟",
	5003: "💎",
	5004: "❤️",
	5005: "🧸",
	5006: "🌹",
	5007: "🏆",
	5008: "👑",
	5009: "🎁",
	5010: "💐",
	5011: "🚀",
	5012: "🍾",
	5013: "💍",
	5014: "🔮",
	5015: "🪄",
	5016: "🎉",
	5017: "🍭",
	5018: "🔥",
	5019: "🦄",
	5020: "💖",
}

func starGiftEmojiAlt(giftID int64) string {
	if e, ok := starGiftEmojis[giftID]; ok {
		return e
	}
	return "🎁"
}

// starGiftStickerBytes returns embedded 512x512 RGBA 3D WebP bytes for a Star Gift
// or built-in 3D sticker document ID (9005001..9005020, wrapping for higher IDs).
func starGiftStickerBytes(docID int64) []byte {
	if docID < 9000000 || docID >= 800_000_000_000 {
		return nil
	}
	giftID := docID - 9000000
	if giftID < 5001 || giftID > 5020 {
		idx := giftID
		if idx < 0 {
			idx = -idx
		}
		giftID = 5001 + (idx % 20)
	}
	data, err := giftWebPFS.ReadFile(fmt.Sprintf("assets/gifts/gift_%d.webp", giftID))
	if err != nil {
		data, _ = giftWebPFS.ReadFile("assets/gifts/gift_5009.webp")
	}
	return data
}
