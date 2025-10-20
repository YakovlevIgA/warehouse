package repo

import (
	"context"
	"fmt"
	"io/ioutil"
	"path/filepath"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/dbpg"

	"seventhOne/internal/models"
)

type Repository interface {
	SetCurrentUser(ctx context.Context, userID int) error

	CreateItem(ctx context.Context, item *models.Item) (int, error)
	GetItems(ctx context.Context) ([]models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	UpdateItem(ctx context.Context, item *models.Item) error
	DeleteItem(ctx context.Context, id int) error

	GetItemHistory(ctx context.Context, itemID int) ([]models.ItemHistory, error)

	MigrateUp(migrationsDir string) error
	MigrateDown(migrationsDir string) error
}

type repository struct {
	db  *dbpg.DB
	log *zerolog.Logger
}

func NewRepository(db *dbpg.DB, log *zerolog.Logger) (Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("db cannot be nil")
	}
	if err := db.Master.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}
	return &repository{db: db, log: log}, nil
}

func (r *repository) MigrateUp(migrationsDir string) error {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
	if err != nil {
		return fmt.Errorf("failed to read migration files: %w", err)
	}

	for _, file := range files {
		sqlBytes, err := ioutil.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", file, err)
		}

		if _, err := r.db.ExecContext(context.Background(), string(sqlBytes)); err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", file, err)
		}
	}

	return nil
}

func (r *repository) MigrateDown(migrationsDir string) error {
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.down.sql"))
	if err != nil {
		return fmt.Errorf("failed to read rollback files: %w", err)
	}

	for _, file := range files {
		sqlBytes, err := ioutil.ReadFile(file)
		if err != nil {
			return fmt.Errorf("failed to read rollback file %s: %w", file, err)
		}

		if _, err := r.db.ExecContext(context.Background(), string(sqlBytes)); err != nil {
			return fmt.Errorf("failed to rollback migration %s: %w", file, err)
		}
	}

	return nil
}

func (r *repository) SetCurrentUser(ctx context.Context, userID int) error {
	query := `SELECT set_config('app.current_user_id', $1::text, false)`
	if _, err := r.db.ExecContext(ctx, query, fmt.Sprintf("%d", userID)); err != nil {
		return fmt.Errorf("failed to set app.current_user_id: %w", err)
	}
	return nil
}

func (r *repository) CreateItem(ctx context.Context, item *models.Item) (int, error) {
	query := `
		INSERT INTO items (name, description, quantity, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`

	row := r.db.QueryRowContext(ctx, query,
		item.Name,
		item.Description,
		item.Quantity,
		item.CreatedBy,
		item.CreatedAt,
		item.UpdatedAt,
	)

	var id int
	if err := row.Scan(&id); err != nil {
		r.log.Error().Err(err).Msg("failed to insert item")
		return 0, fmt.Errorf("failed to insert item: %w", err)
	}

	return id, nil
}

func (r *repository) GetItems(ctx context.Context) ([]models.Item, error) {
	query := `SELECT id, name, description, quantity, created_by, created_at, updated_at FROM items ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query items: %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var i models.Item
		if err := rows.Scan(&i.ID, &i.Name, &i.Description, &i.Quantity, &i.CreatedBy, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}
		items = append(items, i)
	}

	return items, nil
}

func (r *repository) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	query := `SELECT id, name, description, quantity, created_by, created_at, updated_at FROM items WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)

	var i models.Item
	if err := row.Scan(&i.ID, &i.Name, &i.Description, &i.Quantity, &i.CreatedBy, &i.CreatedAt, &i.UpdatedAt); err != nil {
		return nil, fmt.Errorf("item with id %d not found: %w", id, err)
	}

	return &i, nil
}

func (r *repository) UpdateItem(ctx context.Context, item *models.Item) error {
	query := `
		UPDATE items
		SET name = $1,
			description = $2,
			quantity = $3,
			updated_at = $4
		WHERE id = $5
	`

	res, err := r.db.ExecContext(ctx, query,
		item.Name,
		item.Description,
		item.Quantity,
		item.UpdatedAt,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update item: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("item with id %d not found", item.ID)
	}

	return nil
}

func (r *repository) DeleteItem(ctx context.Context, id int) error {
	query := `DELETE FROM items WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("item with id %d not found", id)
	}

	return nil
}

func (r *repository) GetItemHistory(ctx context.Context, itemID int) ([]models.ItemHistory, error) {
	query := `
		SELECT
    id,
    item_id,
    action,
    COALESCE(old_name, '') AS old_name,
    COALESCE(old_description, '') AS old_description,
    COALESCE(old_quantity, 0) AS old_quantity,
    COALESCE(new_name, '') AS new_name,
    COALESCE(new_description, '') AS new_description,
    COALESCE(new_quantity, 0) AS new_quantity,
    changed_at,
    changed_by,
    created_by
FROM items_history
WHERE item_id = $1
ORDER BY changed_at DESC;`

	rows, err := r.db.QueryContext(ctx, query, itemID)
	if err != nil {
		return nil, fmt.Errorf("failed to query item history: %w", err)
	}
	defer rows.Close()

	var history []models.ItemHistory
	for rows.Next() {
		var h models.ItemHistory
		if err := rows.Scan(
			&h.ID, &h.ItemID, &h.Action,
			&h.OldName, &h.OldDescription, &h.OldQuantity,
			&h.NewName, &h.NewDescription, &h.NewQuantity,
			&h.ChangedAt, &h.ChangedBy, &h.CreatedBy,
		); err != nil {
			return nil, fmt.Errorf("failed to scan item history: %w", err)
		}
		history = append(history, h)
	}

	return history, nil
}
