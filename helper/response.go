package helper

import (
	"encoding/json"
	"net/http"
)

type ResponseWithData struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

type ResponseWithoutData struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// SwaggerResponse ini hanya untuk dokumentasi Swagger
type SwaggerResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func Response(w http.ResponseWriter, code int, message string, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	var response any
	status := "success"

	// cek apakah code nya success atau failed
	if code >= 400 {
		status = "failed"
	}

	// cek apakah response nya ada data atau tidak
	if payload != nil { // jika ada data
		response = &ResponseWithData{
			Status:  status,
			Message: message,
			Data:    payload,
		}
	} else { // jika tidak ada data
		response = &ResponseWithoutData{
			Status:  status,
			Message: message,
		}
	}

	res, err := json.Marshal(response)
	if err != nil {
		panic(err.Error())
	}
	w.Write(res)

}
