//go:build !linux

package discovery

import "errors"

type Suggestion struct {
	Interface  string `json:"interface"`
	Prefix     string `json:"prefix"`
	Authorized bool   `json:"authorized"`
}

func Suggestions() ([]Suggestion, error) {
	return nil, errors.New("local interface suggestions are supported on Linux only; use explicit manual scope")
}
