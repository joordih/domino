package authserver

import "fmt"

const (
	defaultLoopbackHost = "127.0.0.1"
	defaultAuthPort     = 8787
	DefaultPollInterval = 2
)

func DefaultPublicURL() string {
	return loopbackURL(defaultAuthPort)
}

func LoopbackAddr(port int) string {
	return fmt.Sprintf("%s:%d", defaultLoopbackHost, port)
}

func loopbackURL(port int) string {
	return "http://" + LoopbackAddr(port)
}

func bindLoopbackAddr(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return defaultLoopbackHost + addr
	}
	return addr
}
