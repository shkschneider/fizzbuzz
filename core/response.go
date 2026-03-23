package core

type Response struct {
	Result string `json:"result"`
}

type ResponseStats struct {
	Count  uint   `json:"count"`
	Uri    string `json:"uri"`
}

type ResponseError struct {
	Code    uint   `json:"code"`
	Message string `json:"message"`
}
