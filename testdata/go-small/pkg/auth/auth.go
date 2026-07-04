package auth

import "github.com/jordih/domino/testdata/go-small/pkg/billing"

func Authenticate(user string) bool {
	return billing.IsValid(user)
}

func Token() string {
	return "token"
}
