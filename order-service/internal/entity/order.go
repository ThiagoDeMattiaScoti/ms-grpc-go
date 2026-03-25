package entity

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	Item			string 		`json:"item"`
	Quantidade 		int 		`json:"quantidade"`
	Preco			float64 	`json:"preco"`
}