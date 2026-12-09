package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

func CORS(next http.Handler, frontendOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && isAllowedOrigin(origin, frontendOrigin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isAllowedOrigin(origin, frontendOrigin string) bool {
	if origin == frontendOrigin {
		return true
	}

	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil ||
		parsed.Host == "" || parsed.Port() != "" || parsed.Path != "" ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}

	host := strings.ToLower(parsed.Hostname())
	const projectHost = "uttc-hackathon-frontend"
	const vercelSuffix = ".vercel.app"
	if host == projectHost+vercelSuffix {
		return true
	}
	if !strings.HasPrefix(host, projectHost+"-") || !strings.HasSuffix(host, vercelSuffix) {
		return false
	}

	deploymentName := strings.TrimSuffix(strings.TrimPrefix(host, projectHost+"-"), vercelSuffix)
	return deploymentName != "" && !strings.Contains(deploymentName, ".")
}
