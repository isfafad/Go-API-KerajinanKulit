package middleware

import (
	"app/utils"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func AuthorizationUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Token is missing"))
		}

		// Handle format "Bearer <token>"
		var tokenString string
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = authHeader[7:]
		} else {
			tokenString = authHeader
		}

		token, err := jwt.ParseWithClaims(tokenString, &jwtCustomClaims{}, func(token *jwt.Token) (interface{}, error) {
			// mencegah serangan JWT "alg=none", tanp ini penyerang bisa mengirim token dengan alg: none dan melewati verifikasi secret key
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return getJWTSecret(), nil // secret key dari environment variable
		})

		if err != nil {
			return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid token"))
		}

		if claims, ok := token.Claims.(*jwtCustomClaims); ok && token.Valid {
			if claims.IsAdmin == false {
				// simpan info user ke context untuk digunakan di handler
				c.Set("user_id", claims.ID)
				c.Set("email", claims.Email)
				return next(c)
			} else {
				return c.JSON(http.StatusForbidden, utils.ErrorResponse("Permission denied: user only"))
			}
		}

		return c.JSON(http.StatusUnauthorized, utils.ErrorResponse("Invalid token"))
	}
}
