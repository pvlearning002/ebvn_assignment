package intergrationtest_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pvlearning002/ebvn_assignment/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type userResponse struct {
	ID       string `json:"id"`
	OrderNo  int    `json:"order_no"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FName    string `json:"first_name"`
	MName    string `json:"middle_name"`
	LName    string `json:"last_name"`
}

type apiErrorResponse struct {
	Title   string `json:"error_title"`
	Message string `json:"message"`
}

func sendUserRegisterRequest(engine interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(recorder, request)
	return recorder
}

func TestRegisterUser_Integration(t *testing.T) {
	t.Run("registers a user and omits password", func(t *testing.T) {
		_, engine, _, paths, _ := setupIntegrationAPI(t)
		recorder := sendUserRegisterRequest(engine, paths.PathPostUserRegister, `{"username":"alice","password":"secret","email":"alice@example.com","first_name":"Alice","middle_name":"M","last_name":"Example"}`)

		require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
		var got userResponse
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
		assert.NotEmpty(t, got.ID)
		assert.Greater(t, got.OrderNo, 0)
		assert.Equal(t, "alice", got.Username)
		assert.Equal(t, "alice@example.com", got.Email)
		assert.Equal(t, "Alice", got.FName)
		assert.Equal(t, "M", got.MName)
		assert.Equal(t, "Example", got.LName)
		assert.NotContains(t, recorder.Body.String(), "secret")
	})

	t.Run("rejects invalid input", func(t *testing.T) {
		_, engine, _, paths, _ := setupIntegrationAPI(t)
		recorder := sendUserRegisterRequest(engine, paths.PathPostUserRegister, `{"username":"alice","password":"x"}`)

		assert.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		var got apiErrorResponse
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
		assert.NotEmpty(t, got.Title)
		assert.NotEmpty(t, got.Message)
	})

	t.Run("rejects duplicate username", func(t *testing.T) {
		_, engine, _, paths, _ := setupIntegrationAPI(t)
		first := sendUserRegisterRequest(engine, paths.PathPostUserRegister, `{"username":"alice","password":"secret","email":"alice@example.com"}`)
		require.Equal(t, http.StatusOK, first.Code, first.Body.String())

		duplicate := sendUserRegisterRequest(engine, paths.PathPostUserRegister, `{"username":"alice","password":"other","email":"other@example.com"}`)
		assert.Equal(t, http.StatusConflict, duplicate.Code, duplicate.Body.String())
		var got apiErrorResponse
		require.NoError(t, json.Unmarshal(duplicate.Body.Bytes(), &got))
		assert.Equal(t, "username already exists", got.Message)
	})
}

func TestGetSelfInfo_Integration(t *testing.T) {
	_, engine, cfg, paths, _ := setupIntegrationAPI(t)
	registered := sendUserRegisterRequest(engine, paths.PathPostUserRegister, `{"username":"alice","password":"secret","email":"alice@example.com"}`)
	require.Equal(t, http.StatusOK, registered.Code, registered.Body.String())

	var user userResponse
	require.NoError(t, json.Unmarshal(registered.Body.Bytes(), &user))

	generator, err := utils.NewJwtGeneratorUtils(cfg.PrivateKeyPath)
	require.NoError(t, err)
	token, err := generator.GenerateJWT(jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	require.NoError(t, err)

	request := httptest.NewRequest(http.MethodGet, paths.PathGetSelfInfo, nil)
	request.Header.Set(cfg.AuthorizationHeader, "Bearer "+token)
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var got userResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, user.Username, got.Username)
	assert.NotContains(t, recorder.Body.String(), "secret")
}
