package repository

import (
	"fmt"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type SaveRecipePostgres struct {
	db *sqlx.DB
}

func NewSaveRecipePostgres(db *sqlx.DB) *SaveRecipePostgres {
	return &SaveRecipePostgres{db: db}
}

func (r *SaveRecipePostgres) recipeAlreadyExists(recipeId int) (bool, error) {
	var exists bool
	query := fmt.Sprintf("SELECT EXISTS(SELECT 1 FROM %s WHERE id = $1)", savedRecipesTable)
	err := r.db.QueryRow(query, recipeId).Scan(&exists)
	return exists, err
}

func (r *SaveRecipePostgres) SaveRecipe(userId, recipeId int) (int, error) {
	exists, err := r.recipeAlreadyExists(recipeId)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, fmt.Errorf("recipe with id %d already saved", recipeId)
	}
	var published bool
	publishedQuery := fmt.Sprintf("SELECT published FROM %s WHERE id = $1", recipesTable)
	err = r.db.QueryRow(publishedQuery, recipeId).Scan(&published)
	if err != nil || !published {
		return 0, err
	}
	var id int
	query := fmt.Sprintf("INSERT INTO %s (user_id, recipe_id) VALUES ($1, $2) RETURNING id", savedRecipesTable)
	row := r.db.QueryRow(query, userId, recipeId)
	if err := row.Scan(&id); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *SaveRecipePostgres) GetMySavedRecipes(userId int) ([]models.Recipe, error) {
	var rows []struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf(`SELECT rt.id, rt.user_id, rt.title, rt.description, rt.published, rt.tags
	 FROM %s rt INNER JOIN %s sr on rt.id = sr.recipe_id WHERE sr.user_id = $1`, recipesTable, savedRecipesTable)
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

func (r *SaveRecipePostgres) GetMySavedRecipeById(userId, id int) (models.Recipe, error) {
	var row struct {
		Id          int            `db:"id"`
		UserId      int            `db:"user_id"`
		Title       string         `db:"title"`
		Description string         `db:"description"`
		Published   bool           `db:"published"`
		Tags        pq.StringArray `db:"tags"`
	}

	query := fmt.Sprintf(`SELECT rt.id, rt.user_id, rt.title, rt.description, rt.published, rt.tags
	 FROM %s rt INNER JOIN %s sr on rt.id = sr.recipe_id WHERE sr.user_id = $1 AND sr.recipe_id = id`, recipesTable, savedRecipesTable)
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
