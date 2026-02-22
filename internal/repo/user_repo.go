package repo

import (
	"context"
	"time"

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

func (r *UserRepo) GetByID(ctx context.Context, id string) (string, time.Time, error) {
	var email string
	var createdAt time.Time

	err := r.db.QueryRow(ctx,
		`select email, created_at from users where id = $1`,
		id,
	).Scan(&email, &createdAt)

	return email, createdAt, err
}
