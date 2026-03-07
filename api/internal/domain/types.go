package domain

import "time"

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	User        User   `json:"user"`
}

type AuthClaims struct {
	UserID   string
	Role     string
	Email    string
	FullName string
}

type MyDay struct {
	TasksToday   int `json:"tasksToday"`
	OverdueTasks int `json:"overdueTasks"`
	OpenTickets  int `json:"openTickets"`
	UnreadAlerts int `json:"unreadAlerts"`
}

type MetricSnapshot struct {
	ProductName string  `json:"productName"`
	MetricCode  string  `json:"metricCode"`
	MetricName  string  `json:"metricName"`
	Value       float64 `json:"value"`
	Date        string  `json:"date"`
}

type MetricCatalogItem struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Formula     string `json:"formula"`
	Unit        string `json:"unit"`
}

type UpdateMetricCatalog struct {
	Code        string
	Name        string
	Description string
	Formula     string
	Unit        string
}

type PlanFactItem struct {
	ProductName string  `json:"productName"`
	MetricCode  string  `json:"metricCode"`
	MetricName  string  `json:"metricName"`
	Plan        float64 `json:"plan"`
	Fact        float64 `json:"fact"`
	Date        string  `json:"date"`
}

type MetricImportRow struct {
	ProductCode string  `json:"productCode"`
	MetricCode  string  `json:"metricCode"`
	Value       float64 `json:"value"`
	Date        string  `json:"date"`
}

type ImportResult struct {
	ImportID string `json:"importId"`
	Inserted int    `json:"inserted"`
}

type ImportJob struct {
	ID           string    `json:"id"`
	Source       string    `json:"source"`
	Status       string    `json:"status"`
	RowsTotal    int       `json:"rowsTotal"`
	RowsLoaded   int       `json:"rowsLoaded"`
	ErrorMessage string    `json:"errorMessage"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Alert struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

type ProcessTask struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	OwnerRole string    `json:"ownerRole"`
	DueAt     time.Time `json:"dueAt"`
}

type Ticket struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	Author      string    `json:"author"`
}

type TicketComment struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateTicket struct {
	Title       string
	Description string
	Priority    string
}
