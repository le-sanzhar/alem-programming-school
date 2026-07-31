package handler

import "net/http"

type ReportsHandler struct {
	BaseDir string
}

func (in *ReportsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
}
