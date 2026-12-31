package login

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

type sealed struct {
	Purpose string
	Expires time.Time
	Values  []string
}

func seal(key string, content sealed) (string, error) {
	text, err := json.Marshal(content)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(text) + "." + base64.RawURLEncoding.EncodeToString(sign(key, text)), nil
}

func open(key, purpose, value string, now time.Time) ([]string, bool) {
	encodedText, encodedSignature, _ := strings.Cut(value, ".")
	text, err := base64.RawURLEncoding.DecodeString(encodedText)
	if err != nil {
		return nil, false
	}
	signature, err := base64.RawURLEncoding.DecodeString(encodedSignature)
	if err != nil || !hmac.Equal(signature, sign(key, text)) {
		return nil, false
	}
	var content sealed
	if err := json.Unmarshal(text, &content); err != nil {
		return nil, false
	}
	return content.Values, content.Purpose == purpose && now.Before(content.Expires)
}

func sign(key string, text []byte) []byte {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write(text)
	return mac.Sum(nil)
}
