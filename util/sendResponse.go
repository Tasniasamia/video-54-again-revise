package util;
import (
"net/http"
"encoding/json"
)

type ResponseType struct{
	Error error `json:"error"`;
	Data interface{} `json:"data"`;
	Message string `json:"message"`;
}

func SendResponse(w http.ResponseWriter,statusCode int,response ResponseType){
w.WriteHeader(http.StatusCreated);
json.NewEncoder(w).Encode(response)
}