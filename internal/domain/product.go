package domain

import (
	"encoding/json"
	"time"
)

type ProductOptions struct {
	Colors []string `json:"colors"`
	Sizes  []string `json:"sizes"`
}

type Product struct {
	ID	string          `json:"id"`
    Name	string          `json:"name"`
    Description	string          `json:"description"`
    Price	float64         `json:"price"`
    SalePrice	*float64        `json:"sale_price"`
    Quantity	int             `json:"quantity"`
    Options	ProductOptions  `json:"options"`
    ImageURL	string          `json:"image_url"`
    CreatedAt	time.Time       `json:"created_at"`
    UpdatedAt	time.Time       `json:"updated_at"`

	//Tinh % discount
	DiscountPercent	*float64 `json:"discount_percent"`
}

// DiscountPercent tinh % discount
func (p *Product) CalculateDiscount() {
	if p.SalePrice == nil || *p.SalePrice <= 0 || p.Price <= 0 || *p.SalePrice >= p.Price {
		p.DiscountPercent = nil
		return
	}
	discount := (p.Price - *p.SalePrice) / p.Price * 100
	p.DiscountPercent = &discount
}

//Chuyen ProductOption sang json string de luu vao database
func (p *Product) OptionsToJSON() ([]byte, error) {
	return json.Marshal(p.Options)
}

//Dinh nghia cac thao tac db
type IProductRepository interface {
	Create(product *Product) error
	FindByID(id string) (*Product, error)
	FindAll() ([]*Product, error)
	Update(product *Product) error
	Delete(id string) error
	UpdateImage(id string, imageURL string) error
}