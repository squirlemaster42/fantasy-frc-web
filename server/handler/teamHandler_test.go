package handler

import (
	"errors"
	"net/http"
	"testing"

	"uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"server/cache"
	"server/model"
	"server/model/mocks"
)

func TestHandleTeamScore(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodGet, "/team/score", "", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)

	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)

	h := &Handler{
		Stores: StorageGroup{
			UserStore: mockUserStore,
		},
	}

	err := h.HandleTeamScore(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleGetTeamScore(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/team/score", "teamNumber=254", "")

	mockTeamStore := mocks.NewMockTeamStore(t)

	mockTeamStore.On("GetScore", c.Request().Context(), "frc254").Return(map[string]int{"total": 42}, nil)
	mockTeamStore.On("GetMatchScores", c.Request().Context(), "frc254").Return([]model.MatchTeamScore{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			TeamStore: mockTeamStore,
		},
		Services: ServiceGroup{
			AvatarStore: &mockAvatarStore{color: cache.DefaultAvatarColor},
		},
	}

	err := h.HandleGetTeamScore(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleGetTeamScore_GetScoreError(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/team/score", "teamNumber=254", "")

	mockTeamStore := mocks.NewMockTeamStore(t)
	mockTeamStore.On("GetScore", c.Request().Context(), "frc254").Return(nil, errors.New("db down"))

	h := &Handler{Stores: StorageGroup{TeamStore: mockTeamStore}}

	err := h.HandleGetTeamScore(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestHandleGetTeamScore_GetMatchScoresError(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/team/score", "teamNumber=254", "")

	mockTeamStore := mocks.NewMockTeamStore(t)
	mockTeamStore.On("GetScore", c.Request().Context(), "frc254").Return(map[string]int{"total": 42}, nil)
	mockTeamStore.On("GetMatchScores", c.Request().Context(), "frc254").Return(nil, errors.New("db down"))

	h := &Handler{Stores: StorageGroup{TeamStore: mockTeamStore}}

	err := h.HandleGetTeamScore(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestAvatarColorForTeam(t *testing.T) {
	t.Run("returns default when store is nil", func(t *testing.T) {
		color := avatarColorForTeam(t.Context(), nil, "254")
		assert.Equal(t, cache.DefaultAvatarColor, color)
	})

	t.Run("returns default for non-numeric team", func(t *testing.T) {
		store := &mockAvatarStore{color: cache.DefaultAvatarColor}
		color := avatarColorForTeam(t.Context(), store, "abc")
		assert.Equal(t, cache.DefaultAvatarColor, color)
	})

	t.Run("delegates to store for numeric team", func(t *testing.T) {
		store := &mockAvatarStore{color: "#123456"}
		color := avatarColorForTeam(t.Context(), store, "254")
		assert.Equal(t, "#123456", color)
	})
}
