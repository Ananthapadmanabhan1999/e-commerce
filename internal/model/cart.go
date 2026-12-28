package model

type CartItem struct {
	ProductID     int64  `json:"product_id"`
	Name          string `json:"name"`
	ImageURL      string `json:"image_url"`
	PriceCents    int64  `json:"price_cents"`
	Quantity      int    `json:"quantity"`
	Stock         int    `json:"stock"`
	SubtotalCents int64  `json:"subtotal_cents"`
}

type Cart struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Items      []CartItem `json:"items"`
	TotalItems int        `json:"total_items"`
	TotalCents int64      `json:"total_cents"`
}
