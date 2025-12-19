package handlers

import (
	utils "transfer-money-api/utils/reponses"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type HealthCheckHandler struct {
	DB *gorm.DB
}

func NewHealthCheckHandler(DB *gorm.DB) *HealthCheckHandler {
	return &HealthCheckHandler{DB: DB}
}

// HealthCheck godoc
// @Summary Check database connectivity
// @Description Pings the database to ensure it is reachable.
// @Tags Health
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "Database is reachable"
// @Failure 500 {object} utils.Response "Database connection failed"
// @Router /api/v1/health [get]
func (d *HealthCheckHandler) HealthCheck(c *fiber.Ctx) error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		appErr := utils.WrapDBError(err)
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	if err := sqlDB.Ping(); err != nil {
		appErr := utils.WrapDBError(err)
		return utils.Error(c, fiber.StatusInternalServerError, appErr.Message, appErr)
	}

	return utils.Success(c, "Connected")
}