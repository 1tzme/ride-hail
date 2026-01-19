package specification

import "ride-hail/pkg/sqlc"

type MatchingSpec struct {
	queries sqlc.Querier
}

func NewMatchingSpec(queries sqlc.Querier) *MatchingSpec {
	return &MatchingSpec{
		queries: queries,
	}
}

func (s *MatchingSpec) Accept() error {
	return nil
}

func (s *MatchingSpec) Reject() error {
	return nil
}
