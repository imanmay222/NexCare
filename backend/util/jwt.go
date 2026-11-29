package util

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	conn "nexcare/backend/config"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// GetSecretKey returns the JWT signing key at call time so .env variables loaded in main are respected.
func GetSecretKey() []byte {
	if secret := os.Getenv("JWT_SECRET_KEY"); secret != "" {
		return []byte(secret)
	}
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		return []byte(secret)
	}
	return []byte("nexcare__secret__key")
}

// SetAuthCookie writes an HTTP-only auth cookie configured for local HTTP or production HTTPS.
func SetAuthCookie(ctx *gin.Context, name string, value string, maxAge int) {
	cookieDomain := os.Getenv("COOKIE_DOMAIN")
	cookieSecure := os.Getenv("COOKIE_SECURE") == "true"
	if cookieSecure {
		ctx.SetSameSite(http.SameSiteNoneMode)
	} else {
		ctx.SetSameSite(http.SameSiteLaxMode)
	}
	ctx.SetCookie(name, value, maxAge, "/", cookieDomain, cookieSecure, true)
}

func GenerateJWT(userid string, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userid,
		"email":   email,
		"exp":     time.Now().Add(time.Minute * 15).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(GetSecretKey())
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func GenerateRefreshToken(userid string, email string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userid,
		"email":   email,
		"iat":     time.Now().Unix(),
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(GetSecretKey())
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// verifying  signature for the refresh-token
func VerifySignature(ctx *gin.Context, tokenString string) (string, string, error) {
	token, parseErr := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return GetSecretKey(), nil
	})

	if parseErr != nil || token == nil || !token.Valid {
		//delete the refresh-token from db (without overwriting parseErr)
		q1 := `delete from refresh_token where token=$1`
		if _, delErr := conn.DB.Exec(context.Background(), q1, tokenString); delErr != nil {
			fmt.Println("---->Refresh token couldn't be deleted from the db:", delErr)
		}
		if parseErr != nil {
			return "", "", parseErr
		}
		return "", "", errors.New("invalid or expired refresh token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		return "", "", errors.New("missing user_id in token claims")
	}
	email, ok := claims["email"].(string)
	if !ok || email == "" {
		return "", "", errors.New("missing email in token claims")
	}
	return userID, email, nil
}
