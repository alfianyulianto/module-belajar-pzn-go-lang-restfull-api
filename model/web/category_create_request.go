package web

type CategoryCreateRequest struct {
	//INFO: untuk melakukan create category kita butuh request apa
	Name string `validate:"required,max=200,min=1" json:"name"`
}
