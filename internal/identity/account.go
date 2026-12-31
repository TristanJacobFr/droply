package identity

type AccountType string

const AccountTypeUser AccountType = "user"

type Account struct {
	ID          string      `json:"id"`
	DisplayName string      `json:"displayName"`
	AccountType AccountType `json:"accountType"`
}
