package provider

import (
	apierror "enthview-backend/internal/api/error"
	"enthview-backend/internal/api/health"
	apiuser "enthview-backend/internal/api/user"
	"fmt"

	"enthview-backend/internal/config"
	"enthview-backend/internal/module/user"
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
	p.provideConfig()
	p.provideEcho()
	validator.Provide()
	apierror.Provide()

	database.Provide()
	user.Provide()
	health.Provide()
	apiuser.Provide()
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

func (p *Provider) provideConfig() {
	configData, err := config.Load()
	if err != nil {
		bootstrap.Die(fmt.Sprintf("%+v", err))
	}

	p.config = configData

	bootstrap.Provide(func() *config.Config { return p.config })
	bootstrap.Provide(func(config *config.Config) *database.MySQLConfig { return &config.Database.MySQL })

}

func (p *Provider) provideEcho() {
	p.Echo = echo.New()

	bootstrap.Provide(func() *echo.Echo {
		return p.Echo
	})
}
