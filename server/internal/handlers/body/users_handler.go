package handlers_body

type RegisterBody struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
