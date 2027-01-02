package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
)

type GroupMonitorService struct {
	repo                  GroupMonitorRepository
	cfgApp                *config.Config
	groupRepo             GroupRepository
	apiKeyRepo            APIKeyRepository
	apiKeyService         *APIKeyService
	userRepo              UserRepository
	channelRepo           ChannelRepository
	channelService        *ChannelService
	accountRepo           AccountRepository
	accountTestService    *AccountTestService
	encryptor             SecretEncryptor
	channelMonitorService *ChannelMonitorService
	httpClient            *http.Client

	mu               sync.Mutex
	cfg              gmStoredConfig
	loaded           bool
	running          map[int64]bool
	plazaReport      *GroupMonitorPlazaReport
	plazaRunning     atomic.Bool
	probeSyncReport  *GroupMonitorProbeSyncReport
	probeSyncRunning atomic.Bool
	sendMu           sync.Mutex
	jobs             chan struct{}
	wg               sync.WaitGroup
}

// NewGroupMonitorService creates a GroupMonitorService without starting background loops.
func NewGroupMonitorService(
	repo GroupMonitorRepository,
	cfg *config.Config,
	groupRepo GroupRepository,
	apiKeyRepo APIKeyRepository,
	apiKeyService *APIKeyService,
	userRepo UserRepository,
	channelRepo ChannelRepository,
	channelService *ChannelService,
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
	encryptor SecretEncryptor,
) *GroupMonitorService {
	return &GroupMonitorService{
		repo:               repo,
		cfgApp:             cfg,
		groupRepo:          groupRepo,
		apiKeyRepo:         apiKeyRepo,
		apiKeyService:      apiKeyService,
		userRepo:           userRepo,
		channelRepo:        channelRepo,
		channelService:     channelService,
		accountRepo:        accountRepo,
		accountTestService: accountTestService,
		encryptor:          encryptor,
		httpClient: &http.Client{
			Timeout: 150 * time.Second,
			Transport: &http.Transport{
				Proxy: nil,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		cfg:     defaultGMStoredConfig(),
		running: make(map[int64]bool),
		jobs:    make(chan struct{}, 3),
	}
}

// SetChannelMonitorService binds ChannelMonitorService for active-probe group auto-sync.
func (s *GroupMonitorService) SetChannelMonitorService(cms *ChannelMonitorService) {
	if s == nil {
		return
	}
	s.channelMonitorService = cms
}

// ProvideGroupMonitorService wires GroupMonitorService for DI.
func ProvideGroupMonitorService(
	repo GroupMonitorRepository,
	cfg *config.Config,
	groupRepo GroupRepository,
	apiKeyRepo APIKeyRepository,
	apiKeyService *APIKeyService,
	userRepo UserRepository,
	channelRepo ChannelRepository,
	channelService *ChannelService,
	accountRepo AccountRepository,
	accountTestService *AccountTestService,
	encryptor SecretEncryptor,
	channelMonitorService *ChannelMonitorService,
) *GroupMonitorService {
	svc := NewGroupMonitorService(
		repo,
		cfg,
		groupRepo,
		apiKeyRepo,
		apiKeyService,
		userRepo,
		channelRepo,
		channelService,
		accountRepo,
		accountTestService,
		encryptor,
	)
	svc.SetChannelMonitorService(channelMonitorService)
	if channelMonitorService != nil {
		channelMonitorService.SetIQProvider(svc)
	}
	return svc
}

// Wait blocks until all in-flight check and delivery goroutines complete.
func (s *GroupMonitorService) Wait() {
	if s == nil {
		return
	}
	s.wg.Wait()
}

func (s *GroupMonitorService) loopbackBase() string {
	port := 8080
	if s.cfgApp != nil && s.cfgApp.Server.Port > 0 {
		port = s.cfgApp.Server.Port
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func (s *GroupMonitorService) ensureLoaded(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded {
		return nil
	}
	cfg := defaultGMStoredConfig()
	if s.repo != nil {
		raw, err := s.repo.LoadSettingsJSON(ctx)
		if err != nil {
			return err
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return fmt.Errorf("parse group_monitor_settings: %w", err)
			}
		}
	}
	if cfg.Options == nil {
		cfg.Options = map[int64]GroupMonitorOptions{}
	}
	if cfg.WeChat.Times == nil {
		cfg.WeChat.Times = gmDefaultPushTimes()
	}
	if u := strings.TrimRight(strings.TrimSpace(cfg.WeChat.URL), "/"); u == "" || strings.EqualFold(u, gmLegacySelkiesURL) {
		cfg.WeChat.URL = gmDefaultWeChatPadURL
	}
	now := time.Now().Unix()
	for id, opt := range cfg.Options {
		opt.Realign(now)
		cfg.Options[id] = opt
	}
	if !cfg.WeChat.Enabled {
		cfg.NextPush = 0
	} else if cfg.NextPush < now-59 || cfg.NextPush != gmNextPush(cfg.WeChat.Times, now-60) {
		cfg.NextPush = gmNextPush(cfg.WeChat.Times, now)
	}
	if s.repo != nil {
		_ = s.repo.RecoverInterrupted(ctx)
		_ = s.repo.PruneOld(ctx, now-gmRetentionSecs)
	}

	s.cfg = cfg
	s.loaded = true
	return nil
}

func (s *GroupMonitorService) saveConfigLocked(ctx context.Context, cfg gmStoredConfig) error {
	if s.repo == nil {
		return nil
	}
	toStore := cfg
	toStore.WeChat.AccessToken = ""
	raw, err := json.Marshal(toStore)
	if err != nil {
		return fmt.Errorf("配置序列化失败: %w", err)
	}
	return s.repo.SaveSettingsJSON(ctx, raw)
}

func (s *GroupMonitorService) encryptWXToken(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if s.encryptor != nil {
		return s.encryptor.Encrypt(plain)
	}
	return plain, nil
}

func (s *GroupMonitorService) decryptWXToken(cfg GroupMonitorWeChatSettings) (string, error) {
	if cfg.AccessTokenEnc != "" {
		if s.encryptor != nil {
			return s.encryptor.Decrypt(cfg.AccessTokenEnc)
		}
		return cfg.AccessTokenEnc, nil
	}
	return cfg.AccessToken, nil
}

func (s *GroupMonitorService) adminOwnerID(ctx context.Context) (int64, error) {
	if s.userRepo == nil {
		return 1, nil
	}
	admin, err := s.userRepo.GetFirstAdmin(ctx)
	if err != nil || admin == nil {
		return 1, nil
	}
	return admin.ID, nil
}

func gmKeyUsable(k *APIKey, groupID int64) bool {
	if k == nil || k.GroupID == nil || *k.GroupID != groupID {
		return false
	}
	if k.Status != StatusActive || k.Key == "" || strings.Contains(k.Key, "*") {
		return false
	}
	if k.ExpiresAt != nil && !k.ExpiresAt.After(time.Now()) {
		return false
	}
	if k.Quota > 0 && k.QuotaUsed >= k.Quota {
		return false
	}
	return true
}

func (s *GroupMonitorService) loadDedicatedKeys(ctx context.Context) (map[int64]*APIKey, error) {
	ownerID, err := s.adminOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]*APIKey)
	for page := 1; page <= 100; page++ {
		keys, pag, err := s.apiKeyRepo.ListByUserID(ctx, ownerID, pagination.PaginationParams{Page: page, PageSize: 100}, APIKeyListFilters{})
		if err != nil {
			return nil, err
		}
		for i := range keys {
			k := keys[i]
			if k.GroupID == nil {
				continue
			}
			expected := fmt.Sprintf("%s%d", gmKeyNamePrefix, *k.GroupID)
			if k.Name == expected && gmKeyUsable(&k, *k.GroupID) {
				cp := k
				out[*k.GroupID] = &cp
			}
		}
		if pag == nil || pag.Pages <= page || len(keys) == 0 {
			break
		}
	}
	return out, nil
}

// ProvisionMissingKeys creates dedicated sub2api-monitor-g<id> keys for active standard OpenAI groups.
func (s *GroupMonitorService) ProvisionMissingKeys(ctx context.Context) (*GroupMonitorProvisionResult, error) {
	ownerID, err := s.adminOwnerID(ctx)
	if err != nil {
		return nil, err
	}
	groups, err := s.groupRepo.ListActiveByPlatform(ctx, PlatformOpenAI)
	if err != nil {
		return nil, err
	}
	existing, err := s.loadDedicatedKeys(ctx)
	if err != nil {
		return nil, err
	}
	res := &GroupMonitorProvisionResult{Names: []string{}}
	for i := range groups {
		g := &groups[i]
		if g.IsExclusive || (g.SubscriptionType != "" && g.SubscriptionType != SubscriptionTypeStandard) {
			continue
		}
		if _, ok := existing[g.ID]; ok {
			res.Skipped++
			continue
		}
		keyStr, err := s.apiKeyService.GenerateKey()
		if err != nil {
			return nil, err
		}
		gid := g.ID
		name := fmt.Sprintf("%s%d", gmKeyNamePrefix, g.ID)
		if err := s.apiKeyRepo.Create(ctx, &APIKey{
			UserID:  ownerID,
			GroupID: &gid,
			Name:    name,
			Key:     keyStr,
			Status:  StatusActive,
		}); err != nil {
			return nil, fmt.Errorf("为分组 #%d 创建专属 Key 失败: %w", g.ID, err)
		}
		res.Created++
		res.Names = append(res.Names, name)
	}
	return res, nil
}

func (s *GroupMonitorService) GetState(ctx context.Context, filter GroupMonitorFilter) (*GroupMonitorState, error) {
	if err := s.ensureLoaded(ctx); err != nil {
		return nil, err
	}
	if err := filter.Validate(); err != nil {
		return nil, gmBadRequest(err.Error())
	}
	groups, err := s.groupRepo.ListActiveByPlatform(ctx, PlatformOpenAI)
	if err != nil {
		return nil, err
	}
	keysByGroup, err := s.loadDedicatedKeys(ctx)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	cfg := s.cfg
	runningSnap := make(map[int64]bool, len(s.running))
	for k, v := range s.running {
		runningSnap[k] = v
	}
	var plazaRep *GroupMonitorPlazaReport
	if s.plazaReport != nil {
		cp := *s.plazaReport
		plazaRep = &cp
	}
	var probeSyncRep *GroupMonitorProbeSyncReport
	if s.probeSyncReport != nil {
		cp := *s.probeSyncReport
		probeSyncRep = &cp
	}
	s.mu.Unlock()

	views := make([]GroupMonitorGroupView, 0, len(groups))
	allowedIDs := make([]int64, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		allowedIDs = append(allowedIDs, g.ID)
		opt, ok := cfg.Options[g.ID]
		if !ok {
			opt = defaultGroupMonitorOptions()
		}
		var keyID *int64
		if k, ok := keysByGroup[g.ID]; ok {
			id := k.ID
			keyID = &id
		}
		views = append(views, GroupMonitorGroupView{
			ID:       g.ID,
			Name:     g.Name,
			Platform: g.Platform,
			KeyID:    keyID,
			Options:  opt,
			Running:  runningSnap[g.ID],
		})
	}

	since := time.Now().Unix() - int64(filter.Days)*gmDaySeconds
	records, page, total, stats, err := s.repo.ReadHistory(ctx, filter, allowedIDs, since)
	if err != nil {
		return nil, err
	}
	latest, err := s.repo.LatestScheduledBatch(ctx)
	if err != nil {
		return nil, err
	}

	return &GroupMonitorState{
		Groups:      views,
		Records:     records,
		Page:        page,
		Total:       total,
		Stats:       stats,
		WeChat:      cfg.WeChat.Public(),
		NextPush:    cfg.NextPush,
		LatestBatch: latest,
		Plaza: GroupMonitorPlazaState{
			Enabled: cfg.Plaza.Enabled,
			Synced:  cfg.PlazaSynced,
			Running: s.plazaRunning.Load(),
			Report:  plazaRep,
		},
		ProbeSync: GroupMonitorProbeSyncState{
			Enabled: cfg.ProbeSync.Enabled,
			Synced:  cfg.ProbeSynced,
			Running: s.probeSyncRunning.Load(),
			Report:  probeSyncRep,
		},
		Question: GroupMonitorQuestion,
	}, nil
}

func (s *GroupMonitorService) ConfigureGroup(ctx context.Context, groupID int64, input GroupMonitorOptionInput) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	model := strings.TrimSpace(input.Model)
	if (input.API != "chat" && input.API != "responses") ||
		(input.Enabled && model == "") ||
		!gmValidModelName(model) {
		return gmBadRequest("请检查接口及模型名称")
	}
	groups, err := s.groupRepo.ListActiveByPlatform(ctx, PlatformOpenAI)
	if err != nil {
		return err
	}
	found := false
	for i := range groups {
		if groups[i].ID == groupID {
			found = true
			break
		}
	}
	if !found {
		return gmBadRequest("未找到活跃的 OpenAI 分组")
	}
	keysByGroup, err := s.loadDedicatedKeys(ctx)
	if err != nil {
		return err
	}
	if input.Enabled && keysByGroup[groupID] == nil {
		return gmBadRequest("请先创建该分组的专属 Key")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.cfg.Options[groupID]
	if !ok {
		old = defaultGroupMonitorOptions()
	}
	effort := strings.TrimSpace(input.Effort)
	if effort == "" {
		effort = old.Effort
	}
	if effort == "" {
		effort = gmDefaultEffort
	}
	switch effort {
	case "auto", "low", "medium", "high", "xhigh":
	default:
		return gmBadRequest("思考强度无效")
	}
	startHour := old.StartHour
	if input.StartHour != nil {
		startHour = *input.StartHour
	}
	endHour := old.EndHour
	if input.EndHour != nil {
		endHour = *input.EndHour
	}
	opt := GroupMonitorOptions{
		Enabled:   input.Enabled,
		Minutes:   input.Minutes,
		Model:     model,
		API:       input.API,
		Effort:    effort,
		StartHour: startHour,
		EndHour:   endHour,
	}
	if !opt.ValidSchedule() {
		return gmBadRequest("间隔应为 1 至 24 整小时，开始时间不能晚于结束时间")
	}
	if opt.Enabled {
		opt.Next = opt.NextAfter(time.Now().Unix())
	}
	nextCfg := s.cfg
	nextOpts := make(map[int64]GroupMonitorOptions, len(s.cfg.Options)+1)
	for k, v := range s.cfg.Options {
		nextOpts[k] = v
	}
	nextOpts[groupID] = opt
	nextCfg.Options = nextOpts
	if err := s.saveConfigLocked(ctx, nextCfg); err != nil {
		return err
	}
	s.cfg = nextCfg
	return nil
}

func (s *GroupMonitorService) GroupModels(ctx context.Context, groupID int64) ([]string, error) {
	keysByGroup, err := s.loadDedicatedKeys(ctx)
	if err != nil {
		return nil, err
	}
	k := keysByGroup[groupID]
	if k == nil {
		return nil, gmBadRequest("该组专属 Key 不可用，请先补齐专属 Key")
	}
	models, err := s.fetchModelsByKey(ctx, k.Key)
	if err != nil {
		return nil, gmBadRequest(err.Error())
	}
	return models, nil
}

func (s *GroupMonitorService) SavePlazaSettings(ctx context.Context, settings GroupMonitorPlazaSettings) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	nextCfg := s.cfg
	nextCfg.Plaza = settings
	if err := s.saveConfigLocked(ctx, nextCfg); err != nil {
		return err
	}
	s.cfg = nextCfg
	return nil
}

func (s *GroupMonitorService) SaveWeChat(ctx context.Context, input GroupMonitorWeChatInput) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	old := s.cfg.WeChat
	s.mu.Unlock()

	oldToken, err := s.decryptWXToken(old)
	if err != nil {
		oldToken = ""
	}
	urlStr := strings.TrimRight(strings.TrimSpace(input.URL), "/")
	if urlStr == "" {
		urlStr = gmDefaultWeChatPadURL
	}
	recipient := strings.TrimSpace(input.Recipient)
	plainToken := strings.TrimSpace(input.AccessToken)
	if input.ClearAccessToken {
		plainToken = ""
	} else if plainToken == "" {
		plainToken = oldToken
	}
	times := normalizePushTimes(input.Times)
	nextWX := GroupMonitorWeChatSettings{
		URL:       urlStr,
		Recipient: recipient,
		Enabled:   input.Enabled,
		Times:     times,
	}
	if err := nextWX.Validate(plainToken); err != nil {
		return gmBadRequest(err.Error())
	}
	if nextWX.Enabled {
		if _, err := wxVerify(ctx, nextWX, plainToken); err != nil {
			return gmBadRequest(err.Error())
		}
	}
	encToken, err := s.encryptWXToken(plainToken)
	if err != nil {
		return fmt.Errorf("加密微信 Access Token 失败: %w", err)
	}
	nextWX.AccessTokenEnc = encToken

	s.mu.Lock()
	defer s.mu.Unlock()
	nextCfg := s.cfg
	nextCfg.WeChat = nextWX
	if nextWX.Enabled {
		nextCfg.NextPush = gmNextPush(nextWX.Times, time.Now().Unix())
	} else {
		nextCfg.NextPush = 0
	}
	if err := s.saveConfigLocked(ctx, nextCfg); err != nil {
		return err
	}
	s.cfg = nextCfg
	return nil
}

func (s *GroupMonitorService) VerifyWeChat(ctx context.Context) (*GroupMonitorWeChatVerifyResult, error) {
	if err := s.ensureLoaded(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	wx := s.cfg.WeChat
	s.mu.Unlock()
	token, err := s.decryptWXToken(wx)
	if err != nil {
		return nil, gmBadRequest(wxErrTokenDecrypt)
	}
	res, err := wxVerify(ctx, wx, token)
	if err != nil {
		return nil, gmBadRequest(err.Error())
	}
	return res, nil
}

func (s *GroupMonitorService) TestWeChat(ctx context.Context, snapshot GroupMonitorWeChatPublic) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	s.mu.Lock()
	wx := s.cfg.WeChat
	s.mu.Unlock()
	if !gmWeChatPublicEqual(wx.Public(), snapshot) {
		return gmConflict("配置已变更，请刷新后重试")
	}
	token, err := s.decryptWXToken(wx)
	if err != nil {
		return gmBadRequest(wxErrTokenDecrypt)
	}
	msg := fmt.Sprintf("智算糖果题测智\n这是一条微信推送测试消息。\n%s", gmTimeLabel(time.Now().Unix()))
	if err := wxSend(ctx, wx, token, msg); err != nil {
		return gmBadRequest(err.Error())
	}
	return nil
}

// SendWeChatTextToWxID sends a text message directly to a WeChat ID using the
// persisted WeChatPadPro connection (independent of Group Monitor push toggle).
func (s *GroupMonitorService) SendWeChatTextToWxID(ctx context.Context, toWxid, text string) error {
	if s == nil {
		return gmBadRequest("微信推送服务未初始化")
	}
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	wx := s.cfg.WeChat
	s.mu.Unlock()

	token, err := s.decryptWXToken(wx)
	if err != nil {
		return gmBadRequest(wxErrTokenDecrypt)
	}
	if err := wxSendToWxID(ctx, wx.URL, token, toWxid, text); err != nil {
		return gmBadRequest(err.Error())
	}
	return nil
}

func gmWeChatPublicEqual(a, b GroupMonitorWeChatPublic) bool {
	if a.URL != b.URL || a.Recipient != b.Recipient ||
		a.Enabled != b.Enabled || a.HasAccessToken != b.HasAccessToken ||
		len(a.Times) != len(b.Times) {
		return false
	}
	for i := range a.Times {
		if a.Times[i] != b.Times[i] {
			return false
		}
	}
	return true
}

func (s *GroupMonitorService) RunGroup(ctx context.Context, groupID int64) error {
	return s.startChecks(ctx, []int64{groupID}, time.Now().Unix())
}

func (s *GroupMonitorService) RunBatch(ctx context.Context, ids []int64) error {
	return s.startChecks(ctx, ids, time.Now().Unix())
}

type gmJob struct {
	groupID int64
	name    string
	key     string
	opt     GroupMonitorOptions
}

func (s *GroupMonitorService) startChecks(ctx context.Context, manualIDs []int64, now int64) error {
	if err := s.ensureLoaded(ctx); err != nil {
		return err
	}
	scheduled := manualIDs == nil
	groups, err := s.groupRepo.ListActiveByPlatform(ctx, PlatformOpenAI)
	if err != nil {
		return err
	}
	byID := make(map[int64]*Group, len(groups))
	for i := range groups {
		byID[groups[i].ID] = &groups[i]
	}
	keysByGroup, err := s.loadDedicatedKeys(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	var jobs []gmJob
	started := now
	wxEnabled := s.cfg.WeChat.Enabled

	if !scheduled {
		if len(manualIDs) == 0 || len(manualIDs) > len(groups) {
			s.mu.Unlock()
			return gmBadRequest("请选择有效的分组")
		}
		seen := make(map[int64]struct{}, len(manualIDs))
		for _, id := range manualIDs {
			if _, dup := seen[id]; dup {
				s.mu.Unlock()
				return gmBadRequest("分组重复")
			}
			seen[id] = struct{}{}
			if s.running[id] {
				s.mu.Unlock()
				return gmConflict("所选分组正在检测，请稍后再试")
			}
			g := byID[id]
			if g == nil {
				s.mu.Unlock()
				return gmBadRequest("未找到活跃的 OpenAI 分组")
			}
			opt, ok := s.cfg.Options[id]
			if !ok {
				opt = defaultGroupMonitorOptions()
			}
			k := keysByGroup[id]
			if k == nil || opt.Model == "" {
				s.mu.Unlock()
				return gmBadRequest("请先设置专属 Key 和模型")
			}
			jobs = append(jobs, gmJob{groupID: id, name: g.Name, key: k.Key, opt: opt})
		}
	} else {
		hasDue := false
		for _, opt := range s.cfg.Options {
			if opt.Enabled && opt.Next <= now {
				hasDue = true
				break
			}
		}
		if !hasDue {
			s.mu.Unlock()
			return nil
		}
		nextOpts := make(map[int64]GroupMonitorOptions, len(s.cfg.Options))
		for id, opt := range s.cfg.Options {
			slot := opt.Next
			if opt.Advance(now) {
				if g := byID[id]; g != nil {
					started = slot
					var keyStr string
					if k := keysByGroup[id]; k != nil {
						keyStr = k.Key
					}
					jobs = append(jobs, gmJob{groupID: id, name: g.Name, key: keyStr, opt: opt})
				}
			}
			nextOpts[id] = opt
		}
		nextCfg := s.cfg
		nextCfg.Options = nextOpts
		if err := s.saveConfigLocked(ctx, nextCfg); err != nil {
			s.mu.Unlock()
			return err
		}
		s.cfg = nextCfg
		if len(jobs) == 0 {
			s.mu.Unlock()
			return nil
		}
	}

	var batchID *int64
	if scheduled || len(jobs) > 1 {
		id, err := s.repo.BeginBatch(ctx, scheduled, started, len(jobs), !scheduled && wxEnabled)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		batchID = &id
	}

	busyMap := make(map[int64]bool, len(jobs))
	for _, j := range jobs {
		if s.running[j.groupID] {
			busyMap[j.groupID] = true
		} else {
			s.running[j.groupID] = true
		}
	}
	s.mu.Unlock()

	for _, job := range jobs {
		j := job
		busy := busyMap[j.groupID]
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			runCtx, cancel := context.WithTimeout(context.Background(), 160*time.Second)
			defer cancel()
			rec := s.executeCheck(runCtx, j, scheduled, busy)
			completed, err := s.repo.AddCheck(runCtx, rec, batchID, time.Now().Unix()-gmRetentionSecs)
			if !busy {
				s.mu.Lock()
				delete(s.running, j.groupID)
				s.mu.Unlock()
			}
			if err != nil {
				slog.Warn("group_monitor_record_failed", "group_id", j.groupID, "error", err)
				return
			}
			if completed && batchID != nil {
				s.deliverBatch(context.Background(), *batchID)
			}
		}()
	}
	return nil
}

func (s *GroupMonitorService) executeCheck(ctx context.Context, job gmJob, scheduled, busy bool) GroupMonitorRecord {
	start := time.Now()
	var answer, reasoning, fullReply string
	var err error
	if busy {
		err = errors.New("该组已有检测在运行")
	} else if job.key == "" {
		err = errors.New("该组专属 Key 不可用，请检查后补齐")
	} else {
		s.jobs <- struct{}{}
		defer func() { <-s.jobs }()
		answer, reasoning, fullReply, err = s.callGatewayCheck(ctx, job.key, job.opt)
	}
	status := "error"
	if err == nil {
		if answer == "21" {
			status = "ok"
		} else {
			status = "degraded"
		}
	} else {
		answer = err.Error()
	}
	var effort *string
	if e := job.opt.RequestedEffort(); e != "" {
		effort = &e
	}
	return GroupMonitorRecord{
		Group:     job.groupID,
		Name:      job.name,
		Time:      time.Now().Unix(),
		Model:     job.opt.Model,
		API:       job.opt.API,
		Effort:    effort,
		Scheduled: scheduled,
		Status:    status,
		Answer:    answer,
		Reasoning: reasoning,
		FullReply: fullReply,
		MS:        time.Since(start).Milliseconds(),
		Push:      "未推送",
	}
}

func (s *GroupMonitorService) fetchModelsByKey(ctx context.Context, key string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.loopbackBase()+"/v1/models", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	raw, err := s.doGatewayJSON(req)
	if err != nil {
		return nil, err
	}
	var body struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, errors.New("无法读取模型")
	}
	out := make([]string, 0, len(body.Data))
	for _, m := range body.Data {
		if id := strings.TrimSpace(m.ID); id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

func (s *GroupMonitorService) callGatewayCheck(ctx context.Context, key string, opt GroupMonitorOptions) (answer, reasoning, fullReply string, err error) {
	messages := []map[string]string{{"role": "user", "content": GroupMonitorQuestion}}
	var endpoint string
	var payload map[string]any
	switch opt.API {
	case "responses":
		endpoint = s.loopbackBase() + "/v1/responses"
		payload = map[string]any{"model": opt.Model, "input": messages, "stream": false, "store": false}
		if effort := opt.RequestedEffort(); effort != "" {
			payload["reasoning"] = map[string]string{"effort": effort}
		}
	case "chat":
		endpoint = s.loopbackBase() + "/v1/chat/completions"
		payload = map[string]any{"model": opt.Model, "messages": messages, "stream": false}
		if effort := opt.RequestedEffort(); effort != "" {
			payload["reasoning_effort"] = effort
		}
	default:
		return "", "", "", errors.New("未知接口")
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", "", "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	raw, err := s.doGatewayJSON(req)
	if err != nil {
		return "", "", "", err
	}
	answer, reasoning, fullReply, err = extractGroupMonitorAnswerDetailed(raw)
	if err != nil {
		return "", "", "", err
	}
	if strings.Contains(answer, key) || strings.Contains(reasoning, key) || strings.Contains(fullReply, key) {
		return "", "", "", errors.New("返回内容含敏感信息")
	}
	return answer, reasoning, fullReply, nil
}

func (s *GroupMonitorService) doGatewayJSON(req *http.Request) ([]byte, error) {
	resp, err := s.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, errors.New("请求超时")
		}
		return nil, errors.New("无法连接网关")
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, errors.New("读取响应失败")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errBody map[string]any
		_ = json.Unmarshal(raw, &errBody)
		codeStr, _ := errBody["code"].(string)
		reason := "上游服务异常"
		switch {
		case codeStr == "INSUFFICIENT_BALANCE":
			reason = "余额不足"
		case resp.StatusCode == 401:
			reason = "密钥无效或已过期"
		case resp.StatusCode == 403:
			reason = "账户、额度或访问权限受限"
		case resp.StatusCode == 404:
			reason = "请检查模型和接口"
		case resp.StatusCode == 429:
			reason = "请求频率或并发受限"
		case resp.StatusCode == 400 || resp.StatusCode == 422:
			reason = "请检查模型与请求格式"
		}
		return nil, fmt.Errorf("HTTP %d · %s", resp.StatusCode, reason)
	}
	return raw, nil
}

func (s *GroupMonitorService) deliverBatch(ctx context.Context, id int64) {
	started, records, ok, err := s.repo.ClaimBatch(ctx, id)
	if err != nil || !ok {
		return
	}
	s.mu.Lock()
	dest := s.cfg.WeChat.Public()
	s.mu.Unlock()

	s.sendMu.Lock()
	defer s.sendMu.Unlock()

	s.mu.Lock()
	wx := s.cfg.WeChat
	s.mu.Unlock()

	result := "已取消"
	if wx.Enabled && gmWeChatPublicEqual(wx.Public(), dest) {
		token, err := s.decryptWXToken(wx)
		if err != nil {
			result = wxErrTokenDecrypt
		} else if err := wxSend(ctx, wx, token, formatGroupMonitorReport(started, records)); err != nil {
			result = err.Error()
		} else {
			result = "汇总已发"
		}
	}
	if err := s.repo.UpdateBatchPush(ctx, id, result); err != nil {
		slog.Warn("group_monitor_update_push_failed", "batch_id", id, "error", err)
	}
}

// Tick advances scheduled checks and due WeChat summary pushes.
func (s *GroupMonitorService) Tick(ctx context.Context, now int64) {
	if err := s.startChecks(ctx, nil, now); err != nil {
		slog.Warn("group_monitor_schedule_failed", "error", err)
	}
	s.mu.Lock()
	wxEnabled := s.cfg.WeChat.Enabled
	slot := s.cfg.NextPush
	times := append([]string(nil), s.cfg.WeChat.Times...)
	s.mu.Unlock()
	if !wxEnabled || slot == 0 || slot > now {
		return
	}
	var batchID *int64
	if now-slot < 60 {
		id, err := s.repo.RequestLatestBatch(ctx, slot)
		if err != nil {
			slog.Warn("group_monitor_request_batch_failed", "error", err)
			return
		}
		batchID = id
	}
	s.mu.Lock()
	nextCfg := s.cfg
	nextCfg.NextPush = gmNextPush(times, now)
	if err := s.saveConfigLocked(ctx, nextCfg); err == nil {
		s.cfg = nextCfg
	}
	s.mu.Unlock()
	if batchID != nil {
		id := *batchID
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.deliverBatch(context.Background(), id)
		}()
	}
}

// RunHourlyMaintenance prunes expired check history and runs auto Model Plaza sync when enabled.
func (s *GroupMonitorService) RunHourlyMaintenance(ctx context.Context) {
	if err := s.ensureLoaded(ctx); err != nil {
		return
	}
	if s.repo != nil {
		_ = s.repo.PruneOld(ctx, time.Now().Unix()-gmRetentionSecs)
	}
	s.mu.Lock()
	plazaEnabled := s.cfg.Plaza.Enabled
	probeSyncEnabled := s.cfg.ProbeSync.Enabled
	s.mu.Unlock()
	if plazaEnabled {
		if _, err := s.RunPlazaSync(ctx, false, true); err != nil {
			slog.Warn("group_monitor_plaza_sync_failed", "error", err)
		}
	}
	if probeSyncEnabled {
		if _, err := s.RunProbeSync(ctx, false, true); err != nil {
			slog.Warn("group_monitor_probe_sync_failed", "error", err)
		}
	}
}
