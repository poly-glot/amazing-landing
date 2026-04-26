package survey

import "net/http"

// setLongEdgeCache writes the cache headers used by the public, read-only
// survey config endpoints. The intent is for Firebase Hosting (Fastly) to
// hold the response at the edge for 30 days, while browsers re-check every
// 5 minutes. Any 4xx/5xx response MUST NOT call this — a cached error
// would be served for 30 days.
//
// See docs/superpowers/specs/2026-04-26-cdn-cache-survey-endpoints-design.md
func setLongEdgeCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "public, max-age=300, s-maxage=2592000, stale-while-revalidate=86400")
	w.Header().Set("Vary", "Accept-Encoding")
}
