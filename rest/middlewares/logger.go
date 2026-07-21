package middleware

import (
	"log"
	"net/http"
);
 

func Logger(next http.Handler)http.Handler{
	res:= func(w http.ResponseWriter,r *http.Request){

	log.Println("Method is ",r.Method)
     next.ServeHTTP(w,r)
	}

	return http.HandlerFunc(res);
}