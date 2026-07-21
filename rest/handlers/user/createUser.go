package user;
import (
	"ecommercerev/database"
	"encoding/json"
	"net/http"
	"ecommercerev/util"
);


func CreateUser(w http.ResponseWriter,r *http.Request){
var newUser database.User;

err:=json.NewDecoder(r.Body).Decode(&newUser);
if(err != nil){
	http.Error(w,"Error decoding request body",http.StatusBadRequest);
}

userdata :=database.Store(newUser);
if(userdata != nil){
	util.SendResponse(w, http.StatusCreated, util.ResponseType{
		Error:   nil,
		Data:    userdata,
		Message: "User created successfully",
	});
	return;
}

util.ErrorResponse(w, http.StatusCreated, "Failed to create user")
}
