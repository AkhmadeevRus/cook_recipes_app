package repository

import (
	"fmt"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
)

type PublicPostgres struct {
	db *sqlx.DB
}

func NewPublicPostgres(db *sqlx.DB) *PublicPostgres {
	return &PublicPostgres{db: db}
}

func (r *PublicPostgres) GetPublicRecipes() ([]models.Recipe, error) {
	var rows []SelectRecipeQuery

	query := fmt.Sprintf(`SELECT id, user_id, title, description, published, tags, stars, rating_count,
						CASE
							WHEN rating_count > 0 THEN ROUND(stars::numeric/rating_count, 2)
							ELSE 0
						END as rating
						FROM %s WHERE published = true`, recipesTable)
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
			Rating: models.Rating{
				SumStars:        row.Stars,
				EvaluationCount: row.RatingCount,
				AverageRating:   row.AvgRating,
			},
		}
	}

	return recipes, nil
}

func (r *PublicPostgres) GetRecipeById(id, userId int) (models.Recipe, error) {
	var row SelectRecipeQuery

	query := fmt.Sprintf(`SELECT id, user_id, title, description, published, tags, stars, rating_count,
						CASE
							WHEN rating_count > 0 THEN ROUND(stars::numeric/rating_count, 2)
							ELSE 0
						END as rating
						FROM %s WHERE id = $1 AND (user_id = $2 or published = true)`, recipesTable)
	err := r.db.Get(&row, query, id, userId)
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
		Rating: models.Rating{
			SumStars:        row.Stars,
			EvaluationCount: row.RatingCount,
			AverageRating:   row.AvgRating,
		},
	}

	return recipe, nil
}
