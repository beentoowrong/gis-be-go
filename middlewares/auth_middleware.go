package middlewares

import (
	"golang-project/backend-gis/config"
	"net/http"
	"strings" // untuk manipulasi string

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte(config.GetEnv("JWT_SECRET", "secret_key"))

func authMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// ambil header Authorization dari request
		tokenString := ctx.GetHeader("Authorization")

		// jika token kosong, kembalikan respons 401 Unauthorized
		if tokenString == "" {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Token is required",
			})
			ctx.Abort() // hentikan request selanjutnya
			return
		}

		// Hapus prefix "Bearer" dari token
		// Header biasanya berbentuk "Bearer <token>"
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		// Buat struct untuk menampung klaim token
		claims := &jwt.RegisteredClaims{}

		// Parse token dan verifikasi tanda tangan dengan jwtKey
		token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
			// Kembalikan kunci rahasia untuk memverifikasi token
			return jwtKey, nil
		})

		// Jika token tidak valid atau terjadi error saat parsing
		if err != nil || !token.Valid {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthenticated",
			})

			ctx.Abort() // hentikan request
			return
		}

		// Simpan Klaim "sub" (username) kedalam context
		ctx.Set("username", claims.Subject)

		// lanjut ke handler berikutnya
		ctx.Next()
	}
}
