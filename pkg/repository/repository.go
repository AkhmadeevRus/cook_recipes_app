package repository

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(models.User) (int, error)
	GetUser(username, password string) (models.User, error)
}

type Evaluation interface {
	CreateEvaluation(evaluation models.Evaluation, userId, recipeId int) (int, error)
	GetRecipeEvaluations(recipeId int) ([]models.Evaluation, error)
	DeleteEvaluation(userId, id int) error
	UpdateEvaluation(userId, recipeId int, input models.UpdateEvaluation) error
}

type Public interface {
	GetPublicRecipes() ([]models.Recipe, error)
	GetRecipeById(id, userId int) (models.Recipe, error)
}

type Recipe interface {
	CreateRecipe(recipe models.Recipe, userId int) (int, error)
	GetMyRecipes(userId int) ([]models.Recipe, error)
	DeleteRecipe(userId, id int) error
	UpdateRecipe(userId, id int, input models.UpdateRecipe) error
	PublishRecipe(userId, id int) error
	UnpublishRecipe(userId, id int) error
}

type Save interface {
	SaveRecipe(userId, id int) (int, error)
	GetMySavedRecipes(userId int) ([]models.Recipe, error)
	UnsaveRecipe(recipeId int) error
}

type Repository struct {
	Authorization
	Evaluation
	Public
	Recipe
	Save
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		Recipe:        NewRecipePostgres(db),
		Public:        NewPublicPostgres(db),
		Save:          NewSaveRecipePostgres(db),
		Evaluation:    NewEvaluationPostgres(db),
	}
}
