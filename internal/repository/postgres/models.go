package postgres

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// UserModel is the GORM model for users table.
type UserModel struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Firstname    string    `gorm:"type:text;not null"`
	Lastname     string    `gorm:"type:text;not null"`
	Age          int       `gorm:"not null"`
	IsMarried    bool      `gorm:"not null;default:false"`
	PasswordHash string    `gorm:"column:password_hash;type:text;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (UserModel) TableName() string { return "users" }

// ProductModel is the GORM model for products table.
type ProductModel struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Description string         `gorm:"type:text;not null"`
	Tags        pq.StringArray `gorm:"type:text[];not null;default:'{}'"`
	Quantity    int            `gorm:"not null;default:0"`
	Price       int64          `gorm:"not null;default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

func (ProductModel) TableName() string { return "products" }

// OrderModel is the GORM model for orders table.
type OrderModel struct {
	ID        uuid.UUID        `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID        `gorm:"type:uuid;not null;index"`
	CreatedAt time.Time        `gorm:"not null"`
	DeletedAt gorm.DeletedAt   `gorm:"index"`
	Items     []OrderItemModel `gorm:"foreignKey:OrderID"`
}

func (OrderModel) TableName() string { return "orders" }

// OrderItemModel is the GORM model for order_items table (preserves history).
type OrderItemModel struct {
	ID                         uuid.UUID      `gorm:"type:uuid;primaryKey"`
	OrderID                    uuid.UUID      `gorm:"type:uuid;not null;index"`
	ProductID                  uuid.UUID      `gorm:"type:uuid;not null"`
	Quantity                   int            `gorm:"not null"`
	UnitPrice                  int64          `gorm:"not null"`
	ProductDescriptionSnapshot string         `gorm:"column:product_description_snapshot;type:text;not null"`
	ProductTagsSnapshot        pq.StringArray `gorm:"column:product_tags_snapshot;type:text[];not null;default:'{}'"`
	DeletedAt                  gorm.DeletedAt `gorm:"index"`
}

func (OrderItemModel) TableName() string { return "order_items" }
