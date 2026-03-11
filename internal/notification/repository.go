package notification

import (
	"context"
	"fmt"

	"github.com/artiomcovali/rideshare/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, notif *models.Notification) error {
	err := r.db.QueryRow(ctx,
		`INSERT INTO notifications (user_id, type, message)
		 VALUES ($1, $2, $3)
		 RETURNING id, read, created_at`,
		notif.UserID, notif.Type, notif.Message,
	).Scan(&notif.ID, &notif.Read, &notif.CreatedAt)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}
	return nil
}

func (r *Repository) ListByUser(ctx context.Context, userID int) ([]models.Notification, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, type, message, read, created_at
		 FROM notifications WHERE user_id = $1
		 ORDER BY created_at DESC LIMIT 50`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Message, &n.Read, &n.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, nil
}

func (r *Repository) MarkAsRead(ctx context.Context, notifID, userID int) error {
	result, err := r.db.Exec(ctx,
		`UPDATE notifications SET read = TRUE WHERE id = $1 AND user_id = $2`,
		notifID, userID,
	)
	if err != nil {
		return fmt.Errorf("mark as read: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("notification not found")
	}
	return nil
}
