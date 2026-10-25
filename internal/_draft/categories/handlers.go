// Package categories provides category management functionality
package categories

import (
	"github.com/gin-gonic/gin"

	"nexforum--git/pkg/core"
	"nexforum--git/pkg/response"
)

func init() {
	core.RegisterBuiltin(module{})
}

type module struct{}

func (m module) Name() string {
	return "categories"
}

func (m module) Register(r *core.RouterGroup, d *core.Deps) {
	public := r.Public
	admin := r.Admin

	// Public routes
	public.GET("/categories", listCategories(d))
	public.GET("/categories/:id", getCategory(d))

	// Admin/protected routes
	admin.POST("/categories", createCategory(d))
	admin.PATCH("/categories/:id", updateCategory(d))
	admin.DELETE("/categories/:id", deleteCategory(d))
}

func listCategories(d *core.Deps) func(*gin.Context) {
	return func(c *gin.Context) {
		taxonomyService := getTaxonomyService(d)

		categories, err := taxonomyService.List(c.Request.Context(), nil)
		if err != nil {
			c.JSON(500, response.Error("DATABASE_ERROR"))
			return
		}

		c.JSON(200, gin.H{
			"data": categoriesToDTO(categories),
		})
	}
}

func getCategory(d *core.Deps) func(*gin.Context) {
	return func(c *gin.Context) {
		categoryID := c.Param("id")

		taxonomyService := getTaxonomyService(d)
		category, err := taxonomyService.Get(c.Request.Context(), categoryID)
		if err != nil {
			if errors.Is(err, ErrCategoryNotFound) {
				c.JSON(404, response.Error("CATEGORY_NOT_FOUND"))
				return
			}
			c.JSON(500, response.Error("DATABASE_ERROR"))
			return
		}

		c.JSON(200, gin.H{
			"data": categoryToDTO(category),
		})
	}
}

func createCategory(d *core.Deps) func(*gin.Context) {
	return func(c *gin.Context) {
		var input CreateCategoryInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, response.Error("VALIDATION_ERROR"))
			return
		}

		taxonomyService := getTaxonomyService(d)
		category, err := taxonomyService.Create(c.Request.Context(), &input)
		if err != nil {
			handleCreateError(c, err)
			return
		}

		c.JSON(201, gin.H{
			"data": categoryToDTO(category),
		})
	}
}

func updateCategory(d *core.Deps) func(*gin.Context) {
	return func(c *gin.Context) {
		categoryID := c.Param("id")

		var input UpdateCategoryInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(400, response.Error("VALIDATION_ERROR"))
			return
		}

		taxonomyService := getTaxonomyService(d)
		category, err := taxonomyService.Update(c.Request.Context(), categoryID, &input)
		if err != nil {
			handleUpdateError(c, err)
			return
		}

		c.JSON(200, gin.H{
			"data": categoryToDTO(category),
		})
	}
}

func deleteCategory(d *core.Deps) func(*gin.Context) {
	return func(c *gin.Context) {
		categoryID := c.Param("id")

		taxonomyService := getTaxonomyService(d)
		if err := taxonomyService.Delete(c.Request.Context(), categoryID); err != nil {
			handleDeleteError(c, err)
			return
		}

		c.JSON(204, nil)
	}
}

func handleCreateError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, response.BadRequestError{}):
		c.JSON(400, response.ErrorFromCode(err))
	default:
		c.JSON(500, response.Error("CREATE_FAILED"))
	}
}

func handleUpdateError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCategoryNotFound):
		c.JSON(404, response.Error("CATEGORY_NOT_FOUND"))
	case errors.Is(err, response.ForbiddenError{}):
		c.JSON(403, response.Error("PERMISSION_DENIED"))
	default:
		c.JSON(500, response.Error("UPDATE_FAILED"))
	}
}

func handleDeleteError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCategoryNotFound):
		c.JSON(404, response.Error("CATEGORY_NOT_FOUND"))
	default:
		c.JSON(400, response.ErrorFromCode(err))
	}
}

func categoriesToDTO(categories []*Category) []interface{} {
	result := make([]interface{}, len(categories))
	for i, cat := range categories {
		result[i] = categoryToDTO(cat)
	}
	return result
}

func categoryToDTO(cat *Category) map[string]interface{} {
	return map[string]interface{}{
		"id":              cat.ID,
		"name":            cat.Name,
		"description":     cat.Description,
		"parent_id":       cat.ParentID,
		"icon":            cat.Icon,
		"color":           cat.Color,
		"sort_order":      cat.SortOrder,
		"is_public":       cat.IsPublic,
		"allow_anonymous": cat.AllowAnonymous,
		"perm_config":     cat.PermConfig,
		"topic_count":     cat.TopicCount,
		"post_count":      cat.PostCount,
		"created_at":      cat.CreatedAt,
		"updated_at":      cat.UpdatedAt,
	}
}
