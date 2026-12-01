package postgresql

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	apperr "github.com/MuhammedJavad/atm/internal/pkg/err"
)

// RepositoryError translates persistence failures at the repository boundary.
func RepositoryError(err error, entity string) error {
	if err == nil {
		return nil
	}
	var applicationError *apperr.Error
	if errors.As(err, &applicationError) {
		return err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperr.NotFound(entity)
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return apperr.DomainError(errors.New(entity + " already exists"))
	}
	if errors.Is(err, gorm.ErrForeignKeyViolated) ||
		errors.Is(err, gorm.ErrCheckConstraintViolated) {
		return apperr.DomainError(errors.New(entity + " violates a database constraint"))
	}

	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505", "23503", "23514", "23P01":
			return apperr.DomainError(errors.New(entity + " violates a database constraint"))
		}
	}
	return apperr.InternalError()
}
