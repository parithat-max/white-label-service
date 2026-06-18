package shared

import (
	"context"

	"gorm.io/gorm"

	"git.robodev.co/white-label/white-label-service/internal/port/outbound"
)

// txCtxKey is the private key under which an in-flight gorm transaction is
// stashed in a context. Unexported so only this package can publish a tx.
type txCtxKey struct{}

// TxManager implements outbound.TxManager backed by GORM.
type TxManager struct {
	db *gorm.DB
}

var _ outbound.TxManager = (*TxManager)(nil)

func NewTxManager(db *gorm.DB) *TxManager { return &TxManager{db: db} }

// WithinTx runs fn inside one gorm transaction, propagated via context.
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(context.WithValue(ctx, txCtxKey{}, tx))
	})
}

// TxFromContext extracts a gorm tx from ctx if WithinTx put one there.
func TxFromContext(ctx context.Context) *gorm.DB {
	tx, _ := ctx.Value(txCtxKey{}).(*gorm.DB)
	return tx
}

// DBFromContext returns the tx bound to ctx, or the fallback DB if none.
// Every repository method opens with this so transactional and
// non-transactional callers share one query path.
func DBFromContext(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx := TxFromContext(ctx); tx != nil {
		return tx.WithContext(ctx)
	}
	return fallback.WithContext(ctx)
}