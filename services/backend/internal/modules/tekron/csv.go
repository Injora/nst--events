package tekron

import (
	"bufio"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode"

	"github.com/nst-sdc/nst--events/services/backend/internal/http/httputil"
)

const maxImportRows = 5000

// columnAliases maps each field to normalized Unstop header spellings, most specific first.
var columnAliases = map[string][]string{
	"email":   {"candidatesemail", "candidateemail", "participantemail", "emailaddress", "emailid", "useremail", "email", "mail"},
	"name":    {"candidatesname", "candidatename", "participantname", "fullname", "studentname", "name"},
	"phone":   {"candidatesmobile", "candidatemobile", "candidatesphone", "phonenumber", "mobilenumber", "contactnumber", "phone", "mobile", "contact"},
	"college": {"candidatesorganisation", "candidatesorganization", "candidateorganisation", "collegename", "institutename", "organisationname", "organizationname", "college", "institute", "institution", "university", "organisation", "organization", "collegeinstitute"},
	"team":    {"teamname", "team"},
	"regID":   {"registrationid", "unstopregistrationid", "regid", "referenceid"},
}

type importRow struct {
	email, name, phone, college, team, regID string
}

type parsedCSV struct {
	total        int
	rows         []importRow // unique by email, in file order
	repeated     int         // rows whose email already appeared earlier in the file
	invalidLines []int
}

// normalizeHeader keeps only letters and digits, so "Candidate's Email " and "candidates_email" match.
func normalizeHeader(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func findColumns(header []string) map[string]int {
	positions := make(map[string]int, len(header))
	for i, h := range header {
		key := normalizeHeader(h)
		if _, seen := positions[key]; !seen {
			positions[key] = i
		}
	}
	cols := make(map[string]int, len(columnAliases))
	for field, aliases := range columnAliases {
		for _, alias := range aliases {
			if i, ok := positions[alias]; ok {
				cols[field] = i
				break
			}
		}
	}
	return cols
}

func parseRegistrations(r io.Reader) (parsedCSV, error) {
	// encoding/csv rejects a quoted header that follows a UTF-8 byte order mark, which Excel writes.
	br := bufio.NewReader(r)
	if b, _ := br.Peek(3); string(b) == "\ufeff" {
		_, _ = br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return parsedCSV{}, httputil.BadRequest("The file is empty or is not a CSV")
	}
	cols := findColumns(header)
	if _, ok := cols["email"]; !ok {
		return parsedCSV{}, httputil.BadRequest("No email column found. Export the registrations from Unstop with candidate emails included")
	}

	var out parsedCSV
	seen := map[string]struct{}{}
	for {
		rec, rErr := cr.Read()
		if errors.Is(rErr, io.EOF) {
			return out, nil
		}
		if rErr != nil {
			return parsedCSV{}, httputil.BadRequest("The CSV is malformed: " + rErr.Error())
		}
		get := func(field string) string {
			i, ok := cols[field]
			if !ok || i >= len(rec) {
				return ""
			}
			value := []rune(strings.TrimSpace(strings.ToValidUTF8(rec[i], "")))
			return string(value[:min(len(value), 200)])
		}
		out.total++
		if out.total > maxImportRows {
			return parsedCSV{}, httputil.BadRequest("The file has more than 5000 rows. Split it and import each part")
		}
		email, ok := normalizeEmail(get("email"))
		if !ok {
			line, _ := cr.FieldPos(0)
			out.invalidLines = append(out.invalidLines, line)
			continue
		}
		if _, dup := seen[email]; dup {
			out.repeated++
			continue
		}
		seen[email] = struct{}{}
		out.rows = append(out.rows, importRow{
			email: email, name: get("name"), phone: get("phone"), college: get("college"), team: get("team"), regID: get("regID"),
		})
	}
}
