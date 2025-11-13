package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *Handler) getPublicRecipes(c *gin.Context) {
	myRecipes, err := h.services.Public.GetPublicRecipes()
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, getRecipesResponse{
		Data: myRecipes,
	})
}

func (h *Handler) getRecipeById(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		NewErrorResponse(c, http.StatusBadRequest, "invalid id param")
		return
	}

	userId, err := getUserId(c)
	if err != nil {
		return
	}

	myRecipe, err := h.services.Public.GetRecipeById(id, userId)
	if err != nil {
		NewErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	c.JSON(http.StatusOK, myRecipe)
}
