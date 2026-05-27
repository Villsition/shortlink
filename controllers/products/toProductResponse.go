package products

import (
	"project_3/models"
)

type ProductResponse struct {
	Id               int64   `json:"id"`
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	CoverImage       string  `json:"cover_image"`
	Price            float64 `json:"price"`
	Stock            int     `json:"stock"`
	Sold             int     `json:"sold"`
	SeckillStartTime string  `json:"seckill_start_time"`
	SeckillEndTime   string  `json:"seckill_end_time"`
	Status           int8    `json:"status"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

func toProductResponse(p *models.Products) *ProductResponse {
	if p == nil {
		return nil
	}

	return &ProductResponse{
		Id:               p.Id,
		Name:             p.Name,
		Description:      p.Description,
		CoverImage:       p.CoverImage,
		Price:            p.Price,
		Stock:            p.Stock,
		Sold:             p.Sold,
		SeckillStartTime: formatTime(p.SeckillStartTime),
		SeckillEndTime:   formatTime(p.SeckillEndTime),
		Status:           p.Status,
		CreatedAt:        formatTime(p.CreatedAt),
		UpdatedAt:        formatTime(p.UpdatedAt),
	}

}

func ToProductResponseList(products []models.Products) []ProductResponse {
	var result []ProductResponse
	for _, p := range products {
		result = append(result, *toProductResponse(&p))
	}
	return result
}
