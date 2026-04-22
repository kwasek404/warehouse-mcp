package api

type Box struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	ParentID    *string `json:"parent_id"`
	Description *string `json:"description"`
	PhotoURL    *string `json:"photo_url"`
	CreatedAt   int64   `json:"created_at"`
}

type Item struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Quantity    int     `json:"quantity"`
	BoxID       *string `json:"box_id"`
	PhotoURL    *string `json:"photo_url"`
	Tags        *string `json:"tags"`
	CreatedAt   int64   `json:"created_at"`
	UpdatedAt   int64   `json:"updated_at"`
}

type Checkout struct {
	ID               string  `json:"id"`
	ItemID           string  `json:"item_id"`
	Quantity         int     `json:"quantity"`
	Reason           *string `json:"reason"`
	CheckedOutAt     int64   `json:"checked_out_at"`
	ReturnedAt       *int64  `json:"returned_at"`
	ReturnedQuantity *int    `json:"returned_quantity"`
}

type CheckoutWithItem struct {
	Checkout
	ItemName string  `json:"item_name"`
	BoxID    *string `json:"box_id"`
}

type BoxWithItems struct {
	Box
	Items []Item `json:"items"`
}

type ItemWithCheckouts struct {
	Item
	ActiveCheckouts []Checkout `json:"active_checkouts"`
}
