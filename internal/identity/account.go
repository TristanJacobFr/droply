package identity

type AccountType string

const (
	AccountTypeUser  AccountType = "user"
	AccountTypeAdmin AccountType = "admin"
)

type Account struct {
	ID          string      `json:"id"`
	DisplayName string      `json:"displayName"`
	AccountType AccountType `json:"accountType"`
}

func (a Account) IsAdmin() bool { return a.AccountType == AccountTypeAdmin }
