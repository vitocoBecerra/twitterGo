package models

type Secret struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
	JWTSIGN  string `json:"jwtsign"`
	Database string `json:"database"`
}
