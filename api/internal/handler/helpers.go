package handler

import (
	"database/sql"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(c *gin.Context, status int, v interface{}) {
	if v == nil {
		c.JSON(status, gin.H{})
		return
	}
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Slice && val.IsNil() {
		c.JSON(status, reflect.MakeSlice(val.Type(), 0, 0).Interface())
		return
	}
	c.JSON(status, v)
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": APIError{Code: code, Message: message}})
}

func writeBadRequest(c *gin.Context, message string) {
	writeError(c, http.StatusBadRequest, "BAD_REQUEST", message)
}

func writeUnauthorized(c *gin.Context, message string) {
	writeError(c, http.StatusUnauthorized, "UNAUTHORIZED", message)
}

func writeForbidden(c *gin.Context, message string) {
	writeError(c, http.StatusForbidden, "FORBIDDEN", message)
}

func writeNotFound(c *gin.Context, message string) {
	writeError(c, http.StatusNotFound, "NOT_FOUND", message)
}

func writeConflict(c *gin.Context, message string) {
	writeError(c, http.StatusConflict, "CONFLICT", message)
}

func writeInternal(c *gin.Context, message string) {
	writeError(c, http.StatusInternalServerError, "INTERNAL", message)
}

func slugify(title string) string {
	s := stringsToLower(title)
	s = replaceSpaces(s, '-')
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-' {
			result = append(result, ch)
		}
	}
	return string(result)
}

func stringsToLower(s string) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}

func replaceSpaces(s string, sep byte) string {
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			b[i] = sep
		} else {
			b[i] = s[i]
		}
	}
	return string(b)
}

func getSetting(db *sql.DB, key string) (string, error) {
	var v string
	err := db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&v)
	return v, err
}

func boolSetting(db *sql.DB, key string, def bool) bool {
	v, err := getSetting(db, key)
	if err != nil {
		return def
	}
	return v == "true" || v == "1"
}
