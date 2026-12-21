package shared

type Page struct {
	Limit  int32
	Offset int32
}

func (p Page) Normalize(defaultLimit, maxLimit int32) Page {
	limit := p.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}
	return Page{
		Limit:  limit,
		Offset: offset,
	}
}
