package user

import (
	"errors"
	"net/http"

	apierror "enthview-backend/internal/api/error"
	"enthview-backend/internal/dto"
	"enthview-backend/internal/entity"
	"enthview-backend/internal/module/user"
	pkgentity "enthview-backend/pkg/entity"
	"enthview-backend/pkg/validator"

	"github.com/labstack/echo/v4"
)

type controller struct {
	validator *validator.FormValidator
	service   user.ServiceInterface
}

func newController(
	validator *validator.FormValidator,
	service user.ServiceInterface,
) *controller {
	return &controller{
		validator: validator,
		service:   service,
	}
}

func (c *controller) get(ctx echo.Context) error {
	payload := &dto.UserGetRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	if err := ctx.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	found, err := c.service.Get(payload.ID)
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}
	if found == nil {
		return apierror.New(
			apierror.GroupUser,
			apierror.CodeNotFound,
			apierror.MessageUserNotFound,
			http.StatusNotFound,
		)
	}

	return ctx.JSON(http.StatusOK, found)
}

func (c *controller) count(ctx echo.Context) error {
	payload := &dto.UserFindRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	payload.Parse(ctx.QueryParams())
	if err := c.validator.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	count, err := c.service.Count(payload)
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}

	return ctx.JSON(http.StatusOK, &dto.UserCountResponse{Count: count})
}

func (c *controller) find(ctx echo.Context) error {
	payload := &dto.UserFindRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	payload.Parse(ctx.QueryParams())
	if err := c.validator.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	users, err := c.service.Find(payload)
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}

	return ctx.JSON(http.StatusOK, users)
}

func (c *controller) create(ctx echo.Context) error {
	payload := &dto.UserCreateRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	if err := c.validator.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	newUser := &entity.User{
		Username: payload.Username,
		Car: entity.Car{
			Make:    payload.Make,
			Model:   payload.Model,
			PowerKW: payload.PowerKW,
		},
	}
	err := c.service.Create(newUser)
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}

	return ctx.JSON(http.StatusCreated, &dto.UserCreateResponse{
		User:      newUser,
		TokenHash: newUser.TokenHash,
	})
}

func (c *controller) update(ctx echo.Context) error {
	payload := &dto.UserUpdateRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	if err := c.validator.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	updateUser := &entity.User{
		Entity: pkgentity.Entity{ID: payload.ID},
		Car: entity.Car{
			Make:    payload.Make,
			Model:   payload.Model,
			PowerKW: payload.PowerKW,
		},
		LocationSharing: payload.LocationSharing,
	}
	err := c.service.Update(updateUser)
	if errors.Is(err, entity.ErrNotFound) {
		return apierror.New(
			apierror.GroupUser,
			apierror.CodeNotFound,
			apierror.MessageUserNotFound,
			http.StatusNotFound,
		)
	}
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}

	return ctx.JSON(http.StatusOK, updateUser)
}

func (c *controller) delete(ctx echo.Context) error {
	payload := &dto.UserDeleteRequest{}
	if err := ctx.Bind(payload); err != nil {
		return apierror.NewBindError(apierror.GroupUser, err)
	}
	if err := c.validator.Validate(payload); err != nil {
		return apierror.NewValidationError(apierror.GroupUser, err.(validator.ValidationErrors))
	}

	err := c.service.Delete(payload.ID)
	if err != nil {
		return apierror.NewInternalError(apierror.GroupUser, err)
	}

	return ctx.NoContent(http.StatusNoContent)
}
