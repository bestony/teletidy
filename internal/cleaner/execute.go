package cleaner

import (
	"context"
	"errors"
	"log/slog"
	"strings"
)

// ExecuteItem dispatches the removal request for a single item and updates result in place.
func ExecuteItem(ctx context.Context, exec Executor, item Item, result *CleanupResult, logger *slog.Logger) bool {
	if result.SucceededIDs == nil {
		result.SucceededIDs = make(map[int64]struct{})
	}
	if logger == nil {
		logger = slog.Default()
	}

	var (
		action string
		err    error
	)
	switch {
	case item.Category == CategoryBot:
		action = "delete_bot_history"
		err = exec.DeleteBotHistory(ctx, item.ID, item.AccessHash)
		if err == nil {
			result.DeletedBots++
		}
	case item.Category == CategoryContact:
		action = "delete_contact_and_history"
		err = exec.DeleteContactAndHistory(ctx, item.ID, item.AccessHash)
		if err == nil {
			result.DeletedContacts++
		}
	case item.EntityKind == EntityChannel:
		action = "leave_channel"
		err = exec.LeaveChannel(ctx, item.ID, item.AccessHash)
		if err == nil {
			switch item.Category {
			case CategoryRestricted:
				result.LeftRestricted++
			case CategoryChannel:
				result.LeftChannels++
			default:
				result.LeftGroups++
			}
		}
	case item.EntityKind == EntityChat:
		action = "leave_legacy_chat"
		err = exec.LeaveLegacyChat(ctx, item.ID)
		if err == nil {
			result.LeftGroups++
		}
	default:
		logger.Warn("skip_unsupported_entity",
			"action", "unsupported",
			"category", item.Category,
			"entity_kind", item.EntityKind,
			"item_id", item.ID,
			"reason", "unsupported entity kind for cleanup",
		)
		result.Failed++
		return false
	}

	if err != nil {
		result.Failed++
		attrs := []any{
			"action", action,
			"category", item.Category,
			"entity_kind", item.EntityKind,
			"item_id", item.ID,
			"has_access_hash", item.AccessHash != 0,
		}
		if len(item.RestrictionScopes) > 0 {
			attrs = append(attrs, "restriction_scopes", strings.Join(item.RestrictionScopes, ","))
		}

		var actionErr *ActionError
		if errors.As(err, &actionErr) {
			if actionErr.Op != "" {
				attrs = append(attrs, "rpc_op", actionErr.Op)
			}
			if actionErr.RPCCode != 0 {
				attrs = append(attrs, "rpc_code", actionErr.RPCCode)
			}
			if actionErr.RPCType != "" {
				attrs = append(attrs, "rpc_type", actionErr.RPCType)
			}
			if actionErr.Reason != "" {
				attrs = append(attrs, "reason", actionErr.Reason)
			} else {
				attrs = append(attrs, "reason", err.Error())
			}
		} else {
			attrs = append(attrs, "reason", err.Error())
		}
		attrs = append(attrs, "error", err.Error())

		logger.Error("cleanup_item_failed", attrs...)
		return false
	}

	result.SucceededIDs[item.ID] = struct{}{}
	logger.Info("cleanup_item_succeeded",
		"action", action,
		"category", item.Category,
		"entity_kind", item.EntityKind,
		"item_id", item.ID,
	)
	return true
}

// ExecuteCleanup executes removal requests for all selected items, continuing after errors.
func ExecuteCleanup(ctx context.Context, exec Executor, items []Item, logger *slog.Logger) CleanupResult {
	result := NewCleanupResult()
	if logger == nil {
		logger = slog.Default()
	}

	for _, item := range items {
		if ctx.Err() != nil {
			break
		}
		ExecuteItem(ctx, exec, item, &result, logger)
	}

	logger.Info("cleanup_completed",
		"deleted_bots", result.DeletedBots,
		"left_channels", result.LeftChannels,
		"left_groups", result.LeftGroups,
		"left_restricted", result.LeftRestricted,
		"deleted_contacts", result.DeletedContacts,
		"failed", result.Failed,
	)
	return result
}
