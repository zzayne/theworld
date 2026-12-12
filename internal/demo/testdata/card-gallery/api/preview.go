package api

import "net/http"

func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /previews/{id}", Preview)
	return mux
}

func Preview(w http.ResponseWriter, r *http.Request) {
	url := previews.Latest()
	http.Redirect(w, r, url, http.StatusFound)
}
