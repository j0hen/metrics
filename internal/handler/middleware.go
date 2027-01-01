package handler

import (
	"net/http"
	"strings"
)

func checks(next http.Handler) http.Handler {
	// Только POST-запросы разрешены
	return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			res.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if req.Header.Get(`Content-Type`) != strings.ToLower(`text/plain`) {
			res.WriteHeader(http.StatusBadRequest)
			res.Write([]byte("Only text/plain content-type supported"))
			return
		}

		next.ServeHTTP(res, req)
	})
}
