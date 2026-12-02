package provider

import (
	apierror "enthview-backend/internal/api/error"
	"enthview-backend/internal/api/health"

	"enthview-backend/internal/config"
	"enthview-backend/pkg/bootstrap"
	"enthview-backend/pkg/database"
	"enthview-backend/pkg/jsonhttp"
	"enthview-backend/pkg/validator"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Provider struct {
	Echo   *echo.Echo
	config *config.Config
}

func New() *Provider {
	return &Provider{}
}

func (p *Provider) Provide() {
	p.provideEcho()
	validator.Provide()
	apierror.Provide()

	database.Provide()
	health.Provide()
}

func (p *Provider) PrepareEcho() {
	p.Echo.HideBanner = true
	p.Echo.HidePort = true

	p.Echo.Use(jsonhttp.ContextMiddleware)
	p.Echo.Use(middleware.Recover())
	p.Echo.Use(middleware.Gzip())
	p.Echo.Use(middleware.LoggerWithConfig(middleware.DefaultLoggerConfig))

	bootstrap.Invoke(func(
		validator *validator.FormValidator,
		errorHandler *apierror.Handler,
	) {
		p.Echo.Validator = validator
		p.Echo.HTTPErrorHandler = errorHandler.Handle
	})
}

func (p *Provider) provideEcho() {
	p.Echo = echo.New()

	bootstrap.Provide(func() *echo.Echo {
		return p.Echo
	})
}
