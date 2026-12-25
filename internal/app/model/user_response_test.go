package model

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewUserResponse(t *testing.T) {
	u := &User{BaseDBColumns: BaseDBColumns{ID: uuid.Must(uuid.NewV7()), OrderNo: 42}, Username: "alice", Password: "must-not-leak", Email: "alice@example.com", FName: "Alice", MName: "M", LName: "Example"}
	want := UserResponse{ID: u.ID.String(), OrderNo: u.OrderNo, Username: u.Username, Email: u.Email, FName: u.FName, MName: u.MName, LName: u.LName}
	got := NewUserResponse(u)
	require.Equal(t, want, got)

	payload, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"`+u.ID.String()+`","order_no":42,"username":"alice","email":"alice@example.com","first_name":"Alice","middle_name":"M","last_name":"Example"}`, string(payload))
	require.NotContains(t, string(payload), "must-not-leak")
}
