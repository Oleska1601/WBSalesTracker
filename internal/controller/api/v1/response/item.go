package response

type CreateItemResponse struct {
	ID int `json:"id"`
}

func ToCreateItemResponse(id int) *CreateItemResponse {
	return &CreateItemResponse{ID: id}
}
