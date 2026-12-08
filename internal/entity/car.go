package entity

type Car struct {
	Make    string `json:"make"`
	Model   string `json:"model"`
	PowerKW uint16 `json:"power_kw"`
	Country string `json:"country"`
}
