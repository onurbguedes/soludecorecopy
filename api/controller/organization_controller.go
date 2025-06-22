package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gabrielfmcoelho/platform-core/bootstrap"
	"github.com/gabrielfmcoelho/platform-core/domain"
	"github.com/gabrielfmcoelho/platform-core/internal"
	"github.com/gin-gonic/gin"
)

type OrganizationController struct {
	OrganizationUsecase domain.OrganizationUsecase
	Env                 *bootstrap.Env
}

// CreateOrganization handles POST /organization
// @Summary Create a new organization
// @Description Creates an organization and returns it with a unique 8-character code.
// @Tags Organization
// @Accept json
// @Produce json
// @Param organization body domain.CreateOrganization true "Organization creation request"
// @Success 201 {object} domain.PublicOrganization
// @Failure 400 {object} domain.ErrorResponse "Invalid input"
// @Failure 500 {object} domain.ErrorResponse "Failed to create organization"
// @Router /organization [post]
func (oc *OrganizationController) CreateOrganization(c *gin.Context) {
	var req domain.CreateOrganization
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid input: " + err.Error()})
		return
	}

	org := &domain.Organization{
		Name:   req.Name,
		RoleID: req.OrganizationRoleID,
	}
	if err := oc.OrganizationUsecase.Create(c, org); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to create organization: " + err.Error()})
		return
	}

	resp := domain.PublicOrganization{
		ID:       org.ID,
		Name:     org.Name,
		Nickname: org.Nickname,
		LogoUrl:  org.LogoUrl,
		Code:     org.Code,
	}
	c.JSON(http.StatusCreated, resp)
}

// ResetOrganizationCode handles PATCH /organization/:id/reset-code
// @Summary Reset organization's unique code
// @Description Generates a new unique 8-character code for an organization.
// @Tags Organization
// @Produce json
// @Param id path int true "Organization ID"
// @Success 200 {object} object{new_code=string}
// @Failure 400 {object} domain.ErrorResponse "Invalid organization ID"
// @Failure 500 {object} domain.ErrorResponse "Failed to reset code"
// @Router /organization/{id}/reset-code [patch]
func (oc *OrganizationController) ResetOrganizationCode(c *gin.Context) {
	idParam := c.Param("id")
	var id uint
	_, err := fmt.Sscanf(idParam, "%d", &id)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid organization ID"})
		return
	}
	newCode, err := oc.OrganizationUsecase.ResetCode(c, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to reset code: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"new_code": newCode})
}

// GetUsersByOrganization handles GET /organization/:id/users
// @Summary Get users by organization
// @Description Retrieves a paginated list of users for a given organization.
// @Tags Organization
// @Produce json
// @Param id path int true "Organization ID"
// @Param limit query int false "Limit per page" default(10)
// @Param offset query int false "Offset for pagination" default(0)
// @Success 200 {array} domain.PublicUser
// @Failure 400 {object} domain.ErrorResponse "Invalid organization ID"
// @Failure 500 {object} domain.ErrorResponse "Failed to fetch users"
// @Router /organization/{id}/users [get]
func (oc *OrganizationController) GetUsersByOrganization(c *gin.Context) {
	orgIDStr := c.Param("id")
	orgID, err := internal.ParseUint(orgIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid organization ID"})
		return
	}

	limit, _ := strconv.ParseUint(c.DefaultQuery("limit", "10"), 10, 32)
	offset, _ := strconv.ParseUint(c.DefaultQuery("offset", "0"), 10, 32)

	users, err := oc.OrganizationUsecase.GetUsers(c, orgID, uint(limit), uint(offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to fetch users: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

// GetUserStatisticsByOrganization handles GET /organization/:id/user-statistics
// @Summary Get user statistics for an organization
// @Description Retrieves access statistics for all users in an organization, including last access and 30-day access count.
// @Tags Organization
// @Produce json
// @Param id path int true "Organization ID"
// @Success 200 {array} domain.UserStatistic
// @Failure 400 {object} domain.ErrorResponse "Invalid organization ID"
// @Failure 500 {object} domain.ErrorResponse "Failed to fetch user statistics"
// @Router /organization/{id}/user-statistics [get]
func (oc *OrganizationController) GetUserStatisticsByOrganization(c *gin.Context) {
	orgIDStr := c.Param("id")
	orgID, err := internal.ParseUint(orgIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid organization ID"})
		return
	}

	stats, err := oc.OrganizationUsecase.GetUserStatistics(c, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to fetch user statistics: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetServiceCategoriesByOrganization handles GET /organization/:id/service-categories
// @Summary Get unique service categories for an organization
// @Description Retrieves a list of unique service categories (tags) from all applications subscribed to by an organization.
// @Tags Organization
// @Produce json
// @Param id path int true "Organization ID"
// @Success 200 {array} string
// @Failure 400 {object} domain.ErrorResponse "Invalid organization ID"
// @Failure 500 {object} domain.ErrorResponse "Failed to fetch service categories"
// @Router /organization/{id}/service-categories [get]
func (oc *OrganizationController) GetServiceCategoriesByOrganization(c *gin.Context) {
	orgIDStr := c.Param("id")
	orgID, err := internal.ParseUint(orgIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid organization ID"})
		return
	}

	categories, err := oc.OrganizationUsecase.GetServiceCategories(c, orgID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to fetch service categories: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// DeleteOrganization handles DELETE /organization/:id
// @Summary Delete an organization
// @Description Soft-deletes an organization by setting the 'deleted_at' field.
// @Tags Organization
// @Produce json
// @Param id path int true "Organization ID"
// @Success 204 "No Content"
// @Failure 400 {object} domain.ErrorResponse "Invalid organization ID"
// @Failure 500 {object} domain.ErrorResponse "Failed to delete organization"
// @Router /organization/{id} [delete]
func (oc *OrganizationController) DeleteOrganization(c *gin.Context) {
	orgIDStr := c.Param("id")
	orgID, err := internal.ParseUint(orgIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, domain.ErrorResponse{Message: "Invalid organization ID"})
		return
	}

	if err := oc.OrganizationUsecase.Delete(c, orgID); err != nil {
		c.JSON(http.StatusInternalServerError, domain.ErrorResponse{Message: "Failed to delete organization: " + err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
