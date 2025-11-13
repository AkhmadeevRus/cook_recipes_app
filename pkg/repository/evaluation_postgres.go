package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
)

type EvaluationPostgres struct {
	db *sqlx.DB
}

func NewEvaluationPostgres(db *sqlx.DB) *EvaluationPostgres {
	return &EvaluationPostgres{db: db}
}

func (r *EvaluationPostgres) checkPublished(recipeId int) (bool, error) {
	var published bool
	query := fmt.Sprintf("SELECT published FROM %s WHERE id = $1", recipesTable)
	err := r.db.QueryRow(query, recipeId).Scan(&published)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("recipe not found")
		}
		return false, err
	}
	return published, nil
}

func (r *EvaluationPostgres) CreateEvaluation(evaluation models.Evaluation, userId, recipeId int) (int, error) {

	published, err := r.checkPublished(recipeId)
	if err != nil {
		return 0, err
	} else if !published {
		return 0, fmt.Errorf("recipe is not published")
	}

	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}

	var id int
	evalQuery := fmt.Sprintf(`INSERT INTO %s (user_id, recipe_id, stars, text) VALUES ($1, $2, $3, $4)
						ON CONFLICT (user_id, recipe_id) DO NOTHING
						RETURNING id`, evaluationsTable)
	row := tx.QueryRow(evalQuery, userId, recipeId, evaluation.Stars, evaluation.Text)
	if err := row.Scan(&id); err != nil {
		tx.Rollback()
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("evaluation already exists")
		}
		return 0, err
	}

	ratingQuery := fmt.Sprintf("UPDATE %s SET stars = stars + $1, rating_count = rating_count + 1 WHERE id = $2", recipesTable)
	_, err = tx.Exec(ratingQuery, evaluation.Stars, recipeId)
	if err != nil {
		tx.Rollback()
		return 0, err
	}

	return id, tx.Commit()
}

func (r *EvaluationPostgres) GetRecipeEvaluations(recipeId int) ([]models.Evaluation, error) {
	var evaluations []models.Evaluation
	query := fmt.Sprintf("SELECT id, user_id, recipe_id, stars, text FROM %s WHERE recipe_id = $1", evaluationsTable)
	err := r.db.Select(&evaluations, query, recipeId)
	if err != nil {
		return nil, err
	}
	return evaluations, nil
}

func (r *EvaluationPostgres) DeleteEvaluation(userId, recipeId int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	var stars, evaluationId int
	ratingQuery := fmt.Sprintf("SELECT stars, id FROM %s WHERE user_id = $1 AND recipe_id = $2", evaluationsTable)
	err = tx.QueryRow(ratingQuery, userId, recipeId).Scan(&stars, &evaluationId)
	if err != nil {
		tx.Rollback()
		if err == sql.ErrNoRows {
			return fmt.Errorf("evaluation not found")
		}
		return err
	}

	deleteQuery := fmt.Sprintf("DELETE FROM %s WHERE user_id = $1 AND id = $2", evaluationsTable)
	_, err = tx.Exec(deleteQuery, userId, evaluationId)
	if err != nil {
		tx.Rollback()
		return err
	}

	updateQuery := fmt.Sprintf("UPDATE %s SET stars = stars - $1, rating_count = rating_count - 1 WHERE id = $2", recipesTable)
	_, err = tx.Exec(updateQuery, stars, recipeId)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *EvaluationPostgres) UpdateEvaluation(userId, recipeId int, input models.UpdateEvaluation) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	setValues := make([]string, 0)
	args := make([]interface{}, 0)
	argId := 1

	if input.Stars != nil {
		setValues = append(setValues, fmt.Sprintf("stars=$%d", argId))
		args = append(args, *input.Stars)
		argId++
	}
	if input.Text != nil {
		setValues = append(setValues, fmt.Sprintf("text=$%d", argId))
		args = append(args, *input.Text)
		argId++
	}

	if len(setValues) == 0 {
		return fmt.Errorf("no fields to update")
	}

	setQuery := strings.Join(setValues, ", ")

	var oldStars, starsDiff int
	selectQuery := fmt.Sprintf("SELECT stars FROM %s WHERE user_id = $1 AND recipe_id = $2", evaluationsTable)
	err = tx.QueryRow(selectQuery, userId, recipeId).Scan(&oldStars)
	if err != nil {
		tx.Rollback()
		if err == sql.ErrNoRows {
			return fmt.Errorf("evaluation not found")
		}
		return err
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE recipe_id=$%d AND user_id=$%d", evaluationsTable, setQuery, argId, argId+1)
	args = append(args, recipeId, userId)
	_, err = tx.Exec(query, args...)
	if err != nil {
		tx.Rollback()
		return err
	}

	if input.Stars != nil {
		starsDiff = *input.Stars - oldStars
		ratingQuery := fmt.Sprintf("UPDATE %s SET stars = stars + $1 WHERE id = $2", recipesTable)
		_, err := tx.Exec(ratingQuery, starsDiff, recipeId)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
