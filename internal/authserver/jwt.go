package authserver

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

func chatGPTAccountID(accessToken string) string {
	parts := strings.Split(accessToken, ".")
	if len(parts) < 2 {
		return ""
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return ""
	}
	if v, ok := claims["https://api.openai.com/auth.chatgpt_account_id"].(string); ok {
		return v
	}
	return ""
}
