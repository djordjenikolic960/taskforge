package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, id, email, passwordHash string) error {
	_, err := r.db.Exec(ctx,
		`insert into users (id, email, password_hash) values ($1, $2, $3)`,
		id, email, passwordHash,
	)
	return err
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (id string, passwordHash string, err error) {
	err = r.db.QueryRow(ctx,
		`select id, password_hash from users where email = $1`,
		email,
	).Scan(&id, &passwordHash)
	return
}
