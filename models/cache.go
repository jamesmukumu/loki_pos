package models

import (
	"time"

	"go.laravel.com/model"
)

type Cache struct {
	model.Model

	Key        string    `json:"key"`
	Value      string    `json:"value"`
	Expiration time.Time `json:"expiration"`
}

type CacheLock struct {
	model.Model

	Key        string    `json:"key"`
	Owner      string    `json:"owner"`
	Expiration time.Time `json:"expiration"`
}
