package models

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	User        User   `json:"user"`
}

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

type MetricSnapshot struct {
	ProductName string  `json:"productName"`
	MetricCode  string  `json:"metricCode"`
	MetricName  string  `json:"metricName"`
	Value       float64 `json:"value"`
	Date        string  `json:"date"`
}

type MetricImportRow struct {
	ProductCode string  `json:"productCode" binding:"required"`
	MetricCode  string  `json:"metricCode" binding:"required"`
	Value       float64 `json:"value" binding:"required"`
	Date        string  `json:"date" binding:"required"`
}

type UpdateMetricCatalogRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Formula     string `json:"formula"`
	Unit        string `json:"unit"`
}

type CreateTicketRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high"`
}

type AddTicketCommentRequest struct {
	Message string `json:"message" binding:"required"`
}

type UpdateTicketStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=open in_progress done"`
}
