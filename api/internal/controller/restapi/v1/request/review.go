package request

type Review struct {
	Rating int    `json:"rating" validate:"required,min=1,max=5"`
	Text   string `json:"text"   validate:"max=1000"`
}
