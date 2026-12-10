package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/mock"

	"server/draft"
	"server/model"
	"server/model/mocks"
	"server/utils"
)

func TestHandleViewInvites(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		_, c, rec := setupTestContext(t, http.MethodGet, "/invites", "", "test-session")
		userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
		c.Set("userUuid", userUuid)
		mockUserStore := mocks.NewMockUserStore(t)
		mockDraftStore := mocks.NewMockDraftStore(t)

		mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
		mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

		h := &Handler{
			Stores: StorageGroup{
				DraftStore: mockDraftStore,
				UserStore:  mockUserStore,
			},
		}

		err := h.HandleViewInvites(c)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("get invites error", func(t *testing.T) {
		_, c, _ := setupTestContext(t, http.MethodGet, "/invites", "", "test-session")
		userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
		c.Set("userUuid", userUuid)
		mockUserStore := mocks.NewMockUserStore(t)
		mockDraftStore := mocks.NewMockDraftStore(t)

		mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
		mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return(nil, errors.New("db down"))

		h := &Handler{
			Stores: StorageGroup{
				DraftStore: mockDraftStore,
				UserStore:  mockUserStore,
			},
		}

		err := h.HandleViewInvites(c)
		require.Error(t, err)
	})
}

func TestHandleAcceptInvite_InviteNotFound(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{}, sql.ErrNoRows)
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Invite not found")
}

func TestHandleAcceptInvite_InvalidInviteId(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=abc", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Invalid invite ID")
}

func TestHandleAcceptInvite_ActorNotFound(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)
	actorStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	actorStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{}, sql.ErrNoRows).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	actorMap := draft.NewDraftActorMap(actorStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{DraftActorMap: actorMap},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestHandleAcceptInvite_WrongUser(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	otherUuid := uuid.MustParse("660e8400-e29b-41d4-a716-446655440001")
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: otherUuid,
	}, nil)
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "not allowed to accept")
}

func TestHandleAcceptInvite_TooManyPlayers(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id: 42,
	}, nil).Once()
	mockDraftStore.On("RunInTransaction", mock.Anything, mock.Anything).Return(draft.ErrTooManyPlayers).Once()
	mockDraftStore.On("CancelOutstandingInvites", mock.Anything, 42).Return(nil).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	draftActorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{
			DraftActorMap: draftActorMap,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "too many players")
}

func TestHandleAcceptInvite_Success(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id: 42,
	}, nil).Once()
	mockDraftStore.On("RunInTransaction", mock.Anything, mock.Anything).Return(nil).Once()
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id: 42,
	}, nil).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	draftActorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{
			DraftActorMap: draftActorMap,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleAcceptInvite_DatabaseError(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/accept", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockUserStore := mocks.NewMockUserStore(t)
	mockDraftStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{}, errors.New("connection refused"))
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleAcceptInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestHandleDeclineInvite_Success(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id:     42,
		Status: model.FILLING,
	}, nil).Once()
	mockDraftStore.On("CancelInvite", c.Request().Context(), 123).Return(nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id:     42,
		Status: model.FILLING,
	}, nil).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	draftActorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{
			DraftActorMap: draftActorMap,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleDeclineInvite_InviteNotFound(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{}, sql.ErrNoRows)
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Invite not found")
}

func TestHandleDeclineInvite_WrongUser(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	otherUuid := uuid.MustParse("660e8400-e29b-41d4-a716-446655440001")
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: otherUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id: 42,
	}, nil).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	draftActorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{
			DraftActorMap: draftActorMap,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "not allowed to decline")
}

func TestHandleDeclineInvite_RevertsToFilling(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id:     42,
		Status: model.WAITING_TO_START,
		Players: []model.DraftPlayer{
			{Pending: false},
		},
	}, nil).Once()
	mockDraftStore.On("CancelInvite", c.Request().Context(), 123).Return(nil)
	mockDraftStore.On("UpdateDraftStatus", c.Request().Context(), 42, model.FILLING).Return(nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id:     42,
		Status: model.FILLING,
	}, nil).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	draftActorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{
			DraftActorMap: draftActorMap,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestHandleDeclineInvite_InvalidInviteId(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=abc", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "Invalid invite ID")
}

func TestHandleDeclineInvite_GetInviteDatabaseError(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{}, errors.New("db down"))
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestHandleDeclineInvite_ActorNotFound(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)
	actorStore := mocks.NewMockDraftStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:      123,
		DraftId: 42,
	}, nil)
	actorStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{}, sql.ErrNoRows).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	actorMap := draft.NewDraftActorMap(actorStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{DraftActorMap: actorMap},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "An error occurred")
}

func TestHandleDeclineInvite_DeclineError(t *testing.T) {
	_, c, rec := setupTestContext(t, http.MethodPost, "/invites/decline", "inviteId=123", "test-session")
	userUuid := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	c.Set("userUuid", userUuid)
	mockDraftStore := mocks.NewMockDraftStore(t)
	mockUserStore := mocks.NewMockUserStore(t)

	mockDraftStore.On("GetInvite", c.Request().Context(), 123).Return(model.DraftInvite{
		Id:              123,
		DraftId:         42,
		InvitedUserUuid: userUuid,
	}, nil)
	mockDraftStore.On("GetDraft", c.Request().Context(), 42).Return(model.DraftModel{
		Id:     42,
		Status: model.FILLING,
	}, nil).Once()
	mockDraftStore.On("CancelInvite", c.Request().Context(), 123).Return(errors.New("db down")).Once()
	mockUserStore.On("GetUsername", c.Request().Context(), userUuid).Return("testuser", nil)
	mockDraftStore.On("GetInvites", c.Request().Context(), userUuid).Return([]model.DraftInvite{}, nil)

	actorMap := draft.NewDraftActorMap(mockDraftStore, nil, nil, nil, nil, utils.DefaultPickWindowConfig(), 16, nil)
	h := &Handler{
		Stores: StorageGroup{
			DraftStore: mockDraftStore,
			UserStore:  mockUserStore,
		},
		Services: ServiceGroup{DraftActorMap: actorMap},
	}

	err := h.HandleDeclineInvite(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "could not decline invite")
}
