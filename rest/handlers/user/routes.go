package user;

import (
	"net/http"
	"ecommercerev/rest/middlewares"
	"fmt"
)

func welcome(w http.ResponseWriter,r *http.Request){
fmt.Fprintln(w,"Welcome to The server");
}

func UserRoutes(mux *http.ServeMux){
	mux.Handle("/",http.HandlerFunc(welcome));
	mux.Handle("POST /user",middleware.With(http.HandlerFunc(CreateUser),middleware.Logger,middleware.Cors));
}
