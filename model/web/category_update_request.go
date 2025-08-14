package web

type CategoryUpdateRequest struct {
	//INFO: untuk melakukan update category kita butuh Id dan yang diupdate name
	Id   int    `validate:"required"`
	Name string `validate:"required,max=200,min=1" json:"name"`
}
