package service

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/repository"
)

type PublicService struct {
	repo repository.Public
}

func NewPublicService(repo repository.Public) *PublicService {
	return &PublicService{repo: repo}
}

func (s *PublicService) GetPublicRecipes() ([]models.Recipe, error) {
	return s.repo.GetPublicRecipes()
}

func (s *PublicService) GetPublicRecipeById(id int) (models.Recipe, error) {
	return s.repo.GetPublicRecipeById(id)
}
