package service

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/repository"
)

type SaveRecipeService struct {
	repo repository.Save
}

func NewSaveRecipeService(repo repository.Save) *SaveRecipeService {
	return &SaveRecipeService{repo: repo}
}

func (s *SaveRecipeService) SaveRecipe(userId, id int) (int, error) {

	return s.repo.SaveRecipe(userId, id)
}

func (s *SaveRecipeService) GetMySavedRecipes(userId int) ([]models.Recipe, error) {
	return s.repo.GetMySavedRecipes(userId)
}

func (s *SaveRecipeService) GetMySavedRecipeById(userId, id int) (models.Recipe, error) {
	return s.repo.GetMySavedRecipeById(userId, id)
}
