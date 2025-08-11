package controller

// Response represents a generic API response structure.
type Response struct {
	Code    int         `json:"code" example:200`
	Message string      `json:"message" example:"Success"`
	Data    interface{} `json:"data"`
}
