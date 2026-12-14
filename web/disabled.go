//go:build !dashboard

// Package web optionally embeds the locally built dashboard.
package web

import "net/http"

func Serve(http.ResponseWriter, *http.Request) bool { return false }

const Embedded = false
