package cleaner

import (
	"context"
	"time"
)

// Category identifies one of the four cleanable Telegram item groups.
type Category string

const (
	CategoryBot        Category = "bot"
	CategoryChannel    Category = "channel"
	CategoryGroup      Category = "group"
	CategoryRestricted Category = "restricted"
	CategoryContact    Category = "contact"
)

// TabConfig describes a UI tab for a Category.
type TabConfig struct {
	Category  Category
	Label     string
	EmptyText string
}

// Tabs defines the fixed display order of cleanup tabs.
var Tabs = []TabConfig{
	{Category: CategoryBot, Label: "Bot", EmptyText: "No bots found."},
	{Category: CategoryChannel, Label: "Channel", EmptyText: "No channels found."},
	{Category: CategoryGroup, Label: "Group", EmptyText: "No groups found."},
	{Category: CategoryRestricted, Label: "Restricted", EmptyText: "No restricted chats found."},
	{Category: CategoryContact, Label: "Contact", EmptyText: "No contacts found."},
}

// RestrictedFilter controls which restricted chats are visible in the Restricted tab.
type RestrictedFilter string

const (
	FilterAll         RestrictedFilter = "all"
	FilterAllPlatform RestrictedFilter = "all_platform"
	FilterIOS         RestrictedFilter = "ios"
)

// RestrictedFilterOption describes a selectable filter in the Restricted tab.
type RestrictedFilterOption struct {
	Filter RestrictedFilter
	Label  string
}

// RestrictedFilterOptions defines the Restricted tab filter choices in display order.
var RestrictedFilterOptions = []RestrictedFilterOption{
	{Filter: FilterAll, Label: "All"},
	{Filter: FilterAllPlatform, Label: "All-Platform Ban"},
	{Filter: FilterIOS, Label: "iOS Restricted"},
}

// TabLabel returns the display label for a category.
func TabLabel(cat Category) string {
	for _, t := range Tabs {
		if t.Category == cat {
			return t.Label
		}
	}
	return string(cat)
}

// SortMode controls how items are ordered in each tab.
type SortMode string

const (
	SortDefault  SortMode = "default"
	SortJoinAsc  SortMode = "join_asc"
	SortJoinDesc SortMode = "join_desc"
)

// SortOption describes a selectable sort mode in the UI.
type SortOption struct {
	Mode  SortMode
	Label string
}

// SortOptions defines the available sort modes in display order.
var SortOptions = []SortOption{
	{Mode: SortDefault, Label: "Default"},
	{Mode: SortJoinAsc, Label: "Join Date ↑ (Oldest)"},
	{Mode: SortJoinDesc, Label: "Join Date ↓ (Newest)"},
}

// EntityKind identifies the underlying Telegram entity type for cleanup dispatch.
type EntityKind string

const (
	EntityUser    EntityKind = "user"
	EntityChannel EntityKind = "channel"
	EntityChat    EntityKind = "chat"
)

// RestrictionReason mirrors Telegram's restrictionReason fields.
type RestrictionReason struct {
	Platform string
	Reason   string
	Text     string
}

// RestrictionInfo holds normalized restriction scopes and display tag for a channel/group.
type RestrictionInfo struct {
	Scopes  []string
	Reasons []string
	IsToS   bool
	Tag     string
}

// Item is a single classified Telegram dialog or contact ready for cleanup.
type Item struct {
	ID                 int64
	AccessHash         int64
	Category           Category
	EntityKind         EntityKind
	Name               string
	RestrictionScopes  []string
	RestrictionReasons []string
	JoinTimestamp      *int64
	Order              int
}

// CleanupResult tracks counts and succeeded IDs for a cleanup run.
type CleanupResult struct {
	DeletedBots     int
	LeftChannels    int
	LeftGroups      int
	LeftRestricted  int
	DeletedContacts int
	Failed          int
	SucceededIDs    map[int64]struct{}
}

// NewCleanupResult returns an initialized CleanupResult.
func NewCleanupResult() CleanupResult {
	return CleanupResult{
		SucceededIDs: make(map[int64]struct{}),
	}
}

// RawUser is a transport-neutral representation of a Telegram User entity.
type RawUser struct {
	ID         int64
	AccessHash int64
	Bot        bool
	Self       bool
	Deleted    bool
	FirstName  string
	LastName   string
	Username   string
}

// RawChannel is a transport-neutral representation of a Telegram Channel/Supergroup entity.
type RawChannel struct {
	ID                 int64
	AccessHash         int64
	Title              string
	Creator            bool
	Broadcast          bool
	Megagroup          bool
	Gigagroup          bool
	Restricted         bool
	RestrictionReasons []RestrictionReason
	Forbidden          bool
	Date               *int64
}

// RawChat is a transport-neutral representation of a legacy Telegram basic group (Chat).
type RawChat struct {
	ID    int64
	Title string
	Date  *int64
}

// RawDialog is a transport-neutral representation of a Telegram dialog entry.
type RawDialog struct {
	User    *RawUser
	Channel *RawChannel
	Chat    *RawChat
	Date    *int64
}

// Executor dispatches Telegram removal requests for individual items.
type Executor interface {
	DeleteBotHistory(ctx context.Context, userID, accessHash int64) error
	DeleteContactAndHistory(ctx context.Context, userID, accessHash int64) error
	LeaveChannel(ctx context.Context, channelID, accessHash int64) error
	LeaveLegacyChat(ctx context.Context, chatID int64) error
}

// Client combines item fetching and cleanup execution.
type Client interface {
	Executor
	FetchItems(ctx context.Context) ([]Item, error)
}

// WaitNotice describes a rate-limit or adaptive pacing pause during cleanup execution.
type WaitNotice struct {
	Op        string
	Duration  time.Duration
	FloodWait bool
}

type waitObserverKey struct{}

// WithWaitObserver attaches a callback to ctx that is invoked whenever a Telegram RPC
// pauses for FLOOD_WAIT or proactive adaptive pacing.
func WithWaitObserver(ctx context.Context, fn func(WaitNotice)) context.Context {
	if fn == nil {
		return ctx
	}
	return context.WithValue(ctx, waitObserverKey{}, fn)
}

// NotifyWait invokes the wait observer attached to ctx, if any.
func NotifyWait(ctx context.Context, notice WaitNotice) {
	if ctx == nil {
		return
	}
	if fn, ok := ctx.Value(waitObserverKey{}).(func(WaitNotice)); ok && fn != nil {
		fn(notice)
	}
}

// ActionError wraps a cleanup operation error with structured diagnostic fields
// so logs record why leaving or deleting an item failed.
type ActionError struct {
	Op      string
	Reason  string
	RPCCode int
	RPCType string
	Err     error
}

func (e *ActionError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Reason
}

func (e *ActionError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
