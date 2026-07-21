package rest;
import (
	 "ecommercerev/rest/middlewares"
	"net/http"
	"ecommercerev/rest/handlers/user"
	"ecommercerev/config"
)

func Server(){
	env:=config.GetConfig();
	mux :=http.NewServeMux();
	wrapMux:=middleware.Use(mux,middleware.Logger,middleware.Preflight,middleware.Cors);
    user.UserRoutes(mux);

    address :=":"+env.Port;
	err:=http.ListenAndServe(address,wrapMux);

	if(err != nil){
		panic(err);
	}
}