package transactions

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/google/uuid"

	"microinvest/api/internal/money"
)

// hashVersion — версия канонической формы; меняется при изменении состава полей.
const hashVersion = "v1"

// RequestHash — SHA-256 нормализованного payload взноса (§6.4):
// версия, user_id, portfolio_id, тип операции и сумма ровно с 2 знаками, через "\n".
// Все компоненты не содержат "\n", поэтому сериализация однозначна. "15", "15.0" и "15.00"
// дают одну сумму 1500 коп. и один хэш. Idempotency-Key в хэш намеренно не входит:
// это отдельная координата уникальности (UNIQUE (user_id, idempotency_key)).
func RequestHash(userID, portfolioID uuid.UUID, operationType string, amount money.Kopecks) string {
	canon := strings.Join([]string{
		hashVersion, userID.String(), portfolioID.String(), operationType, amount.String(),
	}, "\n")
	sum := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(sum[:])
}
