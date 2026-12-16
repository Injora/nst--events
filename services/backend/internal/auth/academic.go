package auth

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/nst-sdc/nst--events/services/backend/internal/database/sqlc"
)

var adypuEmailRegex = regexp.MustCompile(`^([a-z])(\d{2})[a-z0-9]+@adypu\.edu\.in$`)

// ParsedAcademicSignal holds the program prefix and admission year extracted from an ADYPU email.
type ParsedAcademicSignal struct {
	Prefix        string
	AdmissionYear int32
}

// ParseAdypuEmail extracts the program prefix and admission year from [prefix][yy][id]@adypu.edu.in.
func ParseAdypuEmail(email string) (ParsedAcademicSignal, bool) {
	normalized := strings.TrimSpace(strings.ToLower(email))
	matches := adypuEmailRegex.FindStringSubmatch(normalized)
	if len(matches) != 3 {
		return ParsedAcademicSignal{}, false
	}
	yearNum, err := strconv.Atoi(matches[2])
	if err != nil {
		return ParsedAcademicSignal{}, false
	}
	return ParsedAcademicSignal{
		Prefix:        matches[1],
		AdmissionYear: int32(2000 + yearNum),
	}, true
}

// ResolveAdypuBatchID resolves the target AcademicBatch ID for an @adypu.edu.in email.
func ResolveAdypuBatchID(ctx context.Context, q *sqlc.Queries, email string) (uuid.UUID, bool, error) {
	normalized := strings.TrimSpace(strings.ToLower(email))
	if !strings.HasSuffix(normalized, "@adypu.edu.in") {
		return uuid.Nil, false, nil
	}

	if sig, ok := ParseAdypuEmail(normalized); ok {
		batches, err := q.ListAcademicBatchesByAdmissionYear(ctx, sig.AdmissionYear)
		if err != nil {
			return uuid.Nil, false, err
		}
		if len(batches) == 1 {
			return batches[0], true, nil
		}
		return uuid.Nil, false, nil
	}

	fallback, err := q.ListAcademicBatchesByProgramAndYears(ctx, sqlc.ListAcademicBatchesByProgramAndYearsParams{
		AdmissionYear:  2024,
		GraduationYear: 2028,
		Code:           "BTECH-AIML",
	})
	if err != nil {
		return uuid.Nil, false, err
	}
	if len(fallback) == 1 {
		return fallback[0], true, nil
	}
	return uuid.Nil, false, nil
}
