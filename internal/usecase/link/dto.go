package link

type CreateLinkInput struct {
	Title string `json:"title" validate:"required,max=80"`
	URL   string `json:"url" validate:"required,url"`
	Icon  string `json:"icon" validate:"omitempty,max=100"`
}

type UpdateLinkInput struct {
	Title    *string `json:"title" validate:"omitempty,max=80"`
	URL      *string `json:"url" validate:"omitempty,url"`
	Icon     *string `json:"icon" validate:"omitempty,max=100"`
	IsActive *bool   `json:"is_active"`
}

type ReorderItem struct {
	ID         string `json:"id" validate:"required"`
	OrderIndex int    `json:"order_index" validate:"min=0"`
}

type ReorderLinksInput struct {
	Links []ReorderItem `json:"links" validate:"required,min=1"`
}
