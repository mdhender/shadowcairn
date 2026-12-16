package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDevSignInCreatesAPlayerAndRedirectsOnlyWithinTheSite(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.Get("/__dev/log-me-in/Ada@Example.com?returnTo=/reports").
		AssertRedirect("/reports").
		AssertAuthenticated()

	user, err := model.Query[models.User]().Where("email", "=", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("user not created: %v", err)
	}
	if _, err := model.Query[models.Account]().Where("user_id", "=", user.ID).First(client.Context()); err != nil {
		t.Fatalf("account not created: %v", err)
	}

	client.Get("/__dev/log-me-in/ada@example.com?returnTo=//evil.example/").AssertRedirect("/")
	client.Get("/__dev/log-me-in/ada@example.com?returnTo=https://evil.example/").AssertRedirect("/")

	if n, err := model.Query[models.User]().Where("email", "=", "ada@example.com").Count(client.Context()); err != nil || n != 1 {
		t.Fatalf("users for ada@example.com = %d, %v; want 1", n, err)
	}
}

func TestDevSignInIsMissingOutsideLocal(t *testing.T) {
	tests.New(t).Get("/__dev/log-me-in/ada@example.com").AssertNotFound().AssertGuest()
}
