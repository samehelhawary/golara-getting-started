package desk

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/samehelhawary/golara-framework/bus"
	"github.com/samehelhawary/golara-framework/cache"
	"github.com/samehelhawary/golara-framework/database/strata"
	"github.com/samehelhawary/golara-framework/filesystem"
	"github.com/samehelhawary/golara-framework/foundation"
	"github.com/samehelhawary/golara-framework/pipeline"
	"github.com/samehelhawary/golara-framework/support/str"

	"helpdesk/app/casts"
	"helpdesk/app/models"
)

// ImportDisk keeps an uploaded customer file until the import has read
// it: the private local disk, which the worker shares with the app.
const ImportDisk = "local"

// ImportPart is how many rows one job of an import saves.
const ImportPart = 500

// ErrColumns is a file without the columns an import needs.
var ErrColumns = errors.New("the file needs the columns name and email")

// CustomerRow is one customer of a file.
type CustomerRow struct {
	Name, Email string
	Phone       *string
}

// columns finds the columns in the first line: name and email in any
// order, phone if it is there.
func columns(header []string) (name, email, phone int, err error) {
	at := func(col string) int {
		return slices.IndexFunc(header, func(h string) bool {
			return strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")), col)
		})
	}
	name, email, phone = at("name"), at("email"), at("phone")
	if name < 0 || email < 0 {
		return 0, 0, 0, ErrColumns
	}
	return name, email, phone, nil
}

// CountRows checks a file's first line and counts the rows after it.
func CountRows(r io.Reader) (int, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return 0, ErrColumns
	}
	if _, _, _, err := columns(header); err != nil {
		return 0, err
	}
	n := 0
	for {
		if _, err := cr.Read(); errors.Is(err, io.EOF) {
			return n, nil
		} else if err != nil {
			return 0, fmt.Errorf("line %d: %w", n+2, err)
		}
		n++
	}
}

// ReadPart reads rows from to to (counted from 1, after the first line)
// of a file on ImportDisk. Rows without a name or a valid address are
// left out and counted.
func ReadPart(ctx context.Context, path string, from, to int) (rows []CustomerRow, skipped int, err error) {
	disk, err := filesystem.Drive(ImportDisk)
	if err != nil {
		return nil, 0, err
	}
	f, err := disk.ReadStream(ctx, path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	cr := csv.NewReader(f)
	cr.FieldsPerRecord = -1
	header, err := cr.Read()
	if err != nil {
		return nil, 0, err
	}
	name, email, phone, err := columns(header)
	if err != nil {
		return nil, 0, err
	}
	for n := 1; n <= to; n++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, 0, err
		}
		if n < from {
			continue
		}
		row, ok := customerRow(rec, name, email, phone)
		if !ok {
			skipped++
			continue
		}
		rows = append(rows, row)
	}
	return rows, skipped, nil
}

func customerRow(rec []string, name, email, phone int) (CustomerRow, bool) {
	field := func(i int) string {
		if i < 0 || i >= len(rec) {
			return ""
		}
		return rec[i]
	}
	row := CustomerRow{Name: field(name), Email: field(email)}
	if p := field(phone); p != "" {
		row.Phone = &p
	}
	row, err := rowSteps.ThenReturn(context.Background(), row)
	return row, err == nil
}

// errSkip leaves a row out of an import.
var errSkip = errors.New("desk: the row is left out")

// rowSteps tidy and check an imported row, one step after the other
// (episode 71). A step returns errSkip to leave the row out.
var rowSteps = pipeline.New[CustomerRow]().Through(tidyName, tidyEmail, tidyPhone)

// tidyName squeezes the spaces, and gives "ADA LOVELACE" or "ada lovelace"
// capitals: "Ada Lovelace". A name in mixed case, such as "Ada McLeod",
// is the customer's own spelling and stays.
func tidyName(ctx context.Context, row CustomerRow, next pipeline.Next[CustomerRow]) (CustomerRow, error) {
	name := str.Of(row.Name).Squish()
	if s := name.String(); s == strings.ToUpper(s) || s == strings.ToLower(s) {
		name = name.Lower().Title()
	}
	row.Name = name.String()
	if row.Name == "" || str.Length(row.Name) > 255 {
		return row, errSkip
	}
	return next(ctx, row)
}

// tidyEmail keeps only a plain address, in small letters.
func tidyEmail(ctx context.Context, row CustomerRow, next pipeline.Next[CustomerRow]) (CustomerRow, error) {
	row.Email = str.Of(row.Email).Trim().Lower().String()
	if a, err := mail.ParseAddress(row.Email); err != nil || a.Address != row.Email || len(row.Email) > 255 {
		return row, errSkip
	}
	return next(ctx, row)
}

// tidyPhone writes the phone number the way the help desk keeps it; a
// number it can't read is left out, and the row stays.
func tidyPhone(ctx context.Context, row CustomerRow, next pipeline.Next[CustomerRow]) (CustomerRow, error) {
	if row.Phone != nil {
		raw := *row.Phone
		row.Phone = nil
		if p := casts.ParsePhone(raw).Number; p != "" && len(p) <= 30 {
			row.Phone = &p
		}
	}
	return next(ctx, row)
}

// SaveCustomers adds the rows, or updates the name and phone of
// customers who are there already: saving the same rows twice changes
// nothing, so a part can safely run again.
func SaveCustomers(ctx context.Context, rows []CustomerRow) (int64, error) {
	values := make([]map[string]any, 0, len(rows))
	seen := make(map[string]int, len(rows))
	for _, r := range rows {
		v := map[string]any{models.CustomerColName: r.Name, models.CustomerColEmail: r.Email, models.CustomerColPhone: r.Phone}
		if i, ok := seen[r.Email]; ok {
			values[i] = v // one statement can't change a row twice: the last row wins
			continue
		}
		seen[r.Email] = len(values)
		values = append(values, v)
	}
	if len(values) == 0 {
		return 0, nil
	}
	return strata.Query[*models.Customer](ctx).Upsert(ctx, values,
		[]string{models.CustomerColEmail}, []any{models.CustomerColName, models.CustomerColPhone})
}

// DropImport deletes an uploaded customer file.
func DropImport(ctx context.Context, path string) error {
	disk, err := filesystem.Drive(ImportDisk)
	if err != nil {
		return err
	}
	return disk.Delete(ctx, path)
}

// ImportStatus is where a customer import is: the import page shows it,
// and asks for it again while the import runs.
type ImportStatus struct {
	ID       string    `json:"id"`
	File     string    `json:"file"`
	By       string    `json:"by"`
	Rows     int       `json:"rows"`
	Saved    int       `json:"saved"`    // customers saved so far
	Skipped  int       `json:"skipped"`  // rows left out
	Progress int       `json:"progress"` // 0 to 100
	Failed   int       `json:"failed"`   // parts that failed
	Finished bool      `json:"finished"`
	Stopped  bool      `json:"stopped"`
	Started  time.Time `json:"started"`
}

// importCount is the cache key of what an import has done.
func importCount(batch, what string) string { return "imports:" + batch + ":" + what }

// CountImport adds what a part did to its import's counts. The batch only
// counts parts; these count rows.
func CountImport(ctx context.Context, batch string, saved, skipped int) error {
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return err
	}
	if _, err := repo.Increment(ctx, importCount(batch, "saved"), int64(saved)); err != nil {
		return err
	}
	_, err = repo.Increment(ctx, importCount(batch, "skipped"), int64(skipped))
	return err
}

// StatusOf reads an import: its batch, and its counts.
func StatusOf(ctx context.Context, b *bus.Batch) (ImportStatus, error) {
	s := ImportStatus{ID: b.ID, Failed: b.FailedJobs, Finished: b.Finished(), Stopped: b.Cancelled(), Started: b.CreatedAt}
	_, _ = b.Options.Value("file", &s.File)
	_, _ = b.Options.Value("by", &s.By)
	_, _ = b.Options.Value("rows", &s.Rows)
	repo, err := foundation.FromContext(ctx).Cache().Repository()
	if err != nil {
		return s, err
	}
	if s.Saved, _, err = cache.Get[int](ctx, repo, importCount(b.ID, "saved")); err != nil {
		return s, err
	}
	if s.Skipped, _, err = cache.Get[int](ctx, repo, importCount(b.ID, "skipped")); err != nil {
		return s, err
	}
	if s.Rows > 0 {
		s.Progress = min(100, (s.Saved+s.Skipped)*100/s.Rows)
	}
	return s, nil
}
