package service

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/repository"
)

type RecipeService struct {
	repo repository.Recipe
}

func NewRecipeService(repo repository.Recipe) *RecipeService {
	return &RecipeService{repo: repo}
}

func (s *RecipeService) CreateRecipe(userId int, recipe models.Recipe) (int, error) {
	return s.repo.CreateRecipe(userId, recipe)
}

func (s *RecipeService) GetRecipes(userId int) ([]models.Recipe, error) {
	return s.repo.GetRecipes(userId)
}

func (s *RecipeService) GetRecipeById(userId, id int) (models.Recipe, error) {
	return s.repo.GetRecipeById(userId, id)
}

func (s *RecipeService) DeleteRecipe(userId, id int) error {
	return s.repo.DeleteRecipe(userId, id)
}

func (s *RecipeService) UpdateRecipe(userId, id int, input models.UpdateRecipe) error {
	if err := input.Validate(); err != nil {
		return err
	}
	return s.repo.UpdateRecipe(userId, id, input)
}

func (s *RecipeService) PublishRecipe(userId, id int) error {
	return s.repo.PublishRecipe(userId, id)
}

func (s *RecipeService) UnpublishRecipe(userId, id int) error {
	return s.repo.UnpublishRecipe(userId, id)
}
