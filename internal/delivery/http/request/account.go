package request

type AccountRequest struct {
	CustomerType    string `json:"customer_type" validate:"required,oneof=INDIVIDUAL CORPORATE"`
	Name            string `json:"name" validate:"required,min=3"`
	PhoneNumber     string `json:"phone_number" validate:"required,numeric"`
	Email           string `json:"email" validate:"required,email"`
	Pin             string `json:"pin" validate:"required,numeric,len=6"`
	InitialDeposit  int64  `json:"initial_deposit" validate:"required,gt=50000"`
	IdentityNumber  string `json:"identity_number" validate:"required,numeric,min=13,max=16"`
	TaxID           string `json:"tax_id,omitempty"`
	Occupation      string `json:"occupation,omitempty"`
	OfficeAddress   string `json:"office_address,omitempty"`
	CustomerAddress string `json:"customer_address,omitempty"`
}
