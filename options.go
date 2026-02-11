package pgxadapter

// Option defines the functional option for configuring the adapter.
type Option func(*Adapter)

// WithTableName sets the table name for the adapter.
func WithTableName(tableName string) Option {
	return func(a *Adapter) {
		a.tableName = tableName
	}
}

// WithDatabase sets the database name for the adapter (if needed).
// Currently, pgx connection string handling usually covers this,
// but if we need specific logic, we can add it here.
// func WithDatabase(dbName string) Option {
// 	return func(a *Adapter) {
// 		// ...
// 	}
// }

// helper to apply options
func (a *Adapter) applyOptions(opts ...Option) {
	for _, opt := range opts {
		opt(a)
	}
}
