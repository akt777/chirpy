package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	currentTime := time.Now().UTC()
	expiration := currentTime.Add(expiresIn)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: "chirpy",
		IssuedAt: jwt.NewNumericDate(currentTime),
		ExpiresAt: jwt.NewNumericDate(expiration),
		Subject: userID.String(),
	})
	str, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return str, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token)(interface{}, error){
		return []byte(tokenSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	if !token.Valid {
		return uuid.Nil, errors.New("Invalid token")
	}
	if claims.Issuer != "chirpy" {
		return uuid.Nil, errors.New("invalid issuer")
	}
	userIDstr := claims.Subject
	id, err := uuid.Parse(userIDstr)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func GetBearerToken(header http.Header) (string, error) {
	str := header.Get("Authorization")
	if str == "" {
		return "", errors.New("No values for Authorization")
	}
	if len(str) > 7 && strings.ToLower(str[:7]) == "bearer " {
    	str = strings.TrimSpace(str[7:])
	} else {
		return "", errors.New("invalid format for Bearer <token>")
	}
	return str, nil
}