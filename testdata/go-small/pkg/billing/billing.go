package billing

func IsValid(user string) bool {
	return user != ""
}

func Charge(amount int) int {
	return amount
}
