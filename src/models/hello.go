package models

type HelloResponse struct {
	Message string `json:"message"`
}

type HelloRequest struct {
	Name string `json:"name"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
