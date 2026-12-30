package rpc

import (
	"context"
	"strings"

	"github.com/hxc1818/margeleT_Server/internal/langpack"
	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func (r *Router) registerLangpack() {
	r.register(&tl.LangpackGetLangPackRequest{}, r.langpackGetLangPack)
	r.register(&tl.LegacyLangpackGetLangPackRequest{}, r.langpackGetLangPack)
	r.register(&tl.LangpackGetLanguagesRequest{}, r.langpackGetLanguages)
	r.register(&tl.LegacyLangpackGetLanguagesRequest{}, r.langpackGetLanguages)
	r.register(&tl.LangpackGetLanguageRequest{}, r.langpackGetLanguage)
	r.register(&tl.LangpackGetStringsRequest{}, r.langpackGetStrings)
	r.register(&tl.LegacyLangpackGetStringsRequest{}, r.langpackGetStrings)
	r.register(&tl.LangpackGetDifferenceRequest{}, r.langpackGetDifference)
}

func resolveEffectiveLangPack(sc *session.SessionContext, explicit string, isLegacy bool) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return langpack.NormalizePack(s)
	}
	if sc != nil {
		if s := strings.TrimSpace(sc.LangPack); s != "" {
			return langpack.NormalizePack(s)
		}
		dm := strings.ToLower(sc.DeviceModel + " " + sc.SystemVersion)
		if strings.Contains(dm, "android") || strings.Contains(dm, "sdk ") {
			return "android"
		}
	}
	if isLegacy {
		return "android"
	}
	return "tdesktop"
}

func (r *Router) langpackGetLangPack(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	var reqPack, langCode string
	var isLegacy bool
	switch in := req.(type) {
	case *tl.LangpackGetLangPackRequest:
		reqPack = in.LangPack
		langCode = in.LangCode
	case *tl.LegacyLangpackGetLangPackRequest:
		isLegacy = true
		langCode = in.LangCode
	}
	effPack := resolveEffectiveLangPack(sc, reqPack, isLegacy)
	if pk := langpack.GetPack(effPack, langCode); pk != nil {
		return &tl.LangPackDifference{
			LangCode:    langCode,
			FromVersion: 0,
			Version:     langpack.Version,
			Strings:     pk.Strings,
		}, nil
	}
	return &tl.LangPackDifference{
		LangCode:    langCode,
		FromVersion: 0,
		Version:     langpack.Version,
	}, nil
}

func (r *Router) langpackGetLanguages(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	var reqPack string
	var isLegacy bool
	switch in := req.(type) {
	case *tl.LangpackGetLanguagesRequest:
		reqPack = in.LangPack
	case *tl.LegacyLangpackGetLanguagesRequest:
		isLegacy = true
	}
	effPack := resolveEffectiveLangPack(sc, reqPack, isLegacy)
	return &tl.VectorObject[tl.LangPackLanguageClass]{Items: langpack.Languages(effPack)}, nil
}

func (r *Router) langpackGetLanguage(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.LangpackGetLanguageRequest)
	effPack := resolveEffectiveLangPack(sc, in.LangPack, false)
	langs := langpack.Languages(effPack)
	normCode := langpack.NormalizeCode(in.LangCode)
	for _, l := range langs {
		if ll, ok := l.(*tl.LangPackLanguage); ok && ll.LangCode == normCode {
			cp := *ll
			if strings.TrimSpace(in.LangCode) != "" {
				cp.LangCode = strings.TrimSpace(in.LangCode)
			}
			return &cp, nil
		}
	}
	return langs[0], nil
}

func (r *Router) langpackGetStrings(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	var reqPack, langCode string
	var keys []string
	var isLegacy bool
	switch in := req.(type) {
	case *tl.LangpackGetStringsRequest:
		reqPack = in.LangPack
		langCode = in.LangCode
		keys = in.Keys
	case *tl.LegacyLangpackGetStringsRequest:
		isLegacy = true
		langCode = in.LangCode
		keys = in.Keys
	}
	if langCode == "" && sc != nil {
		langCode = sc.LangCode
	}
	effPack := resolveEffectiveLangPack(sc, reqPack, isLegacy)
	pk := langpack.GetPack(effPack, langCode)
	out := make([]tl.LangPackStringClass, 0, len(keys))
	for _, k := range keys {
		if pk != nil {
			if entry, ok := pk.ByKey[k]; ok {
				out = append(out, entry)
				continue
			}
		}
		out = append(out, &tl.LangPackStringDeleted{Key: k})
	}
	return &tl.VectorObject[tl.LangPackStringClass]{Items: out}, nil
}

func (r *Router) langpackGetDifference(_ context.Context, sc *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.LangpackGetDifferenceRequest)
	effPack := resolveEffectiveLangPack(sc, in.LangPack, false)
	if in.FromVersion < langpack.Version {
		if pk := langpack.GetPack(effPack, in.LangCode); pk != nil {
			return &tl.LangPackDifference{
				LangCode:    in.LangCode,
				FromVersion: in.FromVersion,
				Version:     langpack.Version,
				Strings:     pk.Strings,
			}, nil
		}
	}
	return &tl.LangPackDifference{
		LangCode:    in.LangCode,
		FromVersion: in.FromVersion,
		Version:     langpack.Version,
		Strings:     nil,
	}, nil
}
