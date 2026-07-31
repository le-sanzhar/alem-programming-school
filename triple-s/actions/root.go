package actions

import (
	"fmt"
	"net/http"
)

type RootHandler struct{}

func (rt *RootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		fmt.Fprintln(w, "Object created successfully")
	case http.MethodPut:
		fmt.Fprintln(w, "Invalid operation: only GET method is allowed")
	case http.MethodDelete:
		fmt.Fprintln(w, "Invalid operation: only GET method is allowed")
	default:
		http.Error(w, "Method not supported", http.StatusMethodNotAllowed)
	}
}
