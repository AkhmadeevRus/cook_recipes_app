package models

import "errors"

type Rating struct {
	SumStars        int     `json:"stars" db:"stars"`
	EvaluationCount int     `json:"rating_count" db:"rating_count"`
	AverageRating   float64 `json:"average_rating" db:"-"`
}

type Recipe struct {
	Id          int      `json:"id" db:"id"`
	UserId      int      `json:"user_id" db:"user_id"`
	Title       string   `json:"title" db:"title" binding:"required"`
	Description string   `json:"description" db:"description" binding:"required"`
	Published   bool     `json:"published" db:"published"`
	Rating      Rating   `json:"rating" db:"-"`
	Tags        []string `json:"tags" db:"tags" binding:"required"`
}

type SavedRecipes struct {
	Id       int `json:"id" db:"id"`
	UserId   int `json:"user_id" db:"user_id"`
	RecipeId int `json:"recipe_id" db:"recipe_id"`
}

type Evaluation struct {
	Id       int    `json:"id" db:"id"`
	UserId   int    `json:"user_id" db:"user_id"`
	RecipeId int    `json:"recipe_id" db:"recipe_id"`
	Stars    int    `json:"stars" db:"stars" binding:"required,min=1,max=5"`
	Text     string `json:"text" db:"text" binding:"required"`
}

type UpdateRecipe struct {
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Tags        *[]string `json:"tags"`
}

type UpdateEvaluation struct {
	Stars *int    `json:"stars" binding:"min=1,max=5"`
	Text  *string `json:"text"`
}

func (i UpdateRecipe) Validate() error {
	if i.Title == nil && i.Description == nil && i.Tags == nil {
		return errors.New("update structure has no values")
	}

	return nil
}
