package web_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/O-Marsters-1997/command-center/apps/server/internal/web"
)

func TestAllowHosts(t *testing.T) {
	t.Parallel()

	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := web.AllowHosts("cc.tail1234.ts.net", ok)

	tests := []struct {
		host string
		want int
	}{
		{host: "localhost", want: http.StatusNoContent},
		{host: "localhost:5173", want: http.StatusNoContent},
		{host: "LOCALHOST:7777", want: http.StatusNoContent},
		{host: "127.0.0.1:7777", want: http.StatusNoContent},
		{host: "127.0.0.1", want: http.StatusNoContent},
		{host: "[::1]:7777", want: http.StatusNoContent},
		{host: "[::1]", want: http.StatusNoContent},
		{host: "cc.tail1234.ts.net", want: http.StatusNoContent},
		{host: "cc.tail1234.ts.net:443", want: http.StatusNoContent},
		{host: "evil.example", want: http.StatusMisdirectedRequest},
		{host: "evil.example:7777", want: http.StatusMisdirectedRequest},
		{host: "localhost.evil.example", want: http.StatusMisdirectedRequest},
		{host: "127.0.0.2:7777", want: http.StatusMisdirectedRequest},
		{host: "", want: http.StatusMisdirectedRequest},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
			req.Host = tt.host
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Errorf("AllowHosts(Host %q) status = %d, want %d", tt.host, rec.Code, tt.want)
			}
		})
	}

	t.Run("no domain configured allows only loopback", func(t *testing.T) {
		t.Parallel()
		for host, want := range map[string]int{
			"127.0.0.1:7777": http.StatusNoContent, "cc.tail1234.ts.net": http.StatusMisdirectedRequest,
		} {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = host
			rec := httptest.NewRecorder()
			web.AllowHosts("", ok).ServeHTTP(rec, req)
			if rec.Code != want {
				t.Errorf("AllowHosts(\"\") with Host %q status = %d, want %d", host, rec.Code, want)
			}
		}
	})
}
