package model

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestBookmark_BeforeCreate(t *testing.T) {
	t.Run("generates ID", func(t *testing.T) {
		bookmark := &Bookmark{}
		require.NoError(t, bookmark.BeforeCreate(nil))
		require.NotEqual(t, uuid.Nil, bookmark.ID)
		require.Equal(t, uuid.Version(7), bookmark.ID.Version())
	})

	t.Run("returns UUID generation error", func(t *testing.T) {
		wantErr := errors.New("uuid v7 failed")
		previous := newUUIDV7
		newUUIDV7 = func() (uuid.UUID, error) { return uuid.Nil, wantErr }
		t.Cleanup(func() { newUUIDV7 = previous })

		bookmark := &Bookmark{}
		require.ErrorIs(t, bookmark.BeforeCreate(nil), wantErr)
		require.Equal(t, uuid.Nil, bookmark.ID)
	})
}

func TestBookmark_BeforeUpdate(t *testing.T) {
	require.NoError(t, (&Bookmark{}).BeforeUpdate(nil))
}
