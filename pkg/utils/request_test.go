package utils

import (
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pvlearning002/ebvn_assignment/internal/config"
	"github.com/stretchr/testify/require"
)

func TestRequestUtils_Bind(t *testing.T) {
	gin.SetMode(gin.TestMode)
	request := NewRequestUtils(config.Config{}, config.ConfigError{})
	type input struct {
		Name string `json:"name" uri:"name" form:"name" header:"X-Name" binding:"required"`
	}

	tests := []struct {
		name  string
		bind  func(*gin.Context, any) error
		setup func(*gin.Context)
	}{
		{"body", request.BindBody, func(c *gin.Context) {
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"alice"}`))
		}},
		{"uri", request.BindUri, func(c *gin.Context) {
			c.Params = gin.Params{{Key: "name", Value: "alice"}}
		}},
		{"query", request.BindQuery, func(c *gin.Context) {
			c.Request = httptest.NewRequest(http.MethodGet, "/?name=alice", nil)
		}},
		{"header", request.BindHeader, func(c *gin.Context) {
			c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
			c.Request.Header.Set("X-Name", "alice")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			tc.setup(ctx)
			var got input
			require.NoError(t, tc.bind(ctx, &got))
			require.Equal(t, "alice", got.Name)
		})
	}

	t.Run("invalid body", func(t *testing.T) {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{"))
		require.Error(t, request.BindBody(ctx, &input{}))
	})
}

func TestRequestUtils_GetIdFromRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub"}
	cfgErr := config.ConfigError{ErrorTitle: "Error", ErrorAuthHeaderMissing: "missing claims", ErrorJWTInvalid: "invalid token"}
	request := NewRequestUtils(cfg, cfgErr)
	userID := uuid.New()
	tests := []struct {
		name      string
		claims    any
		setClaims bool
		wantID    uuid.UUID
		wantError string
		wantBody  string
	}{
		{name: "missing claims", wantError: "authentication claims are missing", wantBody: `{"error_title":"Error","message":"missing claims"}`},
		{name: "wrong claims type", setClaims: true, claims: "invalid", wantError: "invalid JWT claims", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "missing id", setClaims: true, claims: jwt.MapClaims{}, wantError: "invalid Id claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "wrong id type", setClaims: true, claims: jwt.MapClaims{"sub": 1}, wantError: "invalid Id claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "invalid uuid", setClaims: true, claims: jwt.MapClaims{"sub": "bad"}, wantError: "invalid UUID length", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "string id", setClaims: true, claims: jwt.MapClaims{"sub": userID.String()}, wantID: userID},
		{name: "uuid id", setClaims: true, claims: jwt.MapClaims{"sub": userID}, wantID: userID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			if tc.setClaims {
				ctx.Set(cfg.ClaimsKey, tc.claims)
			}
			got, err := request.GetUserIdFromRequest(ctx)
			require.Equal(t, tc.wantID, got)
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
				require.True(t, ctx.IsAborted())
				require.JSONEq(t, tc.wantBody, recorder.Body.String())
			} else {
				require.NoError(t, err)
				require.False(t, ctx.IsAborted())
			}
		})
	}
}

func TestRequestUtils_GetUserOrderFromRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserOrderKey: "order"}
	cfgErr := config.ConfigError{ErrorTitle: "Error", ErrorAuthHeaderMissing: "missing claims", ErrorJWTInvalid: "invalid token"}
	request := NewRequestUtils(cfg, cfgErr)
	tests := []struct {
		name      string
		claims    any
		setClaims bool
		wantOrder int
		wantError string
		wantBody  string
	}{
		{name: "missing claims", wantError: "authentication claims are missing", wantBody: `{"error_title":"Error","message":"missing claims"}`},
		{name: "wrong claims type", setClaims: true, claims: "invalid", wantError: "invalid JWT claims", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "missing order", setClaims: true, claims: jwt.MapClaims{}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "wrong order type", setClaims: true, claims: jwt.MapClaims{"order": true}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "numeric JWT order", setClaims: true, claims: jwt.MapClaims{"order": float64(1)}, wantOrder: 1},
		{name: "fractional order", setClaims: true, claims: jwt.MapClaims{"order": 1.5}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "overflowing order", setClaims: true, claims: jwt.MapClaims{"order": math.MaxFloat64}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "infinite order", setClaims: true, claims: jwt.MapClaims{"order": math.Inf(1)}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "NaN order", setClaims: true, claims: jwt.MapClaims{"order": math.NaN()}, wantError: "invalid order claim", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "invalid string order", setClaims: true, claims: jwt.MapClaims{"order": "bad"}, wantError: "invalid syntax", wantBody: `{"error_title":"Error","message":"invalid token"}`},
		{name: "integer order", setClaims: true, claims: jwt.MapClaims{"order": 7}, wantOrder: 7},
		{name: "string order", setClaims: true, claims: jwt.MapClaims{"order": "42"}, wantOrder: 42},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			if tc.setClaims {
				ctx.Set(cfg.ClaimsKey, tc.claims)
			}
			got, err := request.GetUserOrderFromRequest(ctx)
			require.Equal(t, tc.wantOrder, got)
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				require.Equal(t, http.StatusUnauthorized, recorder.Code)
				require.True(t, ctx.IsAborted())
				require.JSONEq(t, tc.wantBody, recorder.Body.String())
			} else {
				require.NoError(t, err)
				require.False(t, ctx.IsAborted())
			}
		})
	}
}

func TestRequestUtils_BindInputFromRequestWithAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cfg := config.Config{ClaimsKey: "claims", UserIDKey: "sub", UserOrderKey: "order"}
	request := NewRequestUtils(cfg, config.ConfigError{})
	userID := uuid.New()
	bindErr := errors.New("binding failed")
	bind := func(_ *gin.Context, obj any) error {
		input := obj.(*map[string]any)
		(*input)["name"] = "alice"
		return nil
	}
	tests := []struct {
		name      string
		binder    BindType
		claims    any
		setClaims bool
		wantID    uuid.UUID
		wantOrder int
		wantError string
	}{
		{name: "nil binder", wantError: "request binder is nil"},
		{name: "binding error", binder: func(*gin.Context, any) error { return bindErr }, wantError: bindErr.Error()},
		{name: "missing claims", binder: bind, wantError: "authentication claims are missing"},
		{name: "wrong claims type", binder: bind, setClaims: true, claims: "invalid", wantError: "invalid JWT claims"},
		{name: "missing id", binder: bind, setClaims: true, claims: jwt.MapClaims{}, wantError: "invalid Id claim"},
		{name: "missing order", binder: bind, setClaims: true, claims: jwt.MapClaims{"sub": userID.String()}, wantID: uuid.Nil, wantError: "invalid order claim"},
		{name: "wrong id type", binder: bind, setClaims: true, claims: jwt.MapClaims{"sub": 1}, wantError: "invalid Id claim"},
		{name: "invalid uuid", binder: bind, setClaims: true, claims: jwt.MapClaims{"sub": "bad"}, wantError: "invalid UUID length"},
		{name: "string id", binder: bind, setClaims: true, claims: jwt.MapClaims{"sub": userID.String(), "order": 7}, wantID: userID, wantOrder: 7},
		{name: "uuid id", binder: bind, setClaims: true, claims: jwt.MapClaims{"sub": userID, "order": "42"}, wantID: userID, wantOrder: 42},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			if tc.setClaims {
				ctx.Set(cfg.ClaimsKey, tc.claims)
			}
			input := map[string]any{}
			got, id, order, err := request.BindInputFromRequestWithAuth(ctx, &input, tc.binder)
			require.Equal(t, tc.wantID, id)
			require.Equal(t, tc.wantOrder, order)
			if tc.wantError != "" {
				require.ErrorContains(t, err, tc.wantError)
				require.Nil(t, got)
			} else {
				require.NoError(t, err)
				require.Equal(t, &map[string]any{"name": "alice"}, got)
			}
		})
	}
}
