package repositories

import (
	"context"
	"fmt"

	"github.com/gianged/cdms-takehome/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const itemColumns = "item_id, version, name, description, quantity, create_at, update_at"

type ItemRepository struct {
	pool *pgxpool.Pool
}

type ItemFields struct {
	Name        string
	Description string
	Quantity    int32
}

func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{pool: pool}
}

func (r *ItemRepository) GetList(ctx context.Context) ([]models.Item, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+itemColumns+` FROM items ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("List items: %w", err)
	}

	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Item, error) {
		return scanItem(row)
	})
	if err != nil {
		return nil, fmt.Errorf("List items: %w", err)
	}

	return items, nil
}

func (r *ItemRepository) GetById(ctx context.Context, id string) (models.Item, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+itemColumns+` FROM items where id = $1`, id)

	item, err := scanItem(row)
	if err != nil {
		return models.Item{}, fmt.Errorf("Get item: %w", err)
	}

	return item, nil
}

func (r *ItemRepository) Upsert(ctx context.Context, itemId string, fields ItemFields) (int64, error) {
	row, err := r.pool.Exec(ctx, `
		INSERT INTO items (item_id, version, name, description, quantity)
		VALUES ($1, 1, $2, $3, $4)
		ON CONFLICT (item_id) DO UPDATE
		SET name = EXCLUDED.name,
			description = EXCLUDED.description,
			quantity = EXCLUDED.quantity,
			version = items.version + 1,
			update_at = statement_timestamp()
		WHERE (items.name, items.description, items.quantity)
			IS DISTINCT FROM
			(EXCLUDED.name, EXCLUDED.description, EXCLUDED.quantity)`,
		itemId, fields.Name, fields.Description, fields.Quantity)
	if err != nil {
		return 0, fmt.Errorf("Upsert uitem %s: %w", itemId, err)
	}

	return row.RowsAffected(), nil
}

// Deprecated: see `Upsert`, I write this before upsert but I will just leave it here.
func (r *ItemRepository) Update(ctx context.Context, id string, fields ItemFields) (models.Item, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE items
		SET name = $2,
			description = $3,
			quantity = $4,
			version = version + 1,
			update_at = statement_timestamp()
		WHERE id = $1
		RETURNING `+itemColumns,
		id, fields.Name, fields.Description, fields.Quantity,
	)

	item, err := scanItem(row)
	if err != nil {
		return models.Item{}, fmt.Errorf("Update item: %w", err)
	}

	return item, nil
}

// Deprecated: see `Upsert`, I write this before upsert but I will just leave it here.
func (r *ItemRepository) Create(ctx context.Context, itemId string, fields ItemFields) (models.Item, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO items (item_id, version, name, description, quantity)
		VALUES ($1, 1, $2, $3, $4)
		RETURN `+itemColumns,
		itemId, fields.Name, fields.Description, fields.Quantity,
	)

	item, err := scanItem(row)
	if err != nil {
		return models.Item{}, fmt.Errorf("Create item: %w", err)
	}

	return item, nil
}

func scanItem(row pgx.Row) (models.Item, error) {
	var item models.Item
	err := row.Scan(
		&item.Id,
		&item.ItemId,
		&item.Version,
		&item.Name,
		&item.Description,
		&item.Quantity,
		&item.CreateAt,
		&item.UpdateAt,
	)

	return item, err
}
