package database

import "time"

type Monitor struct {
    ID int64 `json:"id"`
	Name string `json:"name"`
	URL string `json:"url"`
	Freq int `json:"freq"`
	IsActive bool `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

