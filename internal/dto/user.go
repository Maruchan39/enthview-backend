package dto

import (
	"net/url"

	"enthview-backend/internal/entity"
	urlhelper "enthview-backend/pkg/helper/url"
)

type UserGetRequest struct {
	ID uint64 `param:"id" validate:"required"`
}

type UserFindRequest struct {
	Filters map[string]string `query:"filters"`
	Order   map[string]string `query:"order"`
	Search  string            `query:"search"`
	Limit   int               `query:"limit" validate:"numeric,gte=0"`
	Offset  int               `query:"offset" validate:"numeric,gte=0"`
}

func (r *UserFindRequest) Parse(params url.Values) {
	r.Filters = urlhelper.Parse(params, "filters")
	r.Order = urlhelper.Parse(params, "order")
}

type UserCreateRequest struct {
	Username string `json:"username" validate:"required,max=32"`
	Make     string `json:"make" validate:"required,max=100"`
	Model    string `json:"model" validate:"required,max=100"`
	PowerKW  uint16 `json:"power_kw" validate:"max=2000"`
}

type UserCreateResponse struct {
	*entity.User
	TokenHash string `json:"token_hash"`
}

type UserUpdateRequest struct {
	ID              uint64 `param:"id" validate:"required"`
	Make            string `json:"make" validate:"required,max=100"`
	Model           string `json:"model" validate:"required,max=100"`
	PowerKW         uint16 `json:"power_kw" validate:"max=2000"`
	LocationSharing bool   `json:"location_sharing"`
}

type UserCountResponse struct {
	Count int64 `json:"count"`
}

type UserDeleteRequest struct {
	ID uint64 `param:"id" validate:"required"`
}

type UserFilters struct {
	Make      string `query:"make"`
	Model     string `query:"model"`
	PowerFrom uint16 `query:"power_from"`
	PowerTo   uint16 `query:"power_to"`
}
