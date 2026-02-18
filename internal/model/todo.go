package model

type Todo struct {
	ID          string `db:"id" json:"id"`
	Title       string `db:"title" json:"title"`
	Description string `db:"description" json:"description"`
	IsDone      bool   `db:"is_done" json:"is_done"`
	IsArchive   bool   `db:"is_archive" json:"is_archive"`
}
