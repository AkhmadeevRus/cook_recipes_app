package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) saveRecipe(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	RecipeId, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}
	saveId, err := h.services.SaveRecipe(userId, RecipeId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"id": saveId,
	})
}

func (h *Handler) unsaveRecipe(c *gin.Context) {
	recipeId, err := strconv.Atoi(c.Param("recipe_id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	err = h.services.Save.UnsaveRecipe(recipeId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, statusResponse{
		Status: "ok",
	})
}

func (h *Handler) getMySavedRecipes(c *gin.Context) {
	userId, err := getUserId(c)
	if err != nil {
		return
	}

	myRecipes, err := h.services.Save.GetMySavedRecipes(userId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, getRecipesResponse{
		Data: myRecipes,
	})
}
