package postgres

import (
	"context"
	"golang-test-task/internal/errs"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAdapter struct {
	pool *pgxpool.Pool
}

func NewPostgresAdapter(pool *pgxpool.Pool) *PostgresAdapter {
	return &PostgresAdapter{
		pool: pool,
	}
}

func (a *PostgresAdapter) SaveNum(ctx context.Context, num int) error {
	sql, args, err := sq.Insert("numbers").
		Columns("value").
		Values(num).
		PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		return errs.WithOp(err)
	}

	_, err = a.pool.Exec(ctx, sql, args...)
	if err != nil {
		return errs.WithOp(err)
	}

	return nil
}

func (a *PostgresAdapter) GetNums(ctx context.Context) ([]int, error) {
	sql, args, err := sq.Select("value").
		From("numbers").
		OrderBy("value").
		ToSql()
	if err != nil {
		return nil, errs.WithOp(err)
	}

	rows, err := a.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, errs.WithOp(err)
	}

	nums, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (int, error) {
		var n int
		err = row.Scan(&n)
		return n, err
	})
	if err != nil {
		return nil, errs.WithOp(err)
	}
	
	return nums, nil
}
