package example

type Example struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Age       int    `json:"age"`
	LastLogin string `json:"last_login"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ExampleRegister struct {
	Name string `json:"name" validate:"required"`
	Age  int    `json:"age" validate:"required"`
}
