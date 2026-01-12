package auth

import (
	"net/http"
	"errors"
	"strings"
)

func GetPolkaKey(header http.Header) (string, error) {
	str := header.Get("Authorization")
	if str == "" {
		return "", errors.New("No values for Authorization")
	}
	if len(str) > 7 && strings.ToLower(str[:7]) == "apikey " {
    	str = strings.TrimSpace(str[7:])
	} else {
		return "", errors.New("invalid format for ApiKey <key>")
	}
	return str, nil
}