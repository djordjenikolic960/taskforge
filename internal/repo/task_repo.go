package repo

import (
	"context"

	"github.com/djordjenikolic960/taskforge/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepo struct {
	db *pgxpool.Pool
}

func NewTaskRepo(db *pgxpool.Pool) *TaskRepo { return &TaskRepo{db: db} }

// type Task struct {
// 	ID        string
// 	UserID    string
// 	Title     string
// 	Done      bool
// 	CreatedAt time.Time
// }

func (r *TaskRepo) Create(ctx context.Context, id, userID, title string) error {
	_, err := r.db.Exec(ctx,
		`insert into tasks (id, user_id, title) values ($1, $2, $3)`,
		id, userID, title,
	)
	return err
}

func (r *TaskRepo) ListByUser(ctx context.Context, userID string) ([]domain.Task, error) {
	rows, err := r.db.Query(ctx,
		`select id, user_id, title, done, created_at
		 from tasks
		 where user_id = $1
		 order by created_at desc`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
