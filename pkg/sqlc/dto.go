package sqlc

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func NumericFromFloat(v float64) pgtype.Numeric {
	str := fmt.Sprintf("%.8f", v)

	var n pgtype.Numeric
	err := n.Scan(str)
	if err != nil {
		return pgtype.Numeric{Valid: false}
	}
	return n
}

func Int4FromInt32(v int32) pgtype.Int4 {
	var n pgtype.Int4
	_ = n.Scan(v)
	return n
}

func TimeToPgxTime(t time.Time) pgtype.Timestamp {
	var ts pgtype.Timestamp
	_ = ts.Scan(t)
	return ts
}

func BoolFromBool(v bool) pgtype.Bool {
	return pgtype.Bool{
		Bool:  v,
		Valid: true,
	}
}

func BoolToBool(v pgtype.Bool) bool {
	if !v.Valid {
		return false
	}
	return v.Bool
}

func Int4ToInt32(i pgtype.Int4) int32 {
	if !i.Valid {
		return 0
	}
	return i.Int32
}
func NumericToFloat(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return f.Float64
}