package langpack

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

// Version is bumped whenever bundled official language packs change so clients
// calling langpack.getDifference pick up updated translations automatically.
const Version int32 = 2

//go:embed data/*.gz
var dataFS embed.FS

// PackData holds parsed TL strings for one (platform, language) pack.
type PackData struct {
	Pack         string // "tdesktop" or "android"
	LangCode     string // "zh-hans" or "zh-hant"
	Name         string
	NativeName   string
	PluralCode   string
	Strings      []tl.LangPackStringClass
	ByKey        map[string]tl.LangPackStringClass
	StringsCount int32
}

type pluralGroup struct {
	key        string
	order      int
	zero, one  *string
	two, few   *string
	many       *string
	other      string
	hasOther   bool
	variants   int
	suffixKeys []string
}

var (
	loadOnce sync.Once
	loadErr  error
	packs    = make(map[string]*PackData) // "<pack>|<lang>" -> *PackData
)

func cacheKey(pack, lang string) string {
	return pack + "|" + lang
}

// NormalizePack maps client lang_pack values into either "android" or "tdesktop".
func NormalizePack(langPack string) string {
	switch strings.ToLower(strings.TrimSpace(langPack)) {
	case "android", "android_x", "androidx":
		return "android"
	default:
		return "tdesktop"
	}
}

// NormalizeCode normalizes Telegram language code aliases into canonical codes
// ("en", "zh-hans", "zh-hant").
func NormalizeCode(langCode string) string {
	s := strings.ToLower(strings.TrimSpace(langCode))
	s = strings.ReplaceAll(s, "_", "-")
	if s == "" || s == "en" || strings.HasPrefix(s, "en-") {
		return "en"
	}
	switch s {
	case "zh-hant", "zh-hant-beta", "zh-hant-raw", "zh-tw", "zh-hk", "zh-mo", "classic-zh-tw", "zh-traditional":
		return "zh-hant"
	case "zh-hans", "zh-hans-beta", "zh-hans-raw", "zh-cn", "zh-sg", "zh", "classic-zh-cn", "zh-simplified":
		return "zh-hans"
	}
	if strings.Contains(s, "hant") || strings.Contains(s, "-tw") || strings.Contains(s, "-hk") || strings.Contains(s, "-mo") {
		return "zh-hant"
	}
	if strings.HasPrefix(s, "zh") {
		return "zh-hans"
	}
	return s
}

func readGzipAsset(name string) ([]byte, error) {
	f, err := dataFS.Open("data/" + name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	return io.ReadAll(gz)
}

func initPacks() {
	type spec struct {
		pack, lang, file, name, nativeName string
		isXML                              bool
	}
	specs := []spec{
		{
			pack: "tdesktop", lang: "zh-hans", file: "tdesktop_zh-hans.strings.gz",
			name: "Chinese (Simplified)", nativeName: "简体中文",
		},
		{
			pack: "tdesktop", lang: "zh-hant", file: "tdesktop_zh-hant.strings.gz",
			name: "Chinese (Traditional)", nativeName: "繁體中文",
		},
		{
			pack: "android", lang: "zh-hans", file: "android_zh-hans.xml.gz",
			name: "Chinese (Simplified)", nativeName: "简体中文", isXML: true,
		},
		{
			pack: "android", lang: "zh-hant", file: "android_zh-hant.xml.gz",
			name: "Chinese (Traditional)", nativeName: "繁體中文", isXML: true,
		},
	}
	for _, sp := range specs {
		raw, err := readGzipAsset(sp.file)
		if err != nil {
			loadErr = fmt.Errorf("langpack load %s: %w", sp.file, err)
			return
		}
		var list []tl.LangPackStringClass
		var byKey map[string]tl.LangPackStringClass
		if sp.isXML {
			list, byKey, err = parseAndroidXML(raw)
		} else {
			list, byKey, err = parseTDesktopStrings(raw)
		}
		if err != nil {
			loadErr = fmt.Errorf("langpack parse %s: %w", sp.file, err)
			return
		}
		packs[cacheKey(sp.pack, sp.lang)] = &PackData{
			Pack:         sp.pack,
			LangCode:     sp.lang,
			Name:         sp.name,
			NativeName:   sp.nativeName,
			PluralCode:   "zh",
			Strings:      list,
			ByKey:        byKey,
			StringsCount: int32(len(list)),
		}
	}
}

func ensureLoaded() {
	loadOnce.Do(initPacks)
}

// GetPack returns the bundled PackData for (langPack, langCode), or nil for unsupported/base languages.
func GetPack(langPack, langCode string) *PackData {
	ensureLoaded()
	if loadErr != nil {
		return nil
	}
	p := NormalizePack(langPack)
	c := NormalizeCode(langCode)
	return packs[cacheKey(p, c)]
}

// Languages returns metadata for all supported languages in langPack ("en", "zh-hans", "zh-hant").
func Languages(langPack string) []tl.LangPackLanguageClass {
	ensureLoaded()
	p := NormalizePack(langPack)

	zhHansCount := int32(9000)
	if pk := packs[cacheKey(p, "zh-hans")]; pk != nil && pk.StringsCount > 0 {
		zhHansCount = pk.StringsCount
	}
	zhHantCount := zhHansCount
	if pk := packs[cacheKey(p, "zh-hant")]; pk != nil && pk.StringsCount > 0 {
		zhHantCount = pk.StringsCount
	}

	return []tl.LangPackLanguageClass{
		&tl.LangPackLanguage{
			Official:        true,
			Name:            "English",
			NativeName:      "English",
			LangCode:        "en",
			PluralCode:      "en",
			StringsCount:    zhHansCount,
			TranslatedCount: zhHansCount,
			TranslationsUrl: "https://translations.telegram.org/en/" + p,
		},
		&tl.LangPackLanguage{
			Official:        true,
			Name:            "Chinese (Simplified)",
			NativeName:      "简体中文",
			LangCode:        "zh-hans",
			PluralCode:      "zh",
			StringsCount:    zhHansCount,
			TranslatedCount: zhHansCount,
			TranslationsUrl: "https://translations.telegram.org/zh-hans/" + p,
		},
		&tl.LangPackLanguage{
			Official:        true,
			Name:            "Chinese (Traditional)",
			NativeName:      "繁體中文",
			LangCode:        "zh-hant",
			PluralCode:      "zh",
			StringsCount:    zhHantCount,
			TranslatedCount: zhHantCount,
			TranslationsUrl: "https://translations.telegram.org/zh-hant/" + p,
		},
	}
}

func unescapeStringsLiteral(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n':
				b.WriteByte('\n')
				i++
				continue
			case 'r':
				b.WriteByte('\r')
				i++
				continue
			case 't':
				b.WriteByte('\t')
				i++
				continue
			case '"', '\'', '\\', '&':
				b.WriteByte(s[i+1])
				i++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func parseTDesktopLine(line string) (key, val string, ok bool) {
	s := strings.TrimSpace(line)
	if len(s) == 0 || s[0] != '"' {
		return "", "", false
	}
	keyEnd := -1
	for i := 1; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			keyEnd = i
			break
		}
	}
	if keyEnd <= 1 {
		return "", "", false
	}
	key = s[1:keyEnd]
	rest := strings.TrimSpace(s[keyEnd+1:])
	if !strings.HasPrefix(rest, "=") {
		return "", "", false
	}
	rest = strings.TrimSpace(rest[1:])
	if !strings.HasPrefix(rest, `"`) {
		return "", "", false
	}
	valEnd := -1
	for i := 1; i < len(rest); i++ {
		if rest[i] == '\\' {
			i++
			continue
		}
		if rest[i] == '"' {
			valEnd = i
			break
		}
	}
	if valEnd < 1 {
		return "", "", false
	}
	val = unescapeStringsLiteral(rest[1:valEnd])
	return key, val, true
}

func splitPluralKey(key, sep string) (base, form string, ok bool) {
	idx := strings.LastIndex(key, sep)
	if idx <= 0 {
		return "", "", false
	}
	form = key[idx+len(sep):]
	switch form {
	case "zero", "one", "two", "few", "many", "other":
		return key[:idx], form, true
	default:
		return "", "", false
	}
}

func assignPluralForm(g *pluralGroup, form, val string) {
	v := val
	switch form {
	case "zero":
		g.zero = &v
	case "one":
		g.one = &v
	case "two":
		g.two = &v
	case "few":
		g.few = &v
	case "many":
		g.many = &v
	case "other":
		g.other = v
		g.hasOther = true
	}
}

func finalizePluralGroup(g *pluralGroup) *tl.LangPackStringPluralized {
	other := g.other
	if !g.hasOther {
		for _, cand := range []*string{g.many, g.few, g.two, g.one, g.zero} {
			if cand != nil {
				other = *cand
				break
			}
		}
	}
	return &tl.LangPackStringPluralized{
		Key:        g.key,
		ZeroValue:  g.zero,
		OneValue:   g.one,
		TwoValue:   g.two,
		FewValue:   g.few,
		ManyValue:  g.many,
		OtherValue: other,
	}
}

func parseTDesktopStrings(data []byte) ([]tl.LangPackStringClass, map[string]tl.LangPackStringClass, error) {
	// Skip optional UTF-8 BOM
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	type itemSlot struct {
		isPlural bool
		str      *tl.LangPackString
		plural   *pluralGroup
	}
	var slots []*itemSlot
	plainSeen := make(map[string]int)
	plurals := make(map[string]*pluralGroup)

	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		k, v, ok := parseTDesktopLine(sc.Text())
		if !ok || k == "" {
			continue
		}
		if base, form, isPlural := splitPluralKey(k, "#"); isPlural {
			g, exists := plurals[base]
			if !exists {
				g = &pluralGroup{key: base, order: len(slots)}
				plurals[base] = g
				slots = append(slots, &itemSlot{isPlural: true, plural: g})
			}
			assignPluralForm(g, form, v)
			continue
		}
		if idx, exists := plainSeen[k]; exists {
			slots[idx].str.Value = v
			continue
		}
		plainSeen[k] = len(slots)
		slots = append(slots, &itemSlot{str: &tl.LangPackString{Key: k, Value: v}})
	}
	if err := sc.Err(); err != nil {
		return nil, nil, err
	}

	out := make([]tl.LangPackStringClass, 0, len(slots))
	byKey := make(map[string]tl.LangPackStringClass, len(slots))
	for _, sl := range slots {
		if sl.isPlural {
			p := finalizePluralGroup(sl.plural)
			out = append(out, p)
			byKey[p.Key] = p
		} else {
			out = append(out, sl.str)
			byKey[sl.str.Key] = sl.str
		}
	}
	return out, byKey, nil
}

func parseAndroidXML(data []byte) ([]tl.LangPackStringClass, map[string]tl.LangPackStringClass, error) {
	type rawEntry struct {
		key string
		val string
	}
	var entries []rawEntry
	otherBases := make(map[string]bool)

	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		se, ok := tok.(xml.StartElement)
		if !ok || se.Name.Local != "string" {
			continue
		}
		var key string
		for _, attr := range se.Attr {
			if attr.Name.Local == "name" {
				key = strings.TrimSpace(attr.Value)
				break
			}
		}
		var textBuf strings.Builder
		depth := 1
		for depth > 0 {
			inner, err := dec.Token()
			if err != nil {
				return nil, nil, err
			}
			switch t := inner.(type) {
			case xml.CharData:
				textBuf.Write(t)
			case xml.StartElement:
				depth++
			case xml.EndElement:
				depth--
			}
		}
		if key == "" {
			continue
		}
		val := unescapeStringsLiteral(strings.TrimSpace(textBuf.String()))
		entries = append(entries, rawEntry{key: key, val: val})
		if base, form, isPlural := splitPluralKey(key, "_"); isPlural && form == "other" {
			otherBases[base] = true
		}
	}

	type itemSlot struct {
		isPlural bool
		str      *tl.LangPackString
		plural   *pluralGroup
	}
	var slots []*itemSlot
	plainSeen := make(map[string]int)
	plurals := make(map[string]*pluralGroup)

	for _, e := range entries {
		if base, form, isPlural := splitPluralKey(e.key, "_"); isPlural && otherBases[base] {
			g, exists := plurals[base]
			if !exists {
				g = &pluralGroup{key: base, order: len(slots)}
				plurals[base] = g
				slots = append(slots, &itemSlot{isPlural: true, plural: g})
			}
			assignPluralForm(g, form, e.val)
			continue
		}
		if idx, exists := plainSeen[e.key]; exists {
			slots[idx].str.Value = e.val
			continue
		}
		plainSeen[e.key] = len(slots)
		slots = append(slots, &itemSlot{str: &tl.LangPackString{Key: e.key, Value: e.val}})
	}

	out := make([]tl.LangPackStringClass, 0, len(slots))
	byKey := make(map[string]tl.LangPackStringClass, len(slots))
	for _, sl := range slots {
		if sl.isPlural {
			p := finalizePluralGroup(sl.plural)
			out = append(out, p)
			byKey[p.Key] = p
		} else {
			out = append(out, sl.str)
			byKey[sl.str.Key] = sl.str
		}
	}
	return out, byKey, nil
}
