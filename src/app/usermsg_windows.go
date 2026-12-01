//go:build windows

package main

import "net/http"

// writeUserError answers a request with err in userBody's shape.
func writeUserError(response http.ResponseWriter, status int, err error) {
	writeJSON(response, status, userBody(err))
}
