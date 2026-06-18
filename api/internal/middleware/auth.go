package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/model"
)

const claimsKey = "user_claims"

func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookie, err := c.Cookie("access_token")
		if err != nil {
			c.Next()
			return
		}
		claims, err := model.ValidateToken(string(cfg.JWTSecret), cookie)
		if err != nil {
			rc, err := c.Cookie("refresh_token")
			if err != nil {
				c.Next()
				return
			}
			rclaims, err := model.ValidateToken(string(cfg.JWTSecret), rc)
			if err != nil {
				c.Next()
				return
			}
			pair, err := model.GenerateTokens(string(cfg.JWTSecret), rclaims.UserID, rclaims.Username, rclaims.Role)
			if err != nil {
				c.Next()
				return
			}
			SetTokenCookies(c, pair, c.Request.TLS != nil || strings.HasPrefix(c.GetHeader("X-Forwarded-Proto"), "https"))
			claims = rclaims
		}
		c.Set(claimsKey, claims)
		c.Next()
	}
}

func SetTokenCookies(c *gin.Context, pair *model.TokenPair, secure bool) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("access_token", pair.AccessToken, 900, "/", "", secure, true)
	c.SetCookie("refresh_token", pair.RefreshToken, 604800, "/", "", secure, true)
}

func ClearTokenCookies(c *gin.Context) {
	c.SetCookie("access_token", "", -1, "/", "", false, true)
	c.SetCookie("refresh_token", "", -1, "/", "", false, true)
}

func GetClaims(c *gin.Context) *model.Claims {
	v, ok := c.Get(claimsKey)
	if !ok {
		return nil
	}
	claims, _ := v.(*model.Claims)
	return claims
}

func RequireLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if GetClaims(c) == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "login required"},
			})
			return
		}
		c.Next()
	}
}

func RequireRole(minRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{"code": "UNAUTHORIZED", "message": "login required"},
			})
			return
		}
		if !model.RoleAtLeast(claims.Role, minRole) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{"code": "FORBIDDEN", "message": minRole + " required"},
			})
			return
		}
		c.Next()
	}
}

func SetClaimsForTest(c *gin.Context, claims *model.Claims) {
	c.Set(claimsKey, claims)
}
