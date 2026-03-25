package entity

import "gorm.io/gorm"

type Delivery struct {
	gorm.Model
	Item					string		`json:item`
	Endereco				string		`json:endereco`
	TempoEntregaEmMinutos	int			`json:tempo`
}