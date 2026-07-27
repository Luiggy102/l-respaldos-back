package database

import "database/sql"

type Repo struct {
	db *sql.DB
}

func NewPostgresRepo(url string) (*Repo, error) { // constructor
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}
	return &Repo{db: db}, nil
}

// close the PostgresRepo db
func (repo *Repo) Close() error {
	err := repo.db.Close()
	if err != nil {
		return err
	}
	return nil
}
