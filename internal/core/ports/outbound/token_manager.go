package outbound

type TokenManager interface {
	GenerateToken(userID uint) (string, error)
}
