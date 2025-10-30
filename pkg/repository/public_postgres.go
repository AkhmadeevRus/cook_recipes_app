package repository

import (
	"fmt"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type PublicPostgres struct {
	db *sqlx.DB
}

func NewPublicPostgres(db *sqlx.DB) *PublicPostgres {
	return &PublicPostgres{db: db}
}

func (r *PublicPostgres) GetPublicRecipes() ([]models.Recipe, error) {
	var rows []struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf("SELECT id, user_id, title, description, published, tags FROM %s WHERE published = true", recipesTable)
	err := r.db.Select(&rows, query)
	if err != nil {
		return nil, err
	}

	recipes := make([]models.Recipe, len(rows))
	for i, row := range rows {
		recipes[i] = models.Recipe{
			Id:          row.Id,
			UserId:      row.UserId,
			Title:       row.Title,
			Description: row.Description,
			Published:   row.Published,
			Tags:        []string(row.Tags),
		}
	}

	return recipes, nil
}

func (r *PublicPostgres) GetPublicRecipeById(id int) (models.Recipe, error) {
	var row struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf("SELECT id, user_id, title, description, published, tags FROM %s WHERE id = $1", recipesTable)
	err := r.db.Get(&row, query, id)
	if err != nil {
		return models.Recipe{}, err
	}
	recipe := models.Recipe{
		Id:          row.Id,
		UserId:      row.UserId,
		Title:       row.Title,
		Description: row.Description,
		Published:   row.Published,
		Tags:        []string(row.Tags),
	}

	return recipe, nil
}
