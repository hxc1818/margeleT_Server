package rpc

import (
	"testing"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func utf16Sub(s string, off, length int32) string {
	var u16 []rune
	for _, r := range s {
		if r > 0xFFFF {
			// Surrogate pair placeholder check by UTF-16 slice length
			r1 := rune(0xD800 + ((r - 0x10000) >> 10))
			r2 := rune(0xDC00 + ((r - 0x10000) & 0x3FF))
			u16 = append(u16, r1, r2)
		} else {
			u16 = append(u16, r)
		}
	}
	sub := u16[off : off+length]
	var out []rune
	for i := 0; i < len(sub); i++ {
		if sub[i] >= 0xD800 && sub[i] <= 0xDBFF && i+1 < len(sub) {
			cp := 0x10000 + ((sub[i]-0xD800)<<10 | (sub[i+1] - 0xDC00))
			out = append(out, cp)
			i++
			continue
		}
		out = append(out, sub[i])
	}
	return string(out)
}

func TestNormalizeAndParseEntitiesAutoDetectionAndUTF16(t *testing.T) {
	// Include 2-code-unit emoji (🔥), CJK adjacent to URL without spaces, and punctuation.
	text := "🔥点开链接https://t.me/addstickers/Testobjectbig2，联系@wallet或@f_lowera! 运行 /start 以及 #贴纸1 $GRAM 和打开t.me/PremiumBot查看。"
	ents := normalizeAndParseEntities(text, nil, 0)
	if ents == nil || len(*ents) == 0 {
		t.Fatalf("expected detected entities, got nil")
	}

	got := make(map[string]string)
	for _, e := range *ents {
		switch v := e.(type) {
		case *tl.MessageEntityUrl:
			val := utf16Sub(text, v.Offset, v.Length)
			got["url:"+val] = val
		case *tl.MessageEntityMention:
			val := utf16Sub(text, v.Offset, v.Length)
			got["mention:"+val] = val
		case *tl.MessageEntityBotCommand:
			val := utf16Sub(text, v.Offset, v.Length)
			got["cmd:"+val] = val
		case *tl.MessageEntityHashtag:
			val := utf16Sub(text, v.Offset, v.Length)
			got["tag:"+val] = val
		case *tl.MessageEntityCashtag:
			val := utf16Sub(text, v.Offset, v.Length)
			got["cash:"+val] = val
		}
	}

	for _, want := range []string{
		"url:https://t.me/addstickers/Testobjectbig2",
		"url:t.me/PremiumBot",
		"mention:@wallet",
		"mention:@f_lowera",
		"cmd:/start",
		"tag:#贴纸1",
		"cash:$GRAM",
	} {
		if _, ok := got[want]; !ok {
			t.Fatalf("missing expected entity %q in %+v", want, got)
		}
	}
}

func TestNormalizeAndParseEntitiesRespectsCodeAndBold(t *testing.T) {
	text := "click https://example.com/a_(b) skip `@notmention` and @validuser"
	// Bold wraps "https://example.com/a_(b)" (still should auto-detect URL inside Bold);
	// Code wraps "@notmention" (must NOT auto-detect mention inside Code).
	client := []tl.MessageEntityClass{
		&tl.MessageEntityBold{Offset: 6, Length: 25},
		&tl.InputMessageEntityMentionName{
			Offset: 54,
			Length: 10,
			UserId: &tl.InputUser{UserId: 999, AccessHash: 1},
		},
		&tl.MessageEntityCode{Offset: 38, Length: 11},
	}
	ents := normalizeAndParseEntities(text, &client, 1)
	if ents == nil {
		t.Fatal("expected entities")
	}
	var hasURL, hasBold, hasMentionName, hasNotMention bool
	for _, e := range *ents {
		switch v := e.(type) {
		case *tl.MessageEntityUrl:
			if utf16Sub(text, v.Offset, v.Length) == "https://example.com/a_(b)" {
				hasURL = true
			}
		case *tl.MessageEntityBold:
			hasBold = true
		case *tl.MessageEntityMentionName:
			if v.UserId == 999 {
				hasMentionName = true
			}
		case *tl.MessageEntityMention:
			if utf16Sub(text, v.Offset, v.Length) == "@notmention" {
				hasNotMention = true
			}
		}
	}
	if !hasURL || !hasBold || !hasMentionName || hasNotMention {
		t.Fatalf("unexpected flags hasURL=%v hasBold=%v hasMentionName=%v hasNotMention=%v ents=%#v",
			hasURL, hasBold, hasMentionName, hasNotMention, *ents)
	}
}
