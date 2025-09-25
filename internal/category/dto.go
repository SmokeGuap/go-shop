package category

import "time"

type CreateCategoryRequest struct {
	Name string `json:"name" validate:"required,max=255"`
}

type UpdateCategoryRequest struct {
	Name string `json:"name" validate:"required,max=255"`
}

type CategoryResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r CreateCategoryRequest) ToModel() Category {
	return Category{
		Name: r.Name,
	}
}

func (r UpdateCategoryRequest) Apply(p *Category) {
	p.Name = r.Name
}

func NewCategoryResponse(p Category) CategoryResponse {
	return CategoryResponse{
		ID:        p.ID,
		Name:      p.Name,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func NewCategoriesResponse(categories []Category) []CategoryResponse {
	response := make([]CategoryResponse, 0, len(categories))
	for _, p := range categories {
		response = append(response, NewCategoryResponse(p))
	}
	return response
}
