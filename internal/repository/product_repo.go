package repository

import (
	"clothing-store/internal/domain"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) *PostgresProductRepository {
	return &PostgresProductRepository{db: db}
}

func (r *PostgresProductRepository) Create(p *domain.Product) error {
	//Chuyen Options sang json string de luu vao database
	optionsJSON, err := p.OptionsToJSON()
	if err != nil {
		return fmt.Errorf("marshal options: %w", err)
	}

	query := `
        INSERT INTO products
            (name, description, price, sale_price, quantity, options, image_url, created_at, updated_at)
        VALUES
            ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id`

	//return id

	return r.db.QueryRow(query,
        p.Name,
        p.Description,
        p.Price,
        p.SalePrice,
        p.Quantity,
        optionsJSON,
        p.ImageURL,
        time.Now(),
        time.Now(),
    ).Scan(&p.ID) //scan id vao p.ID
}

func (r *PostgresProductRepository) FindByID(id string) (*domain.Product, error) {
	query := `
        SELECT id, name, description, price, sale_price,
               quantity, options, image_url, created_at, updated_at
        FROM products WHERE id = $1`

	p := &domain.Product{}
    var optionsJSON []byte

	err := r.db.QueryRow(query, id).Scan(
        &p.ID, &p.Name, &p.Description,
        &p.Price, &p.SalePrice,
        &p.Quantity, &optionsJSON,
        &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
    )
	if err == sql.ErrNoRows {
        return nil, fmt.Errorf("product not found")
    }
    if err != nil {
        return nil, fmt.Errorf("find product: %w", err)
    }

    // Parse JSON byte sang ProductOptions struct
    if err := json.Unmarshal(optionsJSON, &p.Options); err != nil {
        return nil, fmt.Errorf("unmarshal options: %w", err)
    }

    p.CalculateDiscount() //tinh % discount truoc khi tra ve
    return p, nil
}

func (r *PostgresProductRepository) FindAll() ([]*domain.Product, error) {
    query := `
        SELECT id, name, description, price, sale_price,
               quantity, options, image_url, created_at, updated_at
        FROM products ORDER BY created_at DESC`

    rows, err := r.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("find all products: %w", err)
    }
    defer rows.Close() //tranh leak connection

    products := make([]*domain.Product, 0)
    for rows.Next() {
        p := &domain.Product{}
        var optionsJSON []byte

        if err := rows.Scan(
            &p.ID, &p.Name, &p.Description,
            &p.Price, &p.SalePrice,
            &p.Quantity, &optionsJSON,
            &p.ImageURL, &p.CreatedAt, &p.UpdatedAt,
        ); err != nil {
            return nil, fmt.Errorf("scan product: %w", err)
        }

        if err := json.Unmarshal(optionsJSON, &p.Options); err != nil {
            return nil, fmt.Errorf("unmarshal options: %w", err)
        }

        p.CalculateDiscount()
        products = append(products, p)
    }
    return products, nil
}

func (r *PostgresProductRepository) Update(p *domain.Product) error {
    optionsJSON, err := p.OptionsToJSON()
    if err != nil {
        return fmt.Errorf("marshal options: %w", err)
    }

    query := `
        UPDATE products
        SET name=$1, description=$2, price=$3, sale_price=$4,
            quantity=$5, options=$6, updated_at=$7
        WHERE id=$8`

    result, err := r.db.Exec(query,
        p.Name, p.Description, p.Price, p.SalePrice,
        p.Quantity, optionsJSON, time.Now(), p.ID,
    )
    if err != nil {
        return fmt.Errorf("update product: %w", err)
    }
    rows, _ := result.RowsAffected()
    if rows == 0 {
        return fmt.Errorf("product not found")
    }
    return nil
}

func (r *PostgresProductRepository) Delete(id string) error {
    result, err := r.db.Exec(`DELETE FROM products WHERE id = $1`, id)
    if err != nil {
        return fmt.Errorf("delete product: %w", err)
    }
    rows, _ := result.RowsAffected()
    if rows == 0 {
        return fmt.Errorf("product not found")
    }
    return nil
}

func (r *PostgresProductRepository) UpdateImage(id string, imageURL string) error {
    _, err := r.db.Exec(
        `UPDATE products SET image_url=$1, updated_at=$2 WHERE id=$3`,
        imageURL, time.Now(), id,
    )
    return err
}