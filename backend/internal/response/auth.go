package response

import "scaffold/internal/models/base"

type Login struct {
	base.ModelBaseID
	base.ModelBaseName
	AccessToken    string `json:"access_token"`
	CurrencySymbol string `json:"currency_symbol"`
	AppName        string `json:"app_name"`
	Phone          string `json:"phone"`
	Themnavy       string `json:"theme_navy"`
}
