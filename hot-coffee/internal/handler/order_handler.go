package handler

import "net/http"

type OrderHandler struct {
	BaseDir string
}

func (in *OrderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
}
