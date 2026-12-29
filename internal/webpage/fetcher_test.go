package webpage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hxc1818/margeleT_Server/pkg/tl"
)

func TestFetchOpenGraphWebPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><head>
			<title>Fallback Title</title>
			<meta property="og:site_name" content="MargeleT Docs">
			<meta property="og:title" content="Layer 237 Guide">
			<meta property="og:description" content="Complete MTProto 2.0 server overview">
		</head><body>ok</body></html>`))
	}))
	defer srv.Close()

	res := Fetch(context.Background(), srv.URL+"/guide")
	wp, ok := res.(*tl.WebPage)
	if !ok {
		t.Fatalf("expected *tl.WebPage, got %T", res)
	}
	if wp.Title == nil || *wp.Title != "Layer 237 Guide" {
		t.Fatalf("unexpected title: %v", wp.Title)
	}
	if wp.Description == nil || *wp.Description != "Complete MTProto 2.0 server overview" {
		t.Fatalf("unexpected description: %v", wp.Description)
	}
	if wp.SiteName == nil || *wp.SiteName != "MargeleT Docs" {
		t.Fatalf("unexpected site_name: %v", wp.SiteName)
	}
}
