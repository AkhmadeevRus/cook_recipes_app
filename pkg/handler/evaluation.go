package handler

import (
	"net/http"
	"strconv"

	"github.com/AkhmadeevRus/cook_recipes_app/pkg/models"
	"github.com/gin-gonic/gin"
)

func (h *Handler) createEvaluation(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	recipeId, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid recipe_id param")
		return
	}

	var input models.Evaluation
	if err := c.BindJSON(&input); err != nil {
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.services.Evaluation.CreateEvaluation(input, userId, recipeId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"id": id,
	})
}

type getRecipeEvaluations struct {
	Data []models.Evaluation `json:"data"`
}

func (h *Handler) getRecipeEvaluations(c *gin.Context) {
	recipeId, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid recipe_id param")
		return
	}

	evaluations, err := h.services.Evaluation.GetRecipeEvaluations(recipeId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, getRecipeEvaluations{
		Data: evaluations,
	})
}

func (h *Handler) updateEvaluation(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	recipeId, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid recipe_id param")
		return
	}

	var input models.UpdateEvaluation
	if err := c.BindJSON(&input); err != nil {
		NewErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.services.Evaluation.UpdateEvaluation(userId, recipeId, input); err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		Status: "ok",
	})
}

func (h *Handler) deleteEvaluation(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	recipe_id, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid recipe_id param")
		return
	}

	err = h.services.DeleteEvaluation(userId, recipe_id)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		Status: "ok",
	})
}
