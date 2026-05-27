package dto

type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

func (p *PaginationParams) Normalize() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

func (p *PaginationParams) GetOffset() int {
	return (p.Page - 1) * p.PageSize
}

func (p *PaginationParams) GetLimit() int {
	return p.PageSize
}

type ListQueryParams struct {
	PaginationParams
	AppID      string `query:"app_id"`
	EventType  string `query:"event_type"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
	SortBy     string `query:"sort_by"`
	SortOrder  string `query:"sort_order"`
	Search     string `query:"search"`
	Status     string `query:"status"`
}

func (p *ListQueryParams) Normalize() {
	p.PaginationParams.Normalize()

	if p.SortBy == "" {
		p.SortBy = "created_at"
	}
	if p.SortOrder != "asc" && p.SortOrder != "desc" {
		p.SortOrder = "desc"
	}
}
