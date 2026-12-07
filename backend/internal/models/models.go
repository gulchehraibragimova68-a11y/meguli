package models

import "time"

// Platform roles defined in SPEC.md.
const (
	RoleAdmin     = "administrator"
	RoleBuyer     = "xaridor"
	RoleSeller    = "sotuvchi"
	RoleCourier   = "yetkazib_beruvchi"
	RoleInspector = "nazoratchi"
	RoleSupport   = "texnik_yordam"
)

// ValidRoles lists all supported platform roles.
var ValidRoles = map[string]bool{
	RoleAdmin:     true,
	RoleBuyer:     true,
	RoleSeller:    true,
	RoleCourier:   true,
	RoleInspector: true,
	RoleSupport:   true,
}

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Role      string    `json:"role"`
	Status    string    `json:"status"` // faol, bloklangan
	City      string    `json:"city"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	ID          int64   `json:"id"`
	SellerID    int64   `json:"seller_id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	DistanceKm  float64 `json:"distance_km"`
	WorkingHrs  string  `json:"working_hours"`
	Phone       string  `json:"phone"`
	Rating      float64 `json:"rating"`
	IsVerified  bool    `json:"is_verified"`
}

type Product struct {
	ID             int64     `json:"id"`
	SellerID       int64     `json:"seller_id"`
	StoreID        int64     `json:"store_id"`
	StoreName      string    `json:"store_name,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Category       string    `json:"category"`
	Tags           string    `json:"tags"`
	Price          int64     `json:"price"` // UZS
	Stock          int       `json:"stock"`
	WarrantyMonths int       `json:"warranty_months"`
	ImageEmoji     string    `json:"image_emoji"`
	QualityStatus  string    `json:"quality_status"` // tasdiqlangan, tekshiruvda, rad_etilgan
	QualityScore   int       `json:"quality_score"`  // 0-100
	InspectorNote  string    `json:"inspector_note,omitempty"`
	Rating         float64   `json:"rating"`
	ReviewCount    int       `json:"review_count"`
	IsRecommended  bool      `json:"is_recommended"`
	MatchScore     int       `json:"match_score,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type OrderItem struct {
	ID           int64  `json:"id"`
	OrderID      int64  `json:"order_id"`
	ProductID    int64  `json:"product_id"`
	ProductTitle string `json:"product_title"`
	Quantity     int    `json:"quantity"`
	UnitPrice    int64  `json:"unit_price"`
}

type Order struct {
	ID              int64       `json:"id"`
	BuyerID         int64       `json:"buyer_id"`
	BuyerName       string      `json:"buyer_name,omitempty"`
	SellerID        int64       `json:"seller_id"`
	CourierID       *int64      `json:"courier_id,omitempty"`
	CourierName     string      `json:"courier_name,omitempty"`
	Status          string      `json:"status"` // yangi, qabul_qilindi, yolda, yetkazildi, bekor_qilindi
	TotalAmount     int64       `json:"total_amount"`
	DeliveryAddress string      `json:"delivery_address"`
	PaymentMethod   string      `json:"payment_method"`
	Items           []OrderItem `json:"items"`
	CreatedAt       time.Time   `json:"created_at"`
}

type Review struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	BuyerID   int64     `json:"buyer_id"`
	BuyerName string    `json:"buyer_name"`
	Rating    int       `json:"rating"`
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

type Warranty struct {
	ID           int64     `json:"id"`
	OrderID      int64     `json:"order_id"`
	ProductID    int64     `json:"product_id"`
	ProductTitle string    `json:"product_title"`
	BuyerID      int64     `json:"buyer_id"`
	SerialCode   string    `json:"serial_code"`
	Status       string    `json:"status"` // faol, murojaat_yuborilgan, muddati_tugagan
	ClaimReason  string    `json:"claim_reason,omitempty"`
	ValidUntil   time.Time `json:"valid_until"`
	CreatedAt    time.Time `json:"created_at"`
}

type LifecycleRecord struct {
	ID           int64     `json:"id"`
	ProductID    int64     `json:"product_id"`
	ProductTitle string    `json:"product_title"`
	BuyerID      int64     `json:"buyer_id"`
	Stage        string    `json:"stage"` // foydalanilmoqda, servis, qayta_sotish, trade_in, utilizatsiya
	Condition    string    `json:"condition"`
	Note         string    `json:"note"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Complaint struct {
	ID          int64     `json:"id"`
	OrderID     *int64    `json:"order_id,omitempty"`
	ProductID   *int64    `json:"product_id,omitempty"`
	ReporterID  int64     `json:"reporter_id"`
	Reporter    string    `json:"reporter_name,omitempty"`
	Subject     string    `json:"subject"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // ochiq, tekshirilmoqda, hal_qilindi
	Resolution  string    `json:"resolution,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type FraudAlert struct {
	ID         int64     `json:"id"`
	TargetType string    `json:"target_type"` // product, order, user
	TargetID   int64     `json:"target_id"`
	Severity   string    `json:"severity"` // past, orta, yuqori
	Reason     string    `json:"reason"`
	Status     string    `json:"status"` // ochiq, tasdiqlandi, bekor_qilindi
	CreatedAt  time.Time `json:"created_at"`
}

type SupportTicket struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	UserName      string    `json:"user_name,omitempty"`
	Category      string    `json:"category"`
	Issue         string    `json:"issue"`
	AutoSolution  string    `json:"auto_solution"`
	AssignedRole  string    `json:"assigned_role"`
	Status        string    `json:"status"` // avtomatik_yechim, operatorga_yuborildi, yopildi
	SupportReply  string    `json:"support_reply,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type StoreMessage struct {
	ID        int64     `json:"id"`
	StoreID   int64     `json:"store_id"`
	UserID    int64     `json:"user_id"`
	UserName  string    `json:"user_name"`
	Message   string    `json:"message"`
	Reply     string    `json:"reply"`
	CreatedAt time.Time `json:"created_at"`
}

type CategoryStat struct {
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
	Count    int    `json:"count"`
}

type AnalyticsResponse struct {
	Role               string         `json:"role"`
	TotalSpent         int64          `json:"total_spent"`
	TotalOrders        int            `json:"total_orders"`
	AverageOrder       int64          `json:"average_order"`
	ActiveWarranties   int            `json:"active_warranties"`
	TotalRevenue       int64          `json:"total_revenue"`
	DeliveredOrders    int            `json:"delivered_orders"`
	CategoryBreakdown  []CategoryStat `json:"category_breakdown"`
	Insight            string         `json:"insight"`
}
