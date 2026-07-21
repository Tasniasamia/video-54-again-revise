package database


type User struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var Users []User

func Store(u User) *User {
	if (u.Email == "") && (u.Password == "") {
		return nil
	}
	u.Id = len(Users) + 1
	Users = append(Users, u);
	return &u

}