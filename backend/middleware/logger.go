package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// wrapper http.ResponseWriterをラップして、レスポンスのステータスコードを記録する
type wrapper struct {
	w          http.ResponseWriter
	StatusCode int
}

func (p *wrapper) Header() (h http.Header) {
	return p.w.Header()
}

func (p *wrapper) Write(b []byte) (n int, err error) {
	return p.w.Write(b)
}

func (p *wrapper) WriteHeader(statusCode int) {
	p.w.WriteHeader(statusCode)
	p.StatusCode = statusCode
}

func wrap(w http.ResponseWriter) *wrapper {
	return &wrapper{w: w}
}

// NewRequestLog
// リクエストコンテキストに格納されたログインスタンスを初期化設定するミドルウェアを返す
func NewRequestLog() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// レスポンスライターをラップする
			ww := wrap(w)

			// リクエストIDを生成する
			requestId := uuid.NewString()
			r.Header.Set("X-Request-Id", requestId)

			start := time.Now()

			// 新しいログインスタンスをセットして処理を継続
			next.ServeHTTP(ww, r)

			delay := time.Since(start)

			slog.Info(
				r.Method+" "+r.URL.Path,
				slog.String("requestId", requestId),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("statusCode", ww.StatusCode),
				slog.Int64("ms", delay.Milliseconds()),
			)
		})
	}
}
