package middleware

import (
	"log"
	"net/http"
	"time"

	config "myapp/internal/config/cors"

	stdlibmiddleware "github.com/nicklasjeppesen/going_internal/super/middleware"
	"github.com/nicklasjeppesen/going_internal/super/request"
)

// statusWriter remembers the status a handler answered with.
type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (writer *statusWriter) WriteHeader(statusCode int) {
	writer.statusCode = statusCode
	writer.ResponseWriter.WriteHeader(statusCode)
}

// LoggingMiddleware logs the status, method, path and time of each request.
func LoggingMiddleware(next request.Handler) request.Handler {
	return func(req *request.Requestbase) {
		start := time.Now()
		writer := &statusWriter{ResponseWriter: req.W, statusCode: http.StatusOK}
		req.W = writer
		next(req)
		log.Printf("Request: %d %s %s %s", writer.statusCode, req.R.Method, req.R.URL.Path, time.Since(start))
	}
}

// MiddlewareCors answers cross-origin requests from the origins in
// config/cors.
func MiddlewareCors(next request.Handler) request.Handler {
	return stdlibmiddleware.Cors(next, config.AllowedOrigins())
}
