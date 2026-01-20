package utils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/subhashcfa/internals/modals"
)

type JwtPayload struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(user *modals.User) (string, error) {

	claims := JwtPayload{
		UserID: user.ID.Hex(),
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	fmt.Println("user", claims)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte("SECRET_KEY"))
	if err != nil {
		return "", err
	}

	fmt.Println("tokenString", tokenString)

	return tokenString, nil
}

var jwtSecret = []byte("SECRET_KEY")

func VerifyToken(tokenString string) (*JwtPayload, error) {

	token, err := jwt.ParseWithClaims(
		tokenString,
		&JwtPayload{},
		func(token *jwt.Token) (interface{}, error) {

			// ✅ Ensure correct signing method
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}

			return jwtSecret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*JwtPayload)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}
