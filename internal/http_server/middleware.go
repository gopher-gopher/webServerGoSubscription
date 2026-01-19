package http_server

import (
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"
)

func HttpMiddleware(entry *logrus.Logger, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entry.Log(logrus.InfoLevel,
			fmt.Sprintf("Handling request: %s, Ip=%s, Method=%s",
				r.URL.Path, r.RemoteAddr, r.Method))
		handler.ServeHTTP(w, r)
	})
}
