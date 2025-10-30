package service

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/repository"
)

type Authorization interface {
	CreateUser(user models.User) (int, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(token string) (int, error)
}

type Evaluation interface {
}

type Public interface {
	GetPublicRecipes() ([]models.Recipe, error)
	GetPublicRecipeById(id int) (models.Recipe, error)
}

type Recipe interface {
	CreateRecipe(userId int, recipe models.Recipe) (int, error)
	GetRecipes(userId int) ([]models.Recipe, error)
	GetRecipeById(userId, id int) (models.Recipe, error)
	DeleteRecipe(userId, id int) error
	UpdateRecipe(userId, id int, input models.UpdateRecipe) error
	PublishRecipe(userId, id int) error
	UnpublishRecipe(userId, id int) error
}

type Save interface {
	SaveRecipe(userId, id int) (int, error)
	GetMySavedRecipes(userId int) ([]models.Recipe, error)
	GetMySavedRecipeById(userId, id int) (models.Recipe, error)
}

type Service struct {
	Authorization
	Evaluation
	Public
	Recipe
	Save
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		Recipe:        NewRecipeService(repos.Recipe),
		Public:        NewPublicService(repos.Public),
		Save:          NewSaveRecipeService(repos.Save),
	}
}
