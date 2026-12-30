package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type memWeChatBotBindRepo struct {
	byWx   map[string]*WeChatBotBinding
	byUser map[int64]*WeChatBotBinding
	codes  map[string]*WeChatBotPendingCode
}

func newMemWeChatBotBindRepo() *memWeChatBotBindRepo {
	return &memWeChatBotBindRepo{
		byWx:   map[string]*WeChatBotBinding{},
		byUser: map[int64]*WeChatBotBinding{},
		codes:  map[string]*WeChatBotPendingCode{},
	}
}

func (m *memWeChatBotBindRepo) GetByWxID(_ context.Context, wxid string) (*WeChatBotBinding, error) {
	return m.byWx[wxid], nil
}

func (m *memWeChatBotBindRepo) GetByUserID(_ context.Context, userID int64) (*WeChatBotBinding, error) {
	return m.byUser[userID], nil
}

func (m *memWeChatBotBindRepo) UpsertBinding(_ context.Context, b *WeChatBotBinding) error {
	cp := *b
	m.byWx[b.WxID] = &cp
	m.byUser[b.UserID] = &cp
	return nil
}

func (m *memWeChatBotBindRepo) DeleteByWxID(_ context.Context, wxid string) (bool, error) {
	b, ok := m.byWx[wxid]
	if !ok {
		return false, nil
	}
	delete(m.byWx, wxid)
	delete(m.byUser, b.UserID)
	return true, nil
}

func (m *memWeChatBotBindRepo) DeleteByUserID(_ context.Context, userID int64) (bool, error) {
	b, ok := m.byUser[userID]
	if !ok {
		return false, nil
	}
	delete(m.byUser, userID)
	delete(m.byWx, b.WxID)
	return true, nil
}

func (m *memWeChatBotBindRepo) SaveBindCode(_ context.Context, p *WeChatBotPendingCode, _ time.Duration) error {
	cp := *p
	m.codes[p.Code] = &cp
	return nil
}

func (m *memWeChatBotBindRepo) GetBindCode(_ context.Context, code string) (*WeChatBotPendingCode, error) {
	return m.codes[code], nil
}

func (m *memWeChatBotBindRepo) ConsumeBindCode(_ context.Context, code string) (*WeChatBotPendingCode, error) {
	p, ok := m.codes[code]
	if !ok {
		return nil, nil
	}
	delete(m.codes, code)
	return p, nil
}

func TestWeChatBotBindLifecycleAndConflicts(t *testing.T) {
	ctx := context.Background()
	repo := newMemWeChatBotBindRepo()
	svc := NewWeChatBotBindService(repo, nil, nil, nil, nil, nil, nil)

	// Reject chatroom IDs as wxid.
	_, err := svc.CreateBindCode(ctx, "12345@chatroom", "Group")
	require.True(t, errors.Is(err, ErrWeChatBotWxIDInvalid))

	// Issue bind code for wxid_alice.
	issued, err := svc.CreateBindCode(ctx, "wxid_alice001", "Alice")
	require.NoError(t, err)
	require.False(t, issued.AlreadyBound)
	require.Len(t, issued.Code, wechatBotBindCodeLength)
	require.Equal(t, "/bind-wechat?code="+issued.Code, issued.BindPath)

	// Preview does not consume the code.
	preview, err := svc.PreviewBindCode(ctx, 101, issued.Code)
	require.NoError(t, err)
	require.Equal(t, "Alice", preview.WeChatName)
	require.False(t, preview.CurrentUserBound)
	require.False(t, preview.WxIDBoundToOther)

	// Confirm binds user 101 -> wxid_alice001 and consumes the code.
	status, err := svc.ConfirmBindCode(ctx, 101, issued.Code)
	require.NoError(t, err)
	require.True(t, status.Bound)
	require.Equal(t, "Alice", status.WeChatName)

	// Reusing the same code fails.
	_, err = svc.ConfirmBindCode(ctx, 101, issued.Code)
	require.True(t, errors.Is(err, ErrWeChatBotCodeInvalid))

	// Issuing again for already-bound wxid reports AlreadyBound.
	again, err := svc.CreateBindCode(ctx, "wxid_alice001", "Alice")
	require.NoError(t, err)
	require.True(t, again.AlreadyBound)

	// Another wxid cannot bind to user 101 while user 101 is still bound.
	issued2, err := svc.CreateBindCode(ctx, "wxid_bob002", "Bob")
	require.NoError(t, err)
	_, err = svc.ConfirmBindCode(ctx, 101, issued2.Code)
	require.True(t, errors.Is(err, ErrWeChatBotUserAlreadyBound))

	// Unbinding user 101 allows re-binding cleanly.
	removed, err := svc.UnbindByUserID(ctx, 101)
	require.NoError(t, err)
	require.True(t, removed)

	issued3, err := svc.CreateBindCode(ctx, "wxid_bob002", "Bob")
	require.NoError(t, err)
	status3, err := svc.ConfirmBindCode(ctx, 101, issued3.Code)
	require.NoError(t, err)
	require.True(t, status3.Bound)
	require.Equal(t, "Bob", status3.WeChatName)
}

func TestWeChatBotMaskHelpers(t *testing.T) {
	require.Contains(t, MaskEmail("alice@example.com"), "***")
	require.Contains(t, MaskEmail("alice@example.com"), "@example.com")
	require.Equal(t, "wxid***112", MaskWxID("wxid_0267592675112"))
	require.Equal(t, "sk-123...90ab", MaskAPIKey("sk-1234567890ab"))
}
