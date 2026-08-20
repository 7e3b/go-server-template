package order

type Order struct {
	Id        string `json:"id"`
	CreatedBy string `json:"created_by"`
	Value     string `json:"value"`
}
