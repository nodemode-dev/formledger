package billing

import "context"

type View struct {
	*Doc
	Outstanding        int64   `json:"outstanding"`
	JournalEntryNumber *string `json:"journalEntryNumber"`
}

func (s *Service) Get(ctx context.Context, id string) (*View, error) {
	d, err := loadInvoice(ctx, s.st.R, id)
	if err != nil {
		return nil, err
	}
	v := &View{Doc: d}
	if v.Outstanding, err = Outstanding(ctx, s.st.R, id); err != nil {
		return nil, err
	}
	if d.JournalEntryID != nil {
		if err := s.st.R.QueryRowContext(ctx, `SELECT number FROM journal_entries WHERE id = ?`, *d.JournalEntryID).Scan(&v.JournalEntryNumber); err != nil {
			return nil, err
		}
	}
	return v, nil
}
