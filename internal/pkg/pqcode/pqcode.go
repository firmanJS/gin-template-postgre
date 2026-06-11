package pqcode

const (
	UniqueViolation      = "23505"
	ForeignKeyViolation  = "23503"
	NotNullViolation     = "23502"
	CheckViolation       = "23514"
	SerializationFailure = "40001"
	DeadlockDetected     = "40P01"
	StringDataTruncation = "22001"
	NumericValueOutOfRange = "22003"
	UndefinedTable       = "42P01"
	UndefinedColumn      = "42703"
	DiskFull             = "53100"
)
