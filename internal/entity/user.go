package entity

import (
	"enthview-backend/pkg/entity"
	"time"
)

type User struct {
	entity.Entity
	Username          string     `gorm:"size:32;uniqueIndex" json:"username"`
	TokenHash         string     `gorm:"size:64;uniqueIndex" json:"-"`
	Car               Car        `gorm:"embedded" json:"car"`
	LocationSharing   bool       `json:"location_sharing"`
	Latitude          *float64   `json:"-"`
	Longitude         *float64   `json:"-"`
	LocationUpdatedAt *time.Time `json:"-"`
}
