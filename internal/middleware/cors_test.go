package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSAllowsConfiguredOrigin(t *testing.T) {
	handler := CORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), "https://frontend.example")
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Origin", "https://frontend.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "https://frontend.example" {
		t.Fatalf("Access-Control-Allow-Origin = %q", got)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestCORSAllowsProjectVercelDeployments(t *testing.T) {
	origins := []string{
		"https://uttc-hackathon-frontend.vercel.app",
		"https://uttc-hackathon-frontend-git-hackathon-frontend-caspicalex.vercel.app",
		"https://uttc-hackathon-frontend-a1b2c3-caspicalex.vercel.app",
	}
	for _, origin := range origins {
		t.Run(origin, func(t *testing.T) {
			handler := CORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}), "")
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Origin", origin)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if got := response.Header().Get("Access-Control-Allow-Origin"); got != origin {
				t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, origin)
			}
		})
	}
}

func TestCORSRejectsOriginsOutsideProjectVercelDeployments(t *testing.T) {
	origins := []string{
		"https://other-project.vercel.app",
		"https://uttc-hackathon-frontend.attacker.vercel.app",
		"http://uttc-hackathon-frontend-git-hackathon-frontend-caspicalex.vercel.app",
		"https://uttc-hackathon-frontend-git-hackathon-frontend-caspicalex.vercel.app:8443",
	}
	for _, origin := range origins {
		t.Run(origin, func(t *testing.T) {
			handler := CORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}), "")
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Origin", origin)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
				t.Fatalf("Access-Control-Allow-Origin = %q, want empty", got)
			}
		})
	}
}

func TestCORSPreflightReturnsNoContent(t *testing.T) {
	handler := CORS(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler called for preflight request")
	}), "https://frontend.example")
	request := httptest.NewRequest(http.MethodOptions, "/", nil)
	request.Header.Set("Origin", "https://frontend.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if got, want := response.Header().Get("Access-Control-Allow-Methods"), "GET, POST, PUT, PATCH, DELETE, OPTIONS"; got != want {
		t.Fatalf("Access-Control-Allow-Methods = %q, want %q", got, want)
	}
}
