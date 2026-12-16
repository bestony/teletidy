package cleaner

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// FormatDateSuffix formats a UTC Unix timestamp as "  (YYYY-MM-DD)".
// Returns an empty string when ts is nil.
func FormatDateSuffix(ts *int64) string {
	if ts == nil {
		return ""
	}
	t := time.Unix(*ts, 0).UTC()
	return fmt.Sprintf("  (%s)", t.Format("2006-01-02"))
}

// ExtractSortTimestamp returns the best available join or activity timestamp for a dialog.
//   - Channel / Supergroup: channel.Date (join date in Telegram API)
//   - Legacy Chat: chat.Date (group creation date)
//   - Bot (User): dialog.Date (last message date)
func ExtractSortTimestamp(dialog RawDialog) *int64 {
	if dialog.Channel != nil && dialog.Channel.Date != nil {
		v := *dialog.Channel.Date
		return &v
	}
	if dialog.Chat != nil && dialog.Chat.Date != nil {
		v := *dialog.Chat.Date
		return &v
	}
	if dialog.Date != nil {
		v := *dialog.Date
		return &v
	}
	return nil
}

// ExtractRestrictionInfo extracts normalized restriction metadata from a RawChannel.
// Returns nil when the channel is not restricted.
func ExtractRestrictionInfo(ch *RawChannel) *RestrictionInfo {
	if ch == nil {
		return nil
	}
	if !ch.Restricted && len(ch.RestrictionReasons) == 0 {
		return nil
	}

	scopeSet := make(map[string]struct{})
	reasonSet := make(map[string]struct{})
	isToS := false

	for _, entry := range ch.RestrictionReasons {
		platform := strings.ToLower(strings.TrimSpace(entry.Platform))
		reason := strings.ToLower(strings.TrimSpace(entry.Reason))
		text := strings.ToLower(strings.TrimSpace(entry.Text))

		if reason != "" {
			reasonSet[reason] = struct{}{}
		}
		if reason == "terms" || strings.Contains(text, "terms of service") {
			isToS = true
			scopeSet["all"] = struct{}{}
		}

		switch platform {
		case "all":
			scopeSet["all"] = struct{}{}
		case "ios", "appstore":
			scopeSet["ios"] = struct{}{}
		default:
			if platform != "" {
				scopeSet[platform] = struct{}{}
			}
		}
	}

	if len(scopeSet) == 0 {
		scopeSet["all"] = struct{}{}
	}

	var tags []string
	if _, ok := scopeSet["all"]; ok {
		if isToS {
			tags = append(tags, "All-Platform · ToS")
		} else {
			tags = append(tags, "All-Platform")
		}
	}
	if _, ok := scopeSet["ios"]; ok {
		tags = append(tags, "iOS")
	}

	var otherScopes []string
	for sc := range scopeSet {
		if sc != "all" && sc != "ios" {
			otherScopes = append(otherScopes, sc)
		}
	}
	sort.Strings(otherScopes)
	tags = append(tags, otherScopes...)

	scopes := make([]string, 0, len(scopeSet))
	for sc := range scopeSet {
		scopes = append(scopes, sc)
	}
	sort.Strings(scopes)

	reasons := make([]string, 0, len(reasonSet))
	for r := range reasonSet {
		reasons = append(reasons, r)
	}
	sort.Strings(reasons)

	tag := "Restricted"
	if len(tags) > 0 {
		tag = strings.Join(tags, ", ")
	}

	return &RestrictionInfo{
		Scopes:  scopes,
		Reasons: reasons,
		IsToS:   isToS,
		Tag:     tag,
	}
}

// MatchesRestrictedFilter reports whether an item matches the active Restricted platform filter.
func MatchesRestrictedFilter(item Item, filter RestrictedFilter) bool {
	if filter == FilterAll || filter == "" {
		return true
	}
	hasScope := func(target string) bool {
		for _, sc := range item.RestrictionScopes {
			if sc == target {
				return true
			}
		}
		return false
	}
	switch filter {
	case FilterAllPlatform:
		return hasScope("all")
	case FilterIOS:
		return hasScope("ios")
	default:
		return true
	}
}

// ClassifyDialog classifies a Telegram dialog into bot, channel, group, or restricted.
// Returns (Item{}, false) for private users and owned channels/supergroups.
func ClassifyDialog(dialog RawDialog, order int) (Item, bool) {
	joinTS := ExtractSortTimestamp(dialog)
	dateSuffix := FormatDateSuffix(joinTS)

	if dialog.User != nil {
		u := dialog.User
		if !u.Bot {
			// Skip private users.
			return Item{}, false
		}
		username := u.Username
		if username == "" {
			username = "no_username"
		}
		baseName := strings.TrimSpace(fmt.Sprintf("🤖 %s @%s", u.FirstName, username))
		return Item{
			ID:            u.ID,
			AccessHash:    u.AccessHash,
			Category:      CategoryBot,
			EntityKind:    EntityUser,
			Name:          baseName + dateSuffix,
			JoinTimestamp: joinTS,
			Order:         order,
		}, true
	}

	if dialog.Channel != nil {
		ch := dialog.Channel
		if ch.Creator {
			// Skip owned channels and supergroups.
			return Item{}, false
		}
		title := ch.Title
		if title == "" {
			title = fmt.Sprintf("%d", ch.ID)
		}

		if info := ExtractRestrictionInfo(ch); info != nil {
			return Item{
				ID:                 ch.ID,
				AccessHash:         ch.AccessHash,
				Category:           CategoryRestricted,
				EntityKind:         EntityChannel,
				Name:               fmt.Sprintf("🚫 %s [%s]%s", title, info.Tag, dateSuffix),
				RestrictionScopes:  info.Scopes,
				RestrictionReasons: info.Reasons,
				JoinTimestamp:      joinTS,
				Order:              order,
			}, true
		}

		if ch.Broadcast && !ch.Gigagroup {
			return Item{
				ID:            ch.ID,
				AccessHash:    ch.AccessHash,
				Category:      CategoryChannel,
				EntityKind:    EntityChannel,
				Name:          fmt.Sprintf("📢 %s%s", title, dateSuffix),
				JoinTimestamp: joinTS,
				Order:         order,
			}, true
		}
		return Item{
			ID:            ch.ID,
			AccessHash:    ch.AccessHash,
			Category:      CategoryGroup,
			EntityKind:    EntityChannel,
			Name:          fmt.Sprintf("👥 %s%s", title, dateSuffix),
			JoinTimestamp: joinTS,
			Order:         order,
		}, true
	}

	if dialog.Chat != nil {
		chat := dialog.Chat
		title := chat.Title
		if title == "" {
			title = fmt.Sprintf("%d", chat.ID)
		}
		return Item{
			ID:            chat.ID,
			Category:      CategoryGroup,
			EntityKind:    EntityChat,
			Name:          fmt.Sprintf("👥 %s%s", title, dateSuffix),
			JoinTimestamp: joinTS,
			Order:         order,
		}, true
	}

	return Item{}, false
}

// ClassifyContact classifies a Telegram contact User into a cleanable contact item.
// Skips self (Saved Messages) and bot accounts.
func ClassifyContact(user RawUser, dialogTimestamp *int64, order int) (Item, bool) {
	if user.Self || user.Bot {
		return Item{}, false
	}

	var displayName string
	if user.Deleted {
		displayName = fmt.Sprintf("Deleted Account (%d)", user.ID)
	} else {
		var parts []string
		if user.FirstName != "" {
			parts = append(parts, user.FirstName)
		}
		if user.LastName != "" {
			parts = append(parts, user.LastName)
		}
		displayName = strings.TrimSpace(strings.Join(parts, " "))
		if displayName == "" {
			displayName = fmt.Sprintf("%d", user.ID)
		}
	}

	usernamePart := ""
	if user.Username != "" {
		usernamePart = " @" + user.Username
	}

	var tsCopy *int64
	if dialogTimestamp != nil {
		v := *dialogTimestamp
		tsCopy = &v
	}
	dateSuffix := FormatDateSuffix(tsCopy)

	return Item{
		ID:            user.ID,
		AccessHash:    user.AccessHash,
		Category:      CategoryContact,
		EntityKind:    EntityUser,
		Name:          fmt.Sprintf("👤 %s%s%s", displayName, usernamePart, dateSuffix),
		JoinTimestamp: tsCopy,
		Order:         order,
	}, true
}

// GroupItemsByCategory groups items by Category while preserving input order.
func GroupItemsByCategory(items []Item) map[Category][]Item {
	grouped := make(map[Category][]Item, len(Tabs))
	for _, t := range Tabs {
		grouped[t.Category] = nil
	}
	for _, item := range items {
		if _, ok := grouped[item.Category]; ok {
			grouped[item.Category] = append(grouped[item.Category], item)
		}
	}
	return grouped
}

// SortItems returns a new slice sorted by default order, join_asc, or join_desc.
// Items without a timestamp are always placed at the end.
func SortItems(items []Item, mode SortMode) []Item {
	out := make([]Item, len(items))
	copy(out, items)

	switch mode {
	case SortDefault:
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].Order < out[j].Order
		})
	case SortJoinAsc:
		sort.SliceStable(out, func(i, j int) bool {
			aHas := out[i].JoinTimestamp != nil
			bHas := out[j].JoinTimestamp != nil
			if aHas != bHas {
				return aHas
			}
			if aHas && *out[i].JoinTimestamp != *out[j].JoinTimestamp {
				return *out[i].JoinTimestamp < *out[j].JoinTimestamp
			}
			return out[i].Order < out[j].Order
		})
	case SortJoinDesc:
		sort.SliceStable(out, func(i, j int) bool {
			aHas := out[i].JoinTimestamp != nil
			bHas := out[j].JoinTimestamp != nil
			if aHas != bHas {
				return aHas
			}
			if aHas && *out[i].JoinTimestamp != *out[j].JoinTimestamp {
				return *out[i].JoinTimestamp > *out[j].JoinTimestamp
			}
			return out[i].Order < out[j].Order
		})
	}
	return out
}
