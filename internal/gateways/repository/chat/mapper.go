package chat

import (
	"github.com/reddawnairsoft/identity-service/internal/domain/model"
	"github.com/reddawnairsoft/identity-service/internal/gateways/repository/sql"
)

// toDomain rebuilds the bound chat from a stored row. The row identifier stays
// behind: a single row always holds the binding, so it carries no meaning
// beyond the table.
func toDomain(row sql.Chat) model.Chat {
	return model.Chat{
		TelegramID: row.TelegramID,
		ChatType:   row.ChatType,
		Title:      row.Title,
		ThreadID:   row.ThreadID,
		Active:     row.Active,
		CreatedAt:  row.CreatedAt,
	}
}
