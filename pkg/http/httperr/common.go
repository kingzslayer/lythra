package httperr

import "net/http"

var (
	BadRequest   = New("Invalid request", http.StatusBadRequest)
	Unauthorized = New("Unauthorized", http.StatusUnauthorized)
	Forbidden    = New("Forbidden", http.StatusForbidden)
	NotFound     = New("Not found", http.StatusNotFound)
)
