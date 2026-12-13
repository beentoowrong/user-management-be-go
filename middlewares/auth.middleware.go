package middlewares

import (
	"backend-api/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Ambil secret key dari env variable
// Jika tidak ada, gunakan default "secret key"

var jwtKey = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil header Authorization dari request
		tokenString := c.GetHeader("Authorization")

		// Jika token kosong, kembalikan respon 401 Unauthorized
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token is required",
			})
			c.Abort() // hentikan request selanjutnya
			return
		}

		// Hapus prefix "Bearer " dari Token
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		// buat struct untuk menampung klaim token
		claims := &jwt.RegisteredClaims{}

		// parse token dan verifikasi tanda tangan dengan jwtKey
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		// Jika tokennya tidak valid atau terjadi error saat parsing
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Token",
			})
			c.Abort()
			return
		}

		// Simpan Klaim "sub" (username) kedalam context
		c.Set("username", claims.Subject)

		// Lanjut ke Handler berikutnya
		c.Next()
	}
}
