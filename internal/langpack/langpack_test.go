package langpack

import (
	"testing"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func TestBundledChinesePacksLoadAndPlurals(t *testing.T) {
	for _, tc := range []struct {
		pack    string
		code    string
		sample  string
		plural  string
	}{
		{pack: "tdesktop", code: "zh-hans", sample: "lng_settings_gift_market", plural: "lng_undo_messages_deleted"},
		{pack: "tdesktop", code: "zh-hant", sample: "lng_settings_gift_market", plural: "lng_undo_messages_deleted"},
		{pack: "android", code: "zh-hans", sample: "YourPhone", plural: "DeleteContactsTitle"},
		{pack: "android", code: "zh-hant", sample: "YourPhone", plural: "DeleteContactsTitle"},
	} {
		pk := GetPack(tc.pack, tc.code)
		if pk == nil {
			t.Fatalf("GetPack(%q, %q) returned nil", tc.pack, tc.code)
		}
		if len(pk.Strings) <= 3000 {
			t.Fatalf("expected > 3000 entries for (%q, %q), got %d", tc.pack, tc.code, len(pk.Strings))
		}
		v, ok := pk.ByKey[tc.sample]
		if !ok {
			t.Fatalf("pack (%q, %q) missing sample key %q", tc.pack, tc.code, tc.sample)
		}
		str, ok := v.(*tl.LangPackString)
		if !ok || str.Value == "" {
			t.Fatalf("pack (%q, %q) sample %q unexpected: %#v", tc.pack, tc.code, tc.sample, v)
		}
		pv, ok := pk.ByKey[tc.plural]
		if !ok {
			t.Fatalf("pack (%q, %q) missing plural key %q", tc.pack, tc.code, tc.plural)
		}
		pl, ok := pv.(*tl.LangPackStringPluralized)
		if !ok || pl.OtherValue == "" {
			t.Fatalf("pack (%q, %q) plural %q unexpected: %#v", tc.pack, tc.code, tc.plural, pv)
		}
	}

	if got := NormalizeCode("zh-hans-beta"); got != "zh-hans" {
		t.Fatalf("NormalizeCode(zh-hans-beta) = %q", got)
	}
	if got := NormalizeCode("zh_CN"); got != "zh-hans" {
		t.Fatalf("NormalizeCode(zh_CN) = %q", got)
	}
	if got := NormalizeCode("zh-tw"); got != "zh-hant" {
		t.Fatalf("NormalizeCode(zh-tw) = %q", got)
	}
	if got := NormalizePack("android_x"); got != "android" {
		t.Fatalf("NormalizePack(android_x) = %q", got)
	}

	for _, p := range []string{"tdesktop", "android"} {
		langs := Languages(p)
		if len(langs) < 3 {
			t.Fatalf("Languages(%q) len=%d < 3", p, len(langs))
		}
		for _, lc := range langs {
			l := lc.(*tl.LangPackLanguage)
			if l.StringsCount <= 0 || l.TranslatedCount != l.StringsCount {
				t.Fatalf("unexpected counts for %q/%q: %+v", p, l.LangCode, l)
			}
		}
	}
}
