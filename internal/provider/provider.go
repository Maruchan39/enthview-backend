package provider

import (
	"enthview-backend/internal/config"

	"github.com/labstack/echo/v4"
)

type Provider struct {
	Echo   *echo.Echo
	config *config.Config
}
