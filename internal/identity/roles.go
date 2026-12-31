package identity

import "context"

// SetRole is an operator-only operation. OAuth sign-in never assigns roles.
func SetRole(ctx context.Context, repository RoleRepository, provider, providerID string, role AccountType) (Account, error) {
	if role != AccountTypeUser && role != AccountTypeAdmin {
		return Account{}, ErrInvalidAccountType
	}
	if provider == "" || providerID == "" {
		return Account{}, ErrAccountNotFound
	}
	return repository.SetAccountType(ctx, provider, providerID, role)
}
