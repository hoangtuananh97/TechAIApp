package news

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"time"

	"localai/internal/netgate"
	"localai/internal/web"
)

const (
	picturesAtOnce = 3 // a large one needs a lot of memory while it is made small
	pictureTime    = 15 * time.Second
)

// Picture returns the picture of an article as a small JPEG. It is fetched the first time somebody looks at it, and kept as long as the article.
// Newspapers keep their pictures at an address of their own, so only what the person blocked is left out.
func (d *Desk) Picture(ctx context.Context, item int64) ([]byte, error) {
	var address string
	var small []byte
	err := d.db.QueryRowContext(ctx, `SELECT i.picture, p.jpeg FROM news_item i LEFT JOIN news_picture p ON p.item = i.id WHERE i.id = ? AND i.picture <> ''`, item).Scan(&address, &small)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, ErrGone
	case err != nil || len(small) > 0:
		return small, err
	}
	a, err := netgate.ParseAddress(address)
	if err != nil {
		return nil, err
	}
	select {
	case d.pictures <- struct{}{}:
		defer func() { <-d.pictures }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	// Asked after the wait, in which the person may have blocked the website.
	if verdict, err := d.web.Judge(ctx, a.Host); err != nil {
		return nil, err
	} else if verdict == web.Blocked {
		return nil, ErrBlocked
	}
	soon, cancel := context.WithTimeout(ctx, cmp.Or(d.o.PictureTime, pictureTime)) // a server that never ends would keep others waiting
	file, err := d.o.Picture(soon, a)
	cancel()
	if err == nil {
		small, err = d.worker.Thumb(ctx, file)
	}
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(err, netgate.ErrOffline), errors.Is(err, netgate.ErrNoNetwork), errors.Is(err, netgate.ErrNoAnswer), errors.Is(err, netgate.ErrTimeout):
		return nil, err // the next time it may work
	case err != nil:
		_, dbErr := d.db.ExecContext(ctx, `UPDATE news_item SET picture = '' WHERE id = ?`, item)
		return nil, errors.Join(err, dbErr)
	}
	// The article may be gone by now, and then nothing is kept.
	_, err = d.db.ExecContext(ctx, `INSERT INTO news_picture (item, jpeg) SELECT id, ? FROM news_item WHERE id = ? ON CONFLICT (item) DO NOTHING`, small, item)
	return small, err
}
