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

type SelectRecipeQuery struct {
	Id          int            `db:"id"`
	UserId      int            `db:"user_id"`
	Title       string         `db:"title"`
	Description string         `db:"description"`
	Published   bool           `db:"published"`
	Stars       int            `db:"stars"`
	RatingCount int            `db:"rating_count"`
	AvgRating   float64        `db:"rating"`
	Tags        pq.StringArray `db:"tags"`
}

func NewRecipePostgres(db *sqlx.DB) *RecipePostgres {
	return &RecipePostgres{db: db}
}

func (r *RecipePostgres) CreateRecipe(recipe models.Recipe, userId int) (int, error) {
	var id int
	query := fmt.Sprintf("INSERT INTO %s (user_id, title, description, tags) VALUES ($1, $2, $3, $4) RETURNING id", recipesTable)
	row := r.db.QueryRow(query, userId, recipe.Title, recipe.Description, pq.Array(recipe.Tags))
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *RecipePostgres) GetMyRecipes(userId int) ([]models.Recipe, error) {
	var rows []SelectRecipeQuery

	query := fmt.Sprintf(`SELECT id, user_id, title, description, published, tags, stars, rating_count,
						CASE
							WHEN rating_count > 0 THEN ROUND(stars::numeric/rating_count, 2)
							ELSE 0
						END as rating
	 					FROM %s WHERE user_id = $1`, recipesTable)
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
			Rating: models.Rating{
				SumStars:        row.Stars,
				EvaluationCount: row.RatingCount,
				AverageRating:   row.AvgRating,
			},
		}
	}

	return recipes, nil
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
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	unsaveQuery := fmt.Sprintf("UPDATE %s SET published=false WHERE id = $1 AND user_id = $2", recipesTable)
	_, err = tx.Exec(unsaveQuery, id, userId)
	if err != nil {
		tx.Rollback()
		return err
	}

	deleteSavedRecipeQuery := fmt.Sprintf("DELETE FROM %s WHERE recipe_id = $1", savedRecipesTable)
	_, err = tx.Exec(deleteSavedRecipeQuery, id)
	if err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
