package utils

import (
	"errors"
	"net/http"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
)

func TestResponseUtils_AuthHeaderMissing(t *testing.T) {
	cfg := config.ConfigError{ErrorTitle: "Error", ErrorAuthHeaderMissing: "missing auth header"}
	got := NewResponseUtils(cfg).GetErrorAuthHeaderMissing()
	if want := (ResponseMessage{Title: cfg.ErrorTitle, Message: cfg.ErrorAuthHeaderMissing}); got != want {
		t.Fatalf("response = %#v, want %#v", got, want)
	}
}

func TestResponseUtils_UserNotFound(t *testing.T) {
	cfg := config.ConfigError{ErrorTitle: "Error", ErrorUserNotFound: "user not found"}
	got := NewResponseUtils(cfg).GetErrorUserNotFound()
	if want := (ResponseMessage{Title: cfg.ErrorTitle, Message: cfg.ErrorUserNotFound}); got != want {
		t.Fatalf("response = %#v, want %#v", got, want)
	}
}

func TestResponseUtils_LoginFailed(t *testing.T) {
	cfg := config.ConfigError{ErrorTitle: "Error", ErrorInvalidUsernameOrPassword: "invalid credentials"}
	code, got := NewResponseUtils(cfg).GetErrorLoginFailed()
	if code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", code, http.StatusUnauthorized)
	}
	if want := (ResponseMessage{Title: cfg.ErrorTitle, Message: cfg.ErrorInvalidUsernameOrPassword}); got != want {
		t.Fatalf("response = %#v, want %#v", got, want)
	}
}

func TestNewResponseUtils(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:          "Error",
		ErrorInternalServer: "internal server error",
		ErrorInvalidInput:   "invalid input",
	}

	got := NewResponseUtils(cfgError)
	if got == nil {
		t.Fatal("NewResponseUtils() returned nil")
	}
	if _, ok := got.(*responseUtils); !ok {
		t.Fatalf("NewResponseUtils() returned %T, want *responseUtils", got)
	}
}

func TestGetInputFieldError_NonValidationError(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:        "Error",
		ErrorInvalidInput: "invalid input",
	}
	utils := NewResponseUtils(cfgError)

	got := utils.GetInputFieldError(errors.New("bad request"))
	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorInvalidInput {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorInvalidInput)
	}
	if got.Details != nil {
		t.Errorf("Details = %#v, want nil", got.Details)
	}
}

func TestGetInputFieldError_ValidationErrors(t *testing.T) {
	type input struct {
		Email string `validate:"required,email"`
		Age   int    `validate:"gte=18"`
	}

	err := validator.New().Struct(input{Email: "not-an-email", Age: 16})
	if err == nil {
		t.Fatal("validator.Struct() returned nil, want validation errors")
	}

	cfgError := config.ConfigError{
		ErrorTitle:        "Error",
		ErrorInvalidInput: "invalid input",
	}
	got := NewResponseUtils(cfgError).GetInputFieldError(err)

	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorInvalidInput {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorInvalidInput)
	}

	details, ok := got.Details.([]string)
	if !ok {
		t.Fatalf("Details has type %T, want []string", got.Details)
	}
	want := []string{"Email is invalid (email)", "Age is invalid (gte)"}
	if len(details) != len(want) {
		t.Fatalf("Details = %#v, want %#v", details, want)
	}
	for i := range want {
		if details[i] != want[i] {
			t.Errorf("Details[%d] = %q, want %q", i, details[i], want[i])
		}
	}
}

func TestGetErrorInternalServer(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:          "Error",
		ErrorInternalServer: "internal server error",
	}
	got := NewResponseUtils(cfgError).GetErrorInternalServer()

	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorInternalServer {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorInternalServer)
	}
	if got.Details != nil {
		t.Errorf("Details = %#v, want nil", got.Details)
	}
}

func TestGetErrorInvalidInput(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:        "Error",
		ErrorInvalidInput: "invalid input",
	}
	got := NewResponseUtils(cfgError).GetErrorInvalidInput()

	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorInvalidInput {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorInvalidInput)
	}
	if got.Details != nil {
		t.Errorf("Details = %#v, want nil", got.Details)
	}
}

func TestGetErrorUrlNotFound(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:       "Error",
		ErrorUrlNotFound: "URL not found",
	}
	got := NewResponseUtils(cfgError).GetErrorUrlNotFound()

	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorUrlNotFound {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorUrlNotFound)
	}
	if got.Details != nil {
		t.Errorf("Details = %#v, want nil", got.Details)
	}
}

func TestGetErrorJWTInvalid(t *testing.T) {
	cfgError := config.ConfigError{ErrorTitle: "Error", ErrorJWTInvalid: "invalid token"}
	got := NewResponseUtils(cfgError).GetErrorJWTInvalid()
	want := ResponseMessage{Title: cfgError.ErrorTitle, Message: cfgError.ErrorJWTInvalid}
	if got != want {
		t.Errorf("response = %#v, want %#v", got, want)
	}
}

func TestGetErrorInvalidTokenFormat(t *testing.T) {
	cfgError := config.ConfigError{ErrorTitle: "Error", ErrorInvalidTokenFormat: "invalid token format"}
	got := NewResponseUtils(cfgError).GetErrorInvalidTokenFormat()
	want := ResponseMessage{Title: cfgError.ErrorTitle, Message: cfgError.ErrorInvalidTokenFormat}
	if got != want {
		t.Errorf("response = %#v, want %#v", got, want)
	}
}

func TestGetErrorHashFailed(t *testing.T) {
	cfgError := config.ConfigError{
		ErrorTitle:      "Error",
		ErrorHashFailed: "hash operation failed",
	}
	response := NewResponseUtils(cfgError).(*responseUtils)

	got := response.GetErrorHashFailed()
	if got.Title != cfgError.ErrorTitle {
		t.Errorf("Title = %q, want %q", got.Title, cfgError.ErrorTitle)
	}
	if got.Message != cfgError.ErrorHashFailed {
		t.Errorf("Message = %q, want %q", got.Message, cfgError.ErrorHashFailed)
	}
	if got.Details != nil {
		t.Errorf("Details = %#v, want nil", got.Details)
	}
}

func TestGetErrorDB(t *testing.T) {
	cfg := config.ConfigError{
		ErrorDBTitle: "Database error", ErrorDBNotDefined: "Database error not defined",
		ErrorDBUsernameExists: "username already exists", ErrorDBEmailExists: "email already exists",
		ErrorDBRecordNotFound:               "record not found",
		ErrorDBDuplicateKeyValue:            "duplicate key value violates unique constraint",
		ErrorDBBookmarksUserIdUrlKey:        "bookmarks_user_id_url_key",
		ErrorDBMsgDuplicateKeyValueBookmark: "This link is exist",
	}
	tests := []struct {
		name    string
		err     error
		code    int
		message string
	}{
		{"username duplicate, case insensitive", errors.New("ERROR: USERNAME ALREADY EXISTS"), 409, cfg.ErrorDBUsernameExists},
		{"email duplicate", errors.New("email already exists"), 409, cfg.ErrorDBEmailExists},
		{"bookmark duplicate url", errors.New("duplicate key value violates unique constraint \"bookmarks_user_id_url_key\""), 409, cfg.ErrorDBMsgDuplicateKeyValueBookmark},
		{"record not found", errors.New("record not found"), 404, cfg.ErrorDBRecordNotFound},
		{"unmapped database error", errors.New("connection refused"), 500, cfg.ErrorDBNotDefined},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, got := NewResponseUtils(cfg).GetErrorDB(tc.err)
			if code != tc.code {
				t.Errorf("status = %d, want %d", code, tc.code)
			}
			want := ResponseMessage{Title: cfg.ErrorDBTitle, Message: tc.message}
			if got != want {
				t.Errorf("response = %#v, want %#v", got, want)
			}
		})
	}
}
