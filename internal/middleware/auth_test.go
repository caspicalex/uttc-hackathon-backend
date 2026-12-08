package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"uttc/hackathon/internal/model"
)

type testAuthenticator struct {
	user  model.User
	err   error
	token string
	calls int
}

func (a *testAuthenticator) AuthenticateUserUsecase(_ context.Context, token string) (model.User, error) {
	a.calls++
	if token != a.token {
		return model.User{}, model.ErrUnauthorized
	}
	return a.user, a.err
}

func TestRequireAuthRejectsMissingToken(t *testing.T) {
	authenticator := &testAuthenticator{token: "valid"}
	handler := RequireAuth(authenticator, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler called without a token")
	}))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
	if authenticator.calls != 0 {
		t.Fatalf("authentication calls = %d, want 0", authenticator.calls)
	}
}

func TestRequireAuthAddsAuthenticatedUserToContext(t *testing.T) {
	want := model.User{ID: "user-1", Username: "buyer"}
	authenticator := &testAuthenticator{user: want, token: "valid"}
	handler := RequireAuth(authenticator, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := UserFromContext(r.Context())
		if !ok || got.ID != want.ID {
			t.Errorf("user from context = (%+v, %t), want (%+v, true)", got, ok, want)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer valid")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
}

func TestRequireAuthReturnsServerErrorWhenAuthenticationFailsInternally(t *testing.T) {
	authenticator := &testAuthenticator{token: "valid", err: errors.New("database unavailable")}
	handler := RequireAuth(authenticator, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler called after an internal authentication error")
	}))
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer valid")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
