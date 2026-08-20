package http

import "cry-053/internal/domain"

type validateResponse struct {
	Package domain.ConfigPackage    `json:"package"`
	Report  domain.ValidationReport `json:"report"`
}
type actionRequest struct {
	Actor string `json:"actor"`
}
