package repository

import (
	"fmt"
	"strings"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type RecipePostgres struct {
	db *sqlx.DB
}

func NewRecipePostgres(db *sqlx.DB) *RecipePostgres {
	return &RecipePostgres{db: db}
}

func (r *RecipePostgres) CreateRecipe(userId int, recipe models.Recipe) (int, error) {
	var id int
	query := fmt.Sprintf("INSERT INTO %s (user_id, title, description, tags) VALUES ($1, $2, $3, $4) RETURNING id", recipesTable)
	row := r.db.QueryRow(query, userId, recipe.Title, recipe.Description, pq.Array(recipe.Tags))
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *RecipePostgres) GetRecipes(userId int) ([]models.Recipe, error) {
	var rows []struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf("SELECT id, user_id, title, description, published, tags FROM %s WHERE user_id = $1", recipesTable)
	err := r.db.Select(&rows, query, userId)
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

func (r *RecipePostgres) GetRecipeById(userId, id int) (models.Recipe, error) {
	var row struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf("SELECT id, user_id, title, description, published, tags FROM %s WHERE user_id = $1 AND id = $2", recipesTable)
	err := r.db.Get(&row, query, userId, id)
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

func (r *RecipePostgres) DeleteRecipe(userId, id int) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE user_id = $1 and id = $2", recipesTable)
	_, err := r.db.Exec(query, userId, id)
	return err
}

func (r *RecipePostgres) UpdateRecipe(userId, id int, input models.UpdateRecipe) error {
	setValues := make([]string, 0)
	args := make([]interface{}, 0)
	argId := 1

	if input.Title != nil {
		setValues = append(setValues, fmt.Sprintf("title=$%d", argId))
		args = append(args, *input.Title)
		argId++
	}
	if input.Description != nil {
		setValues = append(setValues, fmt.Sprintf("description=$%d", argId))
		args = append(args, *input.Description)
		argId++
	}
	if input.Tags != nil {
		setValues = append(setValues, fmt.Sprintf("tags=$%d", argId))
		tagsArr := pq.StringArray(*input.Tags)
		args = append(args, tagsArr)
		argId++
	}

	setQuery := strings.Join(setValues, ", ")

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id=$%d AND user_id=$%d", recipesTable, setQuery, argId, argId+1)
	args = append(args, id, userId)
	_, err := r.db.Exec(query, args...)
	return err
}

func (r *RecipePostgres) PublishRecipe(userId, id int) error {
	query := fmt.Sprintf("UPDATE %s SET published=true WHERE id = $1 AND user_id = $2", recipesTable)
	_, err := r.db.Exec(query, id, userId)
	if err != nil {
		return err
	}
	return nil
}

func (r *RecipePostgres) UnpublishRecipe(userId, id int) error {
	query := fmt.Sprintf("UPDATE %s SET published=false WHERE id = $1 AND user_id = $2", recipesTable)
	_, err := r.db.Exec(query, id, userId)
	if err != nil {
		return err
	}
	return nil
}
