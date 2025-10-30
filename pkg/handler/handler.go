package handler

import (
	"github.com/AkhmadeevRus/cook_recipes_app/pkg/service"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	services *service.Service
}

func NewHandlelr(services *service.Service) *Handler {
	return &Handler{services: services}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()
	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}
	api := router.Group("/api", h.userIdentity)
	{
		recipe := api.Group("/recipe")
		{
			recipe.POST("/", h.createRecipe)
			recipe.GET("/", h.getMyRecipes)
			recipe.GET("/:id", h.getMyRecipeById)
			recipe.PUT("/:id", h.updateRecipe)
			recipe.DELETE("/:id", h.deleteRecipe)
			recipe.PATCH("/:id/publish", h.publishRecipe)
			recipe.PATCH("/:id/unpublish", h.unpublishRecipe)
		}
		save := api.Group("/save")
		{
			save.POST("/:recipe_id", h.saveRecipe)
			save.GET("/:recipe_id", h.getMySavedRecipeById)
			save.DELETE("/:recipe_id", h.unsaveRecipe)
			save.GET("/", h.getMySavedRecipes)
		}
		public := api.Group("/public")
		{
			public.GET("/", h.getPublicRecipes)
			public.GET("/:id", h.getPublicRecipeById)
		}
		evaluation := api.Group("/evaluation")
		{
			evaluation.POST("/:recipe_id", h.createEvaluation)
			evaluation.GET("/:recipe_id", h.getRecipeEvaluations)
			evaluation.PUT("/:recipe_id", h.updateEvaluation)
			evaluation.DELETE("/:recipe_id", h.deleteEvaluation)
		}

	}

	return router
}
