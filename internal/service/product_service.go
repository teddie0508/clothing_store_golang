package service

import (
	"clothing-store/internal/domain"
	"errors"
	"fmt"
)

// DTO - shape cua du lieu vao va ra
type CreateProductInput struct {
	Name string `json:"name"`
	Description string `json:"description"`
	Price float64 `json:"price"`
	SalePrice *float64 `json:"sale_price"`
	Quantity int `json:"quantity"`
	Options domain.ProductOptions `json:"options"`
}

type UpdateProductInput struct {
	Name *string `json:"name"`
	Description *string `json:"description"`
	Price *float64 `json:"price"`
	SalePrice *float64 `json:"sale_price"`
	Quantity *int `json:"quantity"`
	Options *domain.ProductOptions `json:"options"`
}

type ProductService struct {
	repo domain.IProductRepository
}

func NewProductService(repo domain.IProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) Create(input CreateProductInput) (*domain.Product, error) {
	if input.Name == "" {
		return  nil, errors.New("vui long nhap ten san pham")
	}
	if input.Price <= 0 {
		return nil, errors.New("gia tien can lon hon 0")
	}
	//Kiem tra sale price phai nho hon price
	if input.SalePrice != nil && *input.SalePrice >= input.Price {
        return nil, errors.New("gia sale phai nho hon gia goc")
    }

	product := &domain.Product{
		Name: input.Name,
		Description: input.Description,
		Price: input.Price,
		SalePrice: input.SalePrice,
		Quantity: input.Quantity,
		Options: input.Options,
	}

	if err := s.repo.Create(product); err != nil {
        return nil, fmt.Errorf("create product: %w", err)
    }
    product.CalculateDiscount()
    return product, nil
}

func (s *ProductService) GetAll() ([]*domain.Product, error) {
    return s.repo.FindAll()
}

func (s *ProductService) GetByID(id string) (*domain.Product, error) {
    if id == "" {
        return nil, errors.New("id is required")
    }
    return s.repo.FindByID(id)
}

func (s *ProductService) Update(id string, input UpdateProductInput) (*domain.Product, error) {
    product, err := s.repo.FindByID(id)
    if err != nil {
        return nil, errors.New("product not found")
    }

    // Partial update — chỉ update field nào không nil
    if input.Name != nil        { product.Name = *input.Name }
    if input.Description != nil { product.Description = *input.Description }
    if input.Price != nil       { product.Price = *input.Price }
    if input.SalePrice != nil   { product.SalePrice = input.SalePrice }
    if input.Quantity != nil    { product.Quantity = *input.Quantity }
    if input.Options != nil     { product.Options = *input.Options }

    // Kiểm tra lại sau khi update
    if product.SalePrice != nil && *product.SalePrice >= product.Price {
        return nil, errors.New("sale price must be less than original price")
    }

    if err := s.repo.Update(product); err != nil {
        return nil, fmt.Errorf("update product: %w", err)
    }
    product.CalculateDiscount()
    return product, nil
}

func (s *ProductService) Delete(id string) error {
    return s.repo.Delete(id)
}

func (s *ProductService) UpdateImage(id string, imageURL string) error {
    return s.repo.UpdateImage(id, imageURL)
}