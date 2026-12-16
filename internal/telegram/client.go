package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/message/peer"
	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"

	"teletidy/internal/cleaner"
)

// AuthStatus describes the current Telegram authorization state.
type AuthStatus int

const (
	AuthDisconnected AuthStatus = iota
	AuthNeedCode
	AuthNeedPassword
	AuthAuthorized
)

// Service defines the full Telegram backend contract used by the UI.
type Service interface {
	cleaner.Client
	Connect(ctx context.Context, creds cleaner.Credentials) (AuthStatus, error)
	SubmitCode(ctx context.Context, code string) (AuthStatus, error)
	SubmitPassword(ctx context.Context, password string) (AuthStatus, error)
	SignOut(ctx context.Context) error
	Close() error
}

const (
	adaptivePaceMargin      = 300 * time.Millisecond
	floodWaitMargin         = 200 * time.Millisecond
	adaptivePaceMax         = 60 * time.Second
	defaultMaxAutoFloodWait = 60 * time.Second
	adaptivePaceIdleReset   = 2 * time.Minute

	defaultMaxConcurrentRPC = 1
	globalTokenBurst        = 3.0
	globalTokenRefillRate   = 3.0 // tokens per second (~333ms per RPC sustained across all ops)
)

// baseOpIntervals enforces proactive minimum spacing between consecutive calls
// to the same RPC operation so bulk cleanups never burst-hammer Telegram.
var baseOpIntervals = map[string]time.Duration{
	"channels.leaveChannel":   1000 * time.Millisecond,
	"messages.deleteChatUser": 1000 * time.Millisecond,
	"contacts.deleteContacts": 1000 * time.Millisecond,
	"messages.deleteHistory":  500 * time.Millisecond,
	"messages.getDialogs":     250 * time.Millisecond,
	"contacts.getContacts":    250 * time.Millisecond,
}

type opPaceState struct {
	interval   time.Duration
	nextAt     time.Time
	floodUntil time.Time
	lastUsed   time.Time
}

// MTProtoService implements Service backed by github.com/gotd/td.
type MTProtoService struct {
	logger *slog.Logger

	mu            sync.Mutex
	client        *telegram.Client
	api           *tg.Client
	cancelRun     context.CancelFunc
	runDone       chan struct{}
	phone         string
	phoneCodeHash string
	sessionPath   string

	rpcSem           chan struct{}
	maxAutoFloodWait time.Duration
	paceMu           sync.Mutex
	opPaces          map[string]*opPaceState
	globalTokens     float64
	globalLastRefill time.Time
	nowFn            func() time.Time
	sleepFn          func(context.Context, time.Duration) error
}

// NewService creates a new MTProtoService.
func NewService(logger *slog.Logger) *MTProtoService {
	if logger == nil {
		logger = slog.Default()
	}
	return &MTProtoService{
		logger:           logger,
		rpcSem:           make(chan struct{}, defaultMaxConcurrentRPC),
		maxAutoFloodWait: defaultMaxAutoFloodWait,
		opPaces:          make(map[string]*opPaceState),
		globalTokens:     globalTokenBurst,
		nowFn:            time.Now,
		sleepFn:          sleepWithContext,
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Connect opens an MTProto connection using the given credentials and checks authorization.
// If not yet authorized, it sends a login code to creds.Phone and returns AuthNeedCode.
func (s *MTProtoService) Connect(ctx context.Context, creds cleaner.Credentials) (AuthStatus, error) {
	if err := s.Close(); err != nil {
		s.logger.Warn("previous_session_close_error", "error", err.Error())
	}

	apiID, err := strconv.Atoi(strings.TrimSpace(creds.APIID))
	if err != nil || apiID <= 0 {
		return AuthDisconnected, errors.New("API ID must be a positive integer")
	}
	apiHash := strings.TrimSpace(creds.APIHash)
	if apiHash == "" {
		return AuthDisconnected, errors.New("API Hash is required")
	}
	phone := strings.TrimSpace(creds.Phone)
	sessionPath := strings.TrimSpace(creds.SessionPath)
	if sessionPath == "" {
		sessionPath = "teletidy.session.json"
	}
	if dir := filepath.Dir(sessionPath); dir != "" && dir != "." {
		if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
			return AuthDisconnected, fmt.Errorf("create session directory: %w", mkErr)
		}
	}

	tgClient := telegram.NewClient(apiID, apiHash, telegram.Options{
		SessionStorage: &session.FileStorage{Path: sessionPath},
	})

	runCtx, cancelRun := context.WithCancel(context.Background())
	readyCh := make(chan error, 1)
	runDone := make(chan struct{})

	go func() {
		defer close(runDone)
		runErr := tgClient.Run(runCtx, func(innerCtx context.Context) error {
			readyCh <- nil
			<-innerCtx.Done()
			return nil
		})
		// If Run returned before signaling ready, deliver the error.
		select {
		case readyCh <- runErr:
		default:
		}
	}()

	select {
	case err := <-readyCh:
		if err != nil {
			cancelRun()
			<-runDone
			return AuthDisconnected, fmt.Errorf("connect to Telegram: %w", err)
		}
	case <-ctx.Done():
		cancelRun()
		<-runDone
		return AuthDisconnected, ctx.Err()
	}

	s.mu.Lock()
	s.client = tgClient
	s.api = tgClient.API()
	s.cancelRun = cancelRun
	s.runDone = runDone
	s.phone = phone
	s.phoneCodeHash = ""
	s.sessionPath = sessionPath
	s.mu.Unlock()

	status, err := tgClient.Auth().Status(ctx)
	if err != nil {
		_ = s.Close()
		return AuthDisconnected, fmt.Errorf("check auth status: %w", err)
	}
	if status.Authorized {
		s.logger.Info("telegram_authorized_from_session")
		return AuthAuthorized, nil
	}

	if phone == "" {
		_ = s.Close()
		return AuthDisconnected, errors.New("phone number is required for first-time sign-in")
	}

	sent, err := tgClient.Auth().SendCode(ctx, phone, auth.SendCodeOptions{})
	if err != nil {
		_ = s.Close()
		return AuthDisconnected, fmt.Errorf("send verification code: %w", err)
	}

	switch v := sent.(type) {
	case *tg.AuthSentCode:
		s.mu.Lock()
		s.phoneCodeHash = v.PhoneCodeHash
		s.mu.Unlock()
		s.logger.Info("telegram_verification_code_sent")
		return AuthNeedCode, nil
	case *tg.AuthSentCodeSuccess:
		s.logger.Info("telegram_authorized_immediately")
		return AuthAuthorized, nil
	default:
		_ = s.Close()
		return AuthDisconnected, fmt.Errorf("unexpected sent code response: %T", sent)
	}
}

// SubmitCode completes sign-in using the verification code sent to the user's phone.
func (s *MTProtoService) SubmitCode(ctx context.Context, code string) (AuthStatus, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return AuthNeedCode, errors.New("verification code is required")
	}

	s.mu.Lock()
	client := s.client
	phone := s.phone
	codeHash := s.phoneCodeHash
	s.mu.Unlock()

	if client == nil {
		return AuthDisconnected, errors.New("not connected to Telegram")
	}

	_, err := client.Auth().SignIn(ctx, phone, code, codeHash)
	if err != nil {
		if errors.Is(err, auth.ErrPasswordAuthNeeded) {
			s.logger.Info("telegram_2fa_password_required")
			return AuthNeedPassword, nil
		}
		return AuthNeedCode, fmt.Errorf("verify code: %w", err)
	}

	s.logger.Info("telegram_signed_in")
	return AuthAuthorized, nil
}

// SubmitPassword completes 2FA authentication using the user's Telegram cloud password.
func (s *MTProtoService) SubmitPassword(ctx context.Context, password string) (AuthStatus, error) {
	if password == "" {
		return AuthNeedPassword, errors.New("2FA password is required")
	}

	s.mu.Lock()
	client := s.client
	s.mu.Unlock()

	if client == nil {
		return AuthDisconnected, errors.New("not connected to Telegram")
	}

	if _, err := client.Auth().Password(ctx, password); err != nil {
		return AuthNeedPassword, fmt.Errorf("verify 2FA password: %w", err)
	}

	s.logger.Info("telegram_signed_in_2fa")
	return AuthAuthorized, nil
}

// SignOut closes the connection and removes the local session file.
func (s *MTProtoService) SignOut(ctx context.Context) error {
	s.mu.Lock()
	api := s.api
	sessionPath := s.sessionPath
	s.mu.Unlock()

	if api != nil {
		if _, err := api.AuthLogOut(ctx); err != nil {
			reason, code, rpcType := describeTelegramError(err)
			s.logger.Warn("telegram_sign_out_failed",
				"rpc_op", "auth.logOut",
				"rpc_code", code,
				"rpc_type", rpcType,
				"reason", reason,
				"error", err.Error(),
			)
		}
	}
	err := s.Close()
	if sessionPath != "" {
		if rmErr := os.Remove(sessionPath); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			s.logger.Warn("session_file_remove_failed",
				"reason", "failed to delete local session file",
				"error", rmErr.Error(),
			)
		}
	}
	s.logger.Info("telegram_signed_out")
	return err
}

// Close tears down the active MTProto connection.
func (s *MTProtoService) Close() error {
	s.mu.Lock()
	cancel := s.cancelRun
	done := s.runDone
	s.client = nil
	s.api = nil
	s.cancelRun = nil
	s.runDone = nil
	s.phoneCodeHash = ""
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		<-done
	}
	return nil
}

func (s *MTProtoService) requireAPI() (*tg.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.api == nil {
		return nil, errors.New("Telegram client is not connected")
	}
	return s.api, nil
}

func (s *MTProtoService) now() time.Time {
	if s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

func (s *MTProtoService) sleep(ctx context.Context, d time.Duration) error {
	if s.sleepFn != nil {
		return s.sleepFn(ctx, d)
	}
	return sleepWithContext(ctx, d)
}

func (s *MTProtoService) maxFloodWait() time.Duration {
	if s.maxAutoFloodWait > 0 {
		return s.maxAutoFloodWait
	}
	return defaultMaxAutoFloodWait
}

func (s *MTProtoService) acquireRPCSlot(ctx context.Context) (func(), error) {
	if s.rpcSem == nil {
		return func() {}, nil
	}
	select {
	case s.rpcSem <- struct{}{}:
		return func() { <-s.rpcSem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (s *MTProtoService) reserveGlobalTokenLocked(now time.Time) time.Duration {
	if s.globalLastRefill.IsZero() {
		s.globalTokens = globalTokenBurst
		s.globalLastRefill = now
	} else if elapsed := now.Sub(s.globalLastRefill); elapsed > 0 {
		s.globalTokens += elapsed.Seconds() * globalTokenRefillRate
		if s.globalTokens > globalTokenBurst {
			s.globalTokens = globalTokenBurst
		}
		s.globalLastRefill = now
	}

	if s.globalTokens >= 1.0 {
		s.globalTokens -= 1.0
		return 0
	}
	deficit := 1.0 - s.globalTokens
	wait := time.Duration(math.Ceil((deficit / globalTokenRefillRate) * float64(time.Second)))
	s.globalTokens = 0
	s.globalLastRefill = now.Add(wait)
	return wait
}

func (s *MTProtoService) pendingPaceWait(op string) (wait time.Duration, isFlood bool, exceededErr error) {
	s.paceMu.Lock()
	defer s.paceMu.Unlock()

	now := s.now()
	var opWait time.Duration

	if s.opPaces != nil {
		if st, ok := s.opPaces[op]; ok {
			if st.floodUntil.After(now) {
				rem := st.floodUntil.Sub(now)
				if rem > s.maxFloodWait() {
					secs := int(math.Ceil(rem.Seconds()))
					return 0, true, tgerr.New(420, fmt.Sprintf("FLOOD_WAIT_%d", secs))
				}
				opWait = rem
				isFlood = true
			}
			if !st.lastUsed.IsZero() && now.Sub(st.lastUsed) >= adaptivePaceIdleReset {
				st.interval = 0
				st.nextAt = time.Time{}
			}
			if st.nextAt.After(now) {
				if d := st.nextAt.Sub(now); d > opWait {
					opWait = d
				}
			}
		}
	}

	globalWait := s.reserveGlobalTokenLocked(now.Add(opWait))
	total := opWait + globalWait
	return total, isFlood, nil
}

func (s *MTProtoService) recordOpSuccess(op string) {
	s.paceMu.Lock()
	defer s.paceMu.Unlock()

	if s.opPaces == nil {
		s.opPaces = make(map[string]*opPaceState)
	}
	st, ok := s.opPaces[op]
	if !ok {
		st = &opPaceState{}
		s.opPaces[op] = st
	}
	effectiveInterval := baseOpIntervals[op]
	if st.interval > effectiveInterval {
		effectiveInterval = st.interval
	}
	now := s.now()
	st.lastUsed = now
	if effectiveInterval > 0 {
		st.nextAt = now.Add(effectiveInterval)
	}
}

func (s *MTProtoService) recordOpFloodWait(op string, wait time.Duration) {
	s.paceMu.Lock()
	defer s.paceMu.Unlock()

	if s.opPaces == nil {
		s.opPaces = make(map[string]*opPaceState)
	}
	st, ok := s.opPaces[op]
	if !ok {
		st = &opPaceState{}
		s.opPaces[op] = st
	}
	interval := wait + adaptivePaceMargin
	if interval > adaptivePaceMax {
		interval = adaptivePaceMax
	}
	if interval > st.interval {
		st.interval = interval
	}
	now := s.now()
	st.lastUsed = now
	st.nextAt = now.Add(st.interval)
	floodUntil := now.Add(wait + floodWaitMargin)
	if floodUntil.After(st.floodUntil) {
		st.floodUntil = floodUntil
	}
}

func (s *MTProtoService) callWithRetry(ctx context.Context, op string, fn func() error) error {
	const maxAttempts = 5
	backoff := 500 * time.Millisecond

	release, err := s.acquireRPCSlot(ctx)
	if err != nil {
		return err
	}
	defer release()

	if paceWait, isFlood, exceededErr := s.pendingPaceWait(op); exceededErr != nil {
		s.logger.Warn("telegram_flood_wait_active_block",
			"op", op,
			"error", exceededErr.Error(),
		)
		return exceededErr
	} else if paceWait > 0 {
		s.logger.Debug("telegram_pace_wait",
			"op", op,
			"wait_ms", paceWait.Milliseconds(),
			"flood_wait", isFlood,
		)
		cleaner.NotifyWait(ctx, cleaner.WaitNotice{
			Op:        op,
			Duration:  paceWait,
			FloodWait: isFlood,
		})
		if err := s.sleep(ctx, paceWait); err != nil {
			return err
		}
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := fn()
		if err == nil {
			s.recordOpSuccess(op)
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if wait, ok := tgerr.AsFloodWait(err); ok {
			s.recordOpFloodWait(op, wait)
			if wait > s.maxFloodWait() {
				s.logger.Warn("telegram_flood_wait_exceeded_limit",
					"op", op,
					"attempt", attempt,
					"wait_seconds", int(math.Ceil(wait.Seconds())),
					"max_auto_wait_seconds", int(math.Ceil(s.maxFloodWait().Seconds())),
				)
				return err
			}
			pause := wait + floodWaitMargin
			s.logger.Warn("telegram_flood_wait",
				"op", op,
				"attempt", attempt,
				"wait_seconds", int(math.Ceil(wait.Seconds())),
			)
			cleaner.NotifyWait(ctx, cleaner.WaitNotice{
				Op:        op,
				Duration:  pause,
				FloodWait: true,
			})
			if sleepErr := s.sleep(ctx, pause); sleepErr != nil {
				return sleepErr
			}
			continue
		}

		isTransient := tgerr.IsCode(err, 500, 502, 503) ||
			tgerr.Is(err, "RPC_CALL_FAIL", "TIMEOUT", "INTERNAL")
		if !isTransient || attempt == maxAttempts {
			return err
		}

		s.logger.Warn("telegram_rpc_retry",
			"op", op,
			"attempt", attempt,
			"backoff_ms", backoff.Milliseconds(),
			"error", err.Error(),
		)
		if sleepErr := s.sleep(ctx, backoff); sleepErr != nil {
			return sleepErr
		}
		backoff *= 2
	}
	return nil
}

// FetchItems loads all dialogs (paginated) and contacts from Telegram and classifies them.
func (s *MTProtoService) FetchItems(ctx context.Context) ([]cleaner.Item, error) {
	api, err := s.requireAPI()
	if err != nil {
		return nil, err
	}

	var items []cleaner.Item
	userDialogTimestamps := make(map[int64]*int64)
	seenPeers := make(map[string]struct{})
	forbiddenChannels := make(map[int64]*tg.ChannelForbidden)
	dialogOrder := 0
	totalDialogs := 0

	queryFn := dialogs.QueryFunc(func(qCtx context.Context, req dialogs.Request) (tg.MessagesDialogsClass, error) {
		var res tg.MessagesDialogsClass
		err := s.callWithRetry(qCtx, "messages.getDialogs", func() error {
			var callErr error
			res, callErr = api.MessagesGetDialogs(qCtx, &tg.MessagesGetDialogsRequest{
				OffsetDate: req.OffsetDate,
				OffsetID:   req.OffsetID,
				OffsetPeer: req.OffsetPeer,
				Limit:      req.Limit,
			})
			return callErr
		})
		if err == nil && res != nil {
			var chats []tg.ChatClass
			switch v := res.(type) {
			case *tg.MessagesDialogs:
				chats = v.Chats
			case *tg.MessagesDialogsSlice:
				chats = v.Chats
			}
			for _, c := range chats {
				if fch, ok := c.(*tg.ChannelForbidden); ok {
					forbiddenChannels[fch.ID] = fch
				}
			}
		}
		return res, err
	})

	iter := dialogs.NewIterator(queryFn, 100)
	for iter.Next(ctx) {
		elem := iter.Value()
		dlg, ok := elem.Dialog.(*tg.Dialog)
		if !ok {
			continue
		}

		var dialogDatePtr *int64
		if elem.Last != nil {
			if msgDate := elem.Last.GetDate(); msgDate > 0 {
				ts := int64(msgDate)
				dialogDatePtr = &ts
			}
		}

		peerKey, rawDialog := resolveDialogFromEntities(dlg.Peer, elem.Entities, forbiddenChannels, dialogDatePtr)
		if peerKey == "" {
			continue
		}
		if _, dup := seenPeers[peerKey]; dup {
			continue
		}
		seenPeers[peerKey] = struct{}{}
		totalDialogs++

		if rawDialog.User != nil && !rawDialog.User.Bot {
			userDialogTimestamps[rawDialog.User.ID] = dialogDatePtr
		}

		if item, ok := cleaner.ClassifyDialog(rawDialog, dialogOrder); ok {
			items = append(items, item)
		}
		dialogOrder++
	}
	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("fetch dialogs: %w", err)
	}

	var contactsRes tg.ContactsContactsClass
	if err := s.callWithRetry(ctx, "contacts.getContacts", func() error {
		var callErr error
		contactsRes, callErr = api.ContactsGetContacts(ctx, 0)
		return callErr
	}); err != nil {
		return nil, fmt.Errorf("fetch contacts: %w", err)
	}
	if contacts, ok := contactsRes.(*tg.ContactsContacts); ok {
		for order, u := range contacts.Users {
			user, ok := u.(*tg.User)
			if !ok {
				continue
			}
			rawUser := toRawUser(user)
			if item, ok := cleaner.ClassifyContact(rawUser, userDialogTimestamps[user.ID], order); ok {
				items = append(items, item)
			}
		}
	}

	grouped := cleaner.GroupItemsByCategory(items)
	s.logger.Info("dialogs_loaded",
		"total_dialogs", totalDialogs,
		"bots", len(grouped[cleaner.CategoryBot]),
		"channels", len(grouped[cleaner.CategoryChannel]),
		"groups", len(grouped[cleaner.CategoryGroup]),
		"restricted", len(grouped[cleaner.CategoryRestricted]),
		"contacts", len(grouped[cleaner.CategoryContact]),
	)
	return items, nil
}

const (
	defaultDeleteHistoryBatchDelay = 100 * time.Millisecond
	maxDeleteHistoryBatches        = 1000
	maxDeleteHistoryStalledBatches = 3
)

type deleteHistoryFunc func(ctx context.Context, req *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error)

// DeleteBotHistory wipes chat history on both sides for a bot conversation.
func (s *MTProtoService) DeleteBotHistory(ctx context.Context, userID, accessHash int64) error {
	api, err := s.requireAPI()
	if err != nil {
		return wrapActionError("messages.deleteHistory", err)
	}
	err = s.deleteUserHistory(ctx, api, userID, accessHash)
	return wrapActionError("messages.deleteHistory", err)
}

// DeleteContactAndHistory removes a contact and wipes 1-on-1 chat history on both sides.
func (s *MTProtoService) DeleteContactAndHistory(ctx context.Context, userID, accessHash int64) error {
	api, err := s.requireAPI()
	if err != nil {
		return wrapActionError("contacts.deleteContacts", err)
	}
	if err = s.callWithRetry(ctx, "contacts.deleteContacts", func() error {
		_, callErr := api.ContactsDeleteContacts(ctx, []tg.InputUserClass{
			&tg.InputUser{
				UserID:     userID,
				AccessHash: accessHash,
			},
		})
		return callErr
	}); err != nil {
		return wrapActionError("contacts.deleteContacts", err)
	}
	err = s.deleteUserHistory(ctx, api, userID, accessHash)
	return wrapActionError("messages.deleteHistory", err)
}

func (s *MTProtoService) deleteUserHistory(ctx context.Context, api *tg.Client, userID, accessHash int64) error {
	targetPeer := &tg.InputPeerUser{
		UserID:     userID,
		AccessHash: accessHash,
	}
	batches, totalPtsCount, err := deleteHistoryAll(
		ctx,
		s.logger,
		userID,
		targetPeer,
		defaultDeleteHistoryBatchDelay,
		func(callCtx context.Context, req *tg.MessagesDeleteHistoryRequest) (*tg.MessagesAffectedHistory, error) {
			var res *tg.MessagesAffectedHistory
			callErr := s.callWithRetry(callCtx, "messages.deleteHistory", func() error {
				var rpcErr error
				res, rpcErr = api.MessagesDeleteHistory(callCtx, req)
				return rpcErr
			})
			return res, callErr
		},
	)
	if err == nil && batches > 1 {
		s.logger.Info("delete_history_multibatch_completed",
			"user_id", userID,
			"batches", batches,
			"total_pts_count", totalPtsCount,
		)
	}
	return err
}

// deleteHistoryAll repeats messages.deleteHistory until Telegram returns Offset <= 0.
// Telegram deletes large histories in chunks and reports a positive Offset while more messages remain.
func deleteHistoryAll(
	ctx context.Context,
	logger *slog.Logger,
	userID int64,
	targetPeer tg.InputPeerClass,
	batchDelay time.Duration,
	call deleteHistoryFunc,
) (int, int, error) {
	if logger == nil {
		logger = slog.Default()
	}

	var (
		batches       int
		totalPtsCount int
		prevOffset    int
		stalledCount  int
	)

	for {
		if ctx.Err() != nil {
			return batches, totalPtsCount, ctx.Err()
		}
		if batches >= maxDeleteHistoryBatches {
			return batches, totalPtsCount, fmt.Errorf("history deletion exceeded %d batches (remaining offset=%d)", maxDeleteHistoryBatches, prevOffset)
		}

		res, err := call(ctx, &tg.MessagesDeleteHistoryRequest{
			Peer:      targetPeer,
			MaxID:     0,
			JustClear: false,
			Revoke:    true,
		})
		if err != nil {
			return batches, totalPtsCount, err
		}
		batches++

		if res == nil {
			return batches, totalPtsCount, nil
		}

		totalPtsCount += res.PtsCount
		logger.Debug("delete_history_batch",
			"user_id", userID,
			"batch", batches,
			"pts", res.Pts,
			"pts_count", res.PtsCount,
			"remaining_offset", res.Offset,
		)

		if res.Offset <= 0 {
			return batches, totalPtsCount, nil
		}

		if res.PtsCount == 0 && prevOffset > 0 && res.Offset >= prevOffset {
			stalledCount++
			if stalledCount >= maxDeleteHistoryStalledBatches {
				return batches, totalPtsCount, fmt.Errorf("history deletion stalled at offset=%d after %d batches", res.Offset, batches)
			}
		} else {
			stalledCount = 0
		}
		prevOffset = res.Offset

		if batchDelay > 0 {
			select {
			case <-time.After(batchDelay):
			case <-ctx.Done():
				return batches, totalPtsCount, ctx.Err()
			}
		}
	}
}

// LeaveChannel leaves a broadcast channel, supergroup, or gigagroup.
func (s *MTProtoService) LeaveChannel(ctx context.Context, channelID, accessHash int64) error {
	api, err := s.requireAPI()
	if err != nil {
		return wrapActionError("channels.leaveChannel", err)
	}
	err = s.callWithRetry(ctx, "channels.leaveChannel", func() error {
		_, callErr := api.ChannelsLeaveChannel(ctx, &tg.InputChannel{
			ChannelID:  channelID,
			AccessHash: accessHash,
		})
		return callErr
	})
	return wrapActionError("channels.leaveChannel", err)
}

// LeaveLegacyChat removes the current user from a legacy basic group chat.
func (s *MTProtoService) LeaveLegacyChat(ctx context.Context, chatID int64) error {
	api, err := s.requireAPI()
	if err != nil {
		return wrapActionError("messages.deleteChatUser", err)
	}
	err = s.callWithRetry(ctx, "messages.deleteChatUser", func() error {
		_, callErr := api.MessagesDeleteChatUser(ctx, &tg.MessagesDeleteChatUserRequest{
			ChatID: chatID,
			UserID: &tg.InputUserSelf{},
		})
		return callErr
	})
	return wrapActionError("messages.deleteChatUser", err)
}

func wrapActionError(op string, err error) error {
	if err == nil {
		return nil
	}
	reason, code, rpcType := describeTelegramError(err)
	return &cleaner.ActionError{
		Op:      op,
		Reason:  reason,
		RPCCode: code,
		RPCType: rpcType,
		Err:     err,
	}
}

func describeTelegramError(err error) (reason string, rpcCode int, rpcType string) {
	if err == nil {
		return "", 0, ""
	}
	if errors.Is(err, context.Canceled) {
		return "operation canceled", 0, ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "operation timed out", 0, ""
	}
	if rpcErr, ok := tgerr.As(err); ok {
		rpcCode = rpcErr.Code
		rpcType = rpcErr.Type
		switch {
		case rpcErr.Type == "CHANNEL_PRIVATE":
			return "channel is private or user was banned/removed", rpcCode, rpcType
		case rpcErr.Type == "CHANNEL_INVALID":
			return "channel ID or access_hash is invalid", rpcCode, rpcType
		case rpcErr.Type == "USER_NOT_PARTICIPANT":
			return "user is no longer a participant in this chat or channel", rpcCode, rpcType
		case rpcErr.Type == "CHAT_ADMIN_REQUIRED":
			return "admin privileges required for this action", rpcCode, rpcType
		case rpcErr.Type == "CHAT_ID_INVALID":
			return "legacy chat ID is invalid or migrated to a supergroup", rpcCode, rpcType
		case rpcErr.Type == "CHAT_FORBIDDEN":
			return "chat access is forbidden", rpcCode, rpcType
		case rpcErr.Type == "PEER_ID_INVALID":
			return "peer ID or access_hash is invalid", rpcCode, rpcType
		case rpcErr.Type == "USER_ID_INVALID":
			return "user ID or access_hash is invalid", rpcCode, rpcType
		case rpcErr.Type == "USER_DEACTIVATED" || rpcErr.Type == "USER_DEACTIVATED_BAN":
			return "account is deactivated or banned", rpcCode, rpcType
		case rpcErr.Type == "CHANNEL_PUBLIC_GROUP_NA":
			return "channel or supergroup is no longer available", rpcCode, rpcType
		case strings.HasPrefix(rpcErr.Type, "FLOOD_WAIT"):
			return "rate limited by Telegram (flood wait exceeded retry limit)", rpcCode, rpcType
		case rpcErr.Message != "":
			return rpcErr.Message, rpcCode, rpcType
		default:
			return rpcErr.Type, rpcCode, rpcType
		}
	}
	return err.Error(), 0, ""
}

func resolveDialogFromEntities(
	peerID tg.PeerClass,
	entities peer.Entities,
	forbiddenChannels map[int64]*tg.ChannelForbidden,
	dialogDate *int64,
) (string, cleaner.RawDialog) {
	switch p := peerID.(type) {
	case *tg.PeerUser:
		u, ok := entities.User(p.UserID)
		if !ok {
			return "", cleaner.RawDialog{}
		}
		raw := toRawUser(u)
		return fmt.Sprintf("user:%d", u.ID), cleaner.RawDialog{User: &raw, Date: dialogDate}
	case *tg.PeerChannel:
		if ch, ok := entities.Channel(p.ChannelID); ok {
			var datePtr *int64
			if ch.Date > 0 {
				ts := int64(ch.Date)
				datePtr = &ts
			}
			var reasons []cleaner.RestrictionReason
			if rawReasons, ok := ch.GetRestrictionReason(); ok && len(rawReasons) > 0 {
				reasons = make([]cleaner.RestrictionReason, len(rawReasons))
				for i, r := range rawReasons {
					reasons[i] = cleaner.RestrictionReason{
						Platform: r.Platform,
						Reason:   r.Reason,
						Text:     r.Text,
					}
				}
			}
			raw := cleaner.RawChannel{
				ID:                 ch.ID,
				AccessHash:         ch.AccessHash,
				Title:              ch.Title,
				Creator:            ch.Creator,
				Broadcast:          ch.Broadcast,
				Megagroup:          ch.Megagroup,
				Gigagroup:          ch.Gigagroup,
				Restricted:         ch.Restricted,
				RestrictionReasons: reasons,
				Date:               datePtr,
			}
			return fmt.Sprintf("channel:%d", ch.ID), cleaner.RawDialog{Channel: &raw, Date: dialogDate}
		}
		if fch, ok := forbiddenChannels[p.ChannelID]; ok {
			raw := cleaner.RawChannel{
				ID:         fch.ID,
				AccessHash: fch.AccessHash,
				Title:      fch.Title,
				Broadcast:  fch.Broadcast,
				Megagroup:  fch.Megagroup,
				Forbidden:  true,
			}
			return fmt.Sprintf("channel:%d", fch.ID), cleaner.RawDialog{Channel: &raw, Date: dialogDate}
		}
		return "", cleaner.RawDialog{}
	case *tg.PeerChat:
		chat, ok := entities.Chat(p.ChatID)
		if !ok {
			return "", cleaner.RawDialog{}
		}
		var datePtr *int64
		if chat.Date > 0 {
			ts := int64(chat.Date)
			datePtr = &ts
		}
		raw := cleaner.RawChat{
			ID:    chat.ID,
			Title: chat.Title,
			Date:  datePtr,
		}
		return fmt.Sprintf("chat:%d", chat.ID), cleaner.RawDialog{Chat: &raw, Date: dialogDate}
	default:
		return "", cleaner.RawDialog{}
	}
}

func toRawUser(u *tg.User) cleaner.RawUser {
	return cleaner.RawUser{
		ID:         u.ID,
		AccessHash: u.AccessHash,
		Bot:        u.Bot,
		Self:       u.Self,
		Deleted:    u.Deleted,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		Username:   u.Username,
	}
}
