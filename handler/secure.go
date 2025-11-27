package handlers

import (
	"encoding/json"
	"net/http"
)

// ProfileHandlerStd is an alternative net/http handler kept for compatibility/testing.
// The project uses Gin handlers (see `handler/profile.go`) so this is not used by the router.
func ProfileHandlerStd(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"message": "This is a protected profile endpoint (net/http)",
	})
}
