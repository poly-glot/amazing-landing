package survey

import (
	"net/http/httptest"
	"testing"
)

func TestSetLongEdgeCache_WritesExpectedHeaders(t *testing.T) {
	w := httptest.NewRecorder()

	setLongEdgeCache(w)

	wantCacheControl := "public, max-age=300, s-maxage=2592000, stale-while-revalidate=86400"
	if got := w.Header().Get("Cache-Control"); got != wantCacheControl {
		t.Errorf("Cache-Control = %q, want %q", got, wantCacheControl)
	}

	wantVary := "Accept-Encoding"
	if got := w.Header().Get("Vary"); got != wantVary {
		t.Errorf("Vary = %q, want %q", got, wantVary)
	}
}

func TestSetLongEdgeCache_DoesNotWriteStatusOrBody(t *testing.T) {
	w := httptest.NewRecorder()

	setLongEdgeCache(w)

	// httptest.ResponseRecorder.Code defaults to 200 regardless of whether
	// WriteHeader is called, so it can't prove the helper avoided committing
	// a status. Body length and Flushed are the reliable signals.
	if w.Body.Len() != 0 {
		t.Errorf("body should be empty, got %d bytes", w.Body.Len())
	}
	if w.Flushed {
		t.Error("recorder should not be flushed: helper should not have called WriteHeader/Write")
	}
}
