package types

const (
	RoleSuperUser = "super_user"
	RoleAdmin     = "admin"
	RoleUser      = "user"
)

type Page struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}
