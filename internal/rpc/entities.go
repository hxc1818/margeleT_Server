package rpc

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

var (
	reEntitySchemeURL  = regexp.MustCompile(`(?i)(?:https?|ftp|tg|ton)://[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+`)
	reEntityEmail      = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,24}`)
	reEntityBareTmeURL = regexp.MustCompile(`(?i)(?:www\.)?(?:t\.me|telegram\.me|telegram\.dog)/[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+`)
	reEntityBareDomain = regexp.MustCompile(`(?i)(?:[a-zA-Z0-9](?:[a-zA-Z0-9\-]*[a-zA-Z0-9])?\.)+[a-zA-Z]{2,24}(?::\d{1,5})?(?:/[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]*)?`)
	reEntityMention    = regexp.MustCompile(`@[a-zA-Z][a-zA-Z0-9_]{3,31}`)
	reEntityBotCommand = regexp.MustCompile(`/[a-zA-Z][a-zA-Z0-9_]{0,63}(?:@[a-zA-Z][a-zA-Z0-9_]{3,31})?`)
	reEntityHashtag    = regexp.MustCompile(`#[a-zA-Z0-9_\p{L}]{1,64}`)
	reEntityCashtag    = regexp.MustCompile(`\$[A-Z]{1,8}(?:@[a-zA-Z][a-zA-Z0-9_]{3,31})?`)
)

// Common non-URL file extensions so plain filenames like "photo.jpg" without a scheme or path are not turned into blue URLs.
var nonURLFileExts = map[string]bool{
	"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true, "bmp": true, "svg": true, "ico": true,
	"mp4": true, "mov": true, "mkv": true, "avi": true, "webm": true, "mp3": true, "ogg": true, "wav": true, "flac": true,
	"pdf": true, "doc": true, "docx": true, "xls": true, "xlsx": true, "ppt": true, "pptx": true,
	"txt": true, "log": true, "csv": true, "json": true, "xml": true, "yaml": true, "yml": true, "md": true,
	"zip": true, "rar": true, "7z": true, "tar": true, "gz": true, "tgs": true,
	"exe": true, "dll": true, "apk": true, "ipa": true, "dmg": true, "iso": true,
	"go": true, "py": true, "js": true, "ts": true, "cpp": true, "hpp": true, "java": true, "kt": true, "rs": true, "css": true, "html": true,
}

type utf16Span struct {
	start int32
	end   int32
}

func buildByteToUTF16Map(text string) ([]int32, int32) {
	m := make([]int32, len(text)+1)
	var u16 int32
	for i, r := range text {
		m[i] = u16
		if r > 0xFFFF {
			u16 += 2
		} else {
			u16++
		}
	}
	m[len(text)] = u16
	return m, u16
}

func entitySpan(ent tl.MessageEntityClass) (int32, int32, bool) {
	switch e := ent.(type) {
	case *tl.MessageEntityUnknown:
		return e.Offset, e.Length, true
	case *tl.MessageEntityMention:
		return e.Offset, e.Length, true
	case *tl.MessageEntityHashtag:
		return e.Offset, e.Length, true
	case *tl.MessageEntityBotCommand:
		return e.Offset, e.Length, true
	case *tl.MessageEntityUrl:
		return e.Offset, e.Length, true
	case *tl.MessageEntityEmail:
		return e.Offset, e.Length, true
	case *tl.MessageEntityBold:
		return e.Offset, e.Length, false
	case *tl.MessageEntityItalic:
		return e.Offset, e.Length, false
	case *tl.MessageEntityCode:
		return e.Offset, e.Length, true
	case *tl.MessageEntityPre:
		return e.Offset, e.Length, true
	case *tl.MessageEntityTextUrl:
		return e.Offset, e.Length, true
	case *tl.MessageEntityMentionName:
		return e.Offset, e.Length, true
	case *tl.InputMessageEntityMentionName:
		return e.Offset, e.Length, true
	case *tl.MessageEntityPhone:
		return e.Offset, e.Length, true
	case *tl.MessageEntityCashtag:
		return e.Offset, e.Length, true
	case *tl.MessageEntityUnderline:
		return e.Offset, e.Length, false
	case *tl.MessageEntityStrike:
		return e.Offset, e.Length, false
	case *tl.MessageEntityBankCard:
		return e.Offset, e.Length, false
	case *tl.MessageEntitySpoiler:
		return e.Offset, e.Length, false
	case *tl.MessageEntityCustomEmoji:
		return e.Offset, e.Length, true
	case *tl.MessageEntityBlockquote:
		return e.Offset, e.Length, false
	case *tl.MessageEntityFormattedDate:
		return e.Offset, e.Length, false
	case *tl.MessageEntityDiffInsert:
		return e.Offset, e.Length, false
	case *tl.MessageEntityDiffReplace:
		return e.Offset, e.Length, false
	case *tl.MessageEntityDiffDelete:
		return e.Offset, e.Length, false
	case *tl.MessageEntityTonAddress:
		return e.Offset, e.Length, true
	default:
		return 0, 0, false
	}
}

func overlapsOccupied(occupied []utf16Span, start, end int32) bool {
	for _, s := range occupied {
		if start < s.end && s.start < end {
			return true
		}
	}
	return false
}

func trimURLMatch(text string, start, end int) (int, int) {
	s := text[start:end]
	for len(s) > 0 {
		r, sz := utf8.DecodeLastRuneInString(s)
		switch r {
		case '.', ',', '!', '?', ';', ':', '\'', '"',
			'。', '，', '！', '？', '、', '：', '；', '】', '」', '》', '（':
			s = s[:len(s)-sz]
			continue
		case ')':
			if strings.Count(s, ")") > strings.Count(s, "(") {
				s = s[:len(s)-sz]
				continue
			}
		case ']':
			if strings.Count(s, "]") > strings.Count(s, "[") {
				s = s[:len(s)-sz]
				continue
			}
		case '}':
			if strings.Count(s, "}") > strings.Count(s, "{") {
				s = s[:len(s)-sz]
				continue
			}
		}
		break
	}
	return start, start + len(s)
}

func isWordIdentRune(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
}

func isPrevIdentOrURLChar(text string, start int) bool {
	if start <= 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(text[:start])
	return isWordIdentRune(r) || r == '@' || r == '.' || r == '/' || r == '-'
}

func normalizeAndParseEntities(text string, clientEntities *[]tl.MessageEntityClass, selfUID int64) *[]tl.MessageEntityClass {
	if text == "" && (clientEntities == nil || len(*clientEntities) == 0) {
		return nil
	}
	b2u, totalUTF16 := buildByteToUTF16Map(text)
	var out []tl.MessageEntityClass
	var occupied []utf16Span

	if clientEntities != nil {
		for _, rawEnt := range *clientEntities {
			if rawEnt == nil {
				continue
			}
			var ent tl.MessageEntityClass = rawEnt
			if imp, ok := rawEnt.(*tl.InputMessageEntityMentionName); ok {
				var targetID int64
				switch iu := imp.UserId.(type) {
				case *tl.InputUser:
					targetID = iu.UserId
				case *tl.InputUserFromMessage:
					targetID = iu.UserId
				case *tl.InputUserSelf:
					targetID = selfUID
				}
				if targetID == 0 {
					continue
				}
				ent = &tl.MessageEntityMentionName{
					Offset: imp.Offset,
					Length: imp.Length,
					UserId: targetID,
				}
			}
			off, length, blocksAuto := entitySpan(ent)
			if off < 0 || length <= 0 || off+length > totalUTF16 {
				continue
			}
			out = append(out, ent)
			if blocksAuto {
				occupied = append(occupied, utf16Span{start: off, end: off + length})
			}
		}
	}

	if text == "" {
		if len(out) == 0 {
			return nil
		}
		return &out
	}

	addRange := func(startByte, endByte int, makeEnt func(off, length int32) tl.MessageEntityClass) {
		if startByte < 0 || endByte <= startByte || endByte > len(text) {
			return
		}
		start16 := b2u[startByte]
		end16 := b2u[endByte]
		if end16 <= start16 || overlapsOccupied(occupied, start16, end16) {
			return
		}
		out = append(out, makeEnt(start16, end16-start16))
		occupied = append(occupied, utf16Span{start: start16, end: end16})
	}

	// 1. Explicit-scheme URLs: https://, http://, ftp://, tg://, ton://
	for _, loc := range reEntitySchemeURL.FindAllStringIndex(text, -1) {
		s, e := trimURLMatch(text, loc[0], loc[1])
		addRange(s, e, func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityUrl{Offset: off, Length: l}
		})
	}

	// 2. Emails (before @mention and bare domain so foo@example.com stays one email entity)
	for _, loc := range reEntityEmail.FindAllStringIndex(text, -1) {
		if loc[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
			if isWordIdentRune(prev) || prev == '.' || prev == '@' {
				continue
			}
		}
		addRange(loc[0], loc[1], func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityEmail{Offset: off, Length: l}
		})
	}

	// 3. Bare t.me / telegram.me / telegram.dog links
	for _, loc := range reEntityBareTmeURL.FindAllStringIndex(text, -1) {
		if isPrevIdentOrURLChar(text, loc[0]) {
			continue
		}
		s, e := trimURLMatch(text, loc[0], loc[1])
		addRange(s, e, func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityUrl{Offset: off, Length: l}
		})
	}

	// 4. Bare domains (e.g. example.com, docs.google.com/foo) excluding common file extensions
	for _, loc := range reEntityBareDomain.FindAllStringIndex(text, -1) {
		if isPrevIdentOrURLChar(text, loc[0]) {
			continue
		}
		s, e := trimURLMatch(text, loc[0], loc[1])
		if e <= s {
			continue
		}
		cand := text[s:e]
		if !strings.Contains(cand, "/") {
			if dot := strings.LastIndexByte(cand, '.'); dot >= 0 && dot+1 < len(cand) {
				tld := strings.ToLower(strings.SplitN(cand[dot+1:], ":", 2)[0])
				if nonURLFileExts[tld] {
					continue
				}
			}
		}
		addRange(s, e, func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityUrl{Offset: off, Length: l}
		})
	}

	// 5. @mentions
	for _, loc := range reEntityMention.FindAllStringIndex(text, -1) {
		if loc[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
			if isWordIdentRune(prev) || prev == '.' || prev == '@' {
				continue
			}
		}
		if loc[1] < len(text) {
			next, _ := utf8.DecodeRuneInString(text[loc[1]:])
			if isWordIdentRune(next) {
				continue
			}
		}
		addRange(loc[0], loc[1], func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityMention{Offset: off, Length: l}
		})
	}

	// 6. Bot commands (/start, /newbot@BotFather) at start or after whitespace/(
	for _, loc := range reEntityBotCommand.FindAllStringIndex(text, -1) {
		if loc[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
			if !unicode.IsSpace(prev) && prev != '(' && prev != '[' && prev != '（' && prev != '：' && prev != ':' {
				continue
			}
		}
		if loc[1] < len(text) {
			next, _ := utf8.DecodeRuneInString(text[loc[1]:])
			if isWordIdentRune(next) || next == '/' || next == '.' {
				continue
			}
		}
		addRange(loc[0], loc[1], func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityBotCommand{Offset: off, Length: l}
		})
	}

	// 7. Hashtags (#topic)
	for _, loc := range reEntityHashtag.FindAllStringIndex(text, -1) {
		if loc[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
			if isWordIdentRune(prev) || prev == '&' || prev == '#' || prev == '/' {
				continue
			}
		}
		tagBody := text[loc[0]+1 : loc[1]]
		hasNonDigit := false
		for _, r := range tagBody {
			if !unicode.IsDigit(r) {
				hasNonDigit = true
				break
			}
		}
		if !hasNonDigit {
			continue
		}
		addRange(loc[0], loc[1], func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityHashtag{Offset: off, Length: l}
		})
	}

	// 8. Cashtags ($TON, $BTC@bot)
	for _, loc := range reEntityCashtag.FindAllStringIndex(text, -1) {
		if loc[0] > 0 {
			prev, _ := utf8.DecodeLastRuneInString(text[:loc[0]])
			if unicode.IsLetter(prev) || unicode.IsDigit(prev) || prev == '_' || prev == '$' {
				continue
			}
		}
		if loc[1] < len(text) {
			next, _ := utf8.DecodeRuneInString(text[loc[1]:])
			if unicode.IsLetter(next) || unicode.IsDigit(next) || next == '_' {
				continue
			}
		}
		addRange(loc[0], loc[1], func(off, l int32) tl.MessageEntityClass {
			return &tl.MessageEntityCashtag{Offset: off, Length: l}
		})
	}

	if len(out) == 0 {
		return nil
	}
	sort.SliceStable(out, func(i, j int) bool {
		oi, li, _ := entitySpan(out[i])
		oj, lj, _ := entitySpan(out[j])
		if oi != oj {
			return oi < oj
		}
		return li > lj
	})
	return &out
}
