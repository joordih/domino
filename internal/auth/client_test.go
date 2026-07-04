package auth

import (
	"runtime"
	"testing"
)

func TestOpenBrowserWindowsUsesRundll32(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows only")
	}
	url := "https://example.com/oauth?client_id=a&redirect_uri=b"
	cmd := browserCommand(url)
	if cmd.Path == "" {
		t.Fatal("empty command path")
	}
	if len(cmd.Args) < 3 || cmd.Args[1] != "url.dll,FileProtocolHandler" || cmd.Args[2] != url {
		t.Fatalf("unexpected args: %v", cmd.Args)
	}
}
