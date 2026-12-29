package rpc

import (
	"context"

	"github.com/hxc1818/margeleT_Server/pkg/mtproto/session"
	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

var builtInLanguages = []tl.LangPackLanguageClass{
	&tl.LangPackLanguage{
		Official:        true,
		Name:            "English",
		NativeName:      "English",
		LangCode:        "en",
		PluralCode:      "en",
		StringsCount:    1,
		TranslatedCount: 1,
		TranslationsUrl: "",
	},
	&tl.LangPackLanguage{
		Official:        true,
		Name:            "Chinese (Simplified)",
		NativeName:      "简体中文",
		LangCode:        "zh-hans",
		PluralCode:      "zh",
		StringsCount:    1,
		TranslatedCount: 1,
		TranslationsUrl: "",
	},
}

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

func (r *Router) langpackGetLangPack(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	var langCode string
	switch in := req.(type) {
	case *tl.LangpackGetLangPackRequest:
		langCode = in.LangCode
	case *tl.LegacyLangpackGetLangPackRequest:
		langCode = in.LangCode
	}
	return &tl.LangPackDifference{
		LangCode:    langCode,
		FromVersion: 0,
		Version:     1,
		Strings: []tl.LangPackStringClass{
			&tl.LangPackString{Key: "lng_app_name", Value: "margeleT"},
		},
	}, nil
}

func (r *Router) langpackGetLanguages(_ context.Context, _ *session.SessionContext, _ tl.Function) (tl.Object, error) {
	// Return Vector<LangPackLanguage> boxed via a Vector wrapper? Wait: tlgen expects Object.
	// Wait: langpack.getLanguages returns Vector<LangPackLanguage>, let's wrap it cleanly with VectorObject!
	return &tl.VectorObject[tl.LangPackLanguageClass]{Items: builtInLanguages}, nil
}

func (r *Router) langpackGetLanguage(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.LangpackGetLanguageRequest)
	for _, l := range builtInLanguages {
		if ll, ok := l.(*tl.LangPackLanguage); ok && ll.LangCode == in.LangCode {
			return ll, nil
		}
	}
	return builtInLanguages[0], nil
}

func (r *Router) langpackGetStrings(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	var keys []string
	switch in := req.(type) {
	case *tl.LangpackGetStringsRequest:
		keys = in.Keys
	case *tl.LegacyLangpackGetStringsRequest:
		keys = in.Keys
	}
	out := make([]tl.LangPackStringClass, 0, len(keys))
	for _, k := range keys {
		out = append(out, &tl.LangPackString{Key: k, Value: k})
	}
	return &tl.VectorObject[tl.LangPackStringClass]{Items: out}, nil
}

func (r *Router) langpackGetDifference(_ context.Context, _ *session.SessionContext, req tl.Function) (tl.Object, error) {
	in := req.(*tl.LangpackGetDifferenceRequest)
	return &tl.LangPackDifference{
		LangCode:    in.LangCode,
		FromVersion: in.FromVersion,
		Version:     in.FromVersion,
		Strings:     nil,
	}, nil
}
