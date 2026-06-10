package pkg

type AppError struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

var (
	ErrUnauthorized       = &AppError{"UNAUTHORIZED", 401}
	ErrInvalidCredentials = &AppError{"INVALID_CREDENTIALS", 401}
	ErrTokenExpired       = &AppError{"TOKEN_EXPIRED", 401}
	ErrForbidden          = &AppError{"FORBIDDEN", 403}
	ErrAccountDisabled    = &AppError{"ACCOUNT_DISABLED", 403}
	ErrEmailNotVerified   = &AppError{"EMAIL_NOT_VERIFIED", 403}
	ErrNotFound           = &AppError{"NOT_FOUND", 404}
	ErrInternalServer     = &AppError{"INTERNAL_SERVER_ERROR", 500}
)
