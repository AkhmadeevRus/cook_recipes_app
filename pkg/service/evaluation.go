package service

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/repository"
)

type EvaluationService struct {
	repo repository.Evaluation
}

func NewEvaluationService(repo repository.Evaluation) *EvaluationService {
	return &EvaluationService{repo: repo}
}

func (s *EvaluationService) CreateEvaluation(evaluation models.Evaluation, UserId, recipeId int) (int, error) {
	return s.repo.CreateEvaluation(evaluation, UserId, recipeId)
}

func (s *EvaluationService) GetRecipeEvaluations(recipeId int) ([]models.Evaluation, error) {
	return s.repo.GetRecipeEvaluations(recipeId)
}

func (s *EvaluationService) DeleteEvaluation(userId, id int) error {
	return s.repo.DeleteEvaluation(userId, id)
}

func (s *EvaluationService) UpdateEvaluation(userId, recipeId int, input models.UpdateEvaluation) error {
	return s.repo.UpdateEvaluation(userId, recipeId, input)
}
