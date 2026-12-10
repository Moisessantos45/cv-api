package middleware

import (
	"crypto/rand"
	"cv_api/internal/shared/utils"
	"encoding/hex"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	reqIDPrefix  = initReqIDPrefix()
	reqIDCounter atomic.Uint64
)

func initReqIDPrefix() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:]) + "-"
}

func NextRequestID() string {
	n := reqIDCounter.Add(1)
	var buf [32]byte
	out := append(buf[:0], reqIDPrefix...)
	out = strconv.AppendUint(out, n, 36)
	return string(out)
}

func AuthMiddleware(maker *utils.PasetoMaker, rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		log.Printf("Starting AuthMiddleware for path: %s", c.FullPath())
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) < 7 || !strings.HasPrefix(authHeader, "Bearer ") {
			log.Printf("Invalid Authorization header")
			c.AbortWithStatusJSON(401, gin.H{"msg": "unauthorized"})
			return
		}

		token := strings.TrimSpace(authHeader[7:])
		if token == "" || len(token) < 20 {
			log.Printf("Invalid token length")
			c.AbortWithStatusJSON(401, gin.H{"msg": "unauthorized"})
			return
		}

		payload, err := maker.VerifyToken(token)
		if err != nil {
			log.Printf("Token verification failed")
			c.AbortWithStatusJSON(401, gin.H{"msg": "unauthorized"})
			return
		}

		c.Set("userID", payload.UserID)
		c.Set("payload", payload)
		c.Set("token", token)
		c.Next()
	}

}

func PreAuthMiddleware(rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, err := c.Cookie("pre_auth_session")
		if err != nil || sessionID == "" {
			c.AbortWithStatusJSON(401, gin.H{"msg": "sesión de pre-autenticación requerida"})
			return
		}

		key := fmt.Sprintf("preauth:%s", sessionID)
		vals, err := rd.HGetAll(c.Request.Context(), key).Result()
		if err != nil || len(vals) == 0 {
			c.AbortWithStatusJSON(401, gin.H{"msg": "sesión de pre-autenticación expirada o inválida"})
			return
		}

		authStage, ok := vals["auth_stage"]
		if !ok || authStage != "pending_2fa" {
			c.AbortWithStatusJSON(401, gin.H{"msg": "estado de autenticación inválido"})
			return
		}

		c.Set("pre_auth_session_id", sessionID)
		c.Next()
	}
}

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" {
			reqID = NextRequestID()
		}
		c.Set("RequestID", reqID)
		c.Writer.Header().Set("X-Request-ID", reqID)
		c.Next()
	}
}
