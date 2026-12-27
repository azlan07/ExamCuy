package handler

import (
	cryptorand "crypto/rand"
	"math/big"
	"net/http"
	"runtime"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
)

const maxCards = 50

// Printed on paper and typed by hand: no look-alikes such as 0/o or 1/l/i.
func readablePassword() string {
	const charset = "abcdefghjkmnpqrstuvwxyz23456789"
	b := make([]byte, 8)
	for i := range b {
		n, _ := cryptorand.Int(cryptorand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return string(b)
}

type loginCard struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Class    string `json:"class_name"`
	Password string `json:"password"`
	hash     string
}

// POST /api/v1/users/cards gives students a new random password and returns it once, for printing.
// Passwords are stored hashed, so a card can only show a password that was just made.
func (h *UserHandler) Cards(c echo.Context) error {
	var req struct {
		UserIDs []string `json:"user_ids"`
	}
	if err := c.Bind(&req); err != nil || len(req.UserIDs) == 0 || len(req.UserIDs) > maxCards {
		return echo.NewHTTPError(http.StatusBadRequest, "pilih 1 sampai 50 siswa per permintaan")
	}
	ctx := c.Request().Context()
	fail := func(err error) error { return echo.NewHTTPError(http.StatusInternalServerError, err.Error()) }

	rows, err := h.db.Query(ctx, `SELECT id, email, name, class_name FROM users
		WHERE role = 'student' AND is_active AND id::text = ANY($1) ORDER BY class_name, name`, req.UserIDs)
	if err != nil {
		return fail(err)
	}
	cards := []*loginCard{}
	for rows.Next() {
		card := &loginCard{Password: readablePassword()}
		if err := rows.Scan(&card.ID, &card.Email, &card.Name, &card.Class); err != nil {
			rows.Close()
			return fail(err)
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}

	// bcrypt is slow on purpose; use every core.
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.NumCPU())
	errs := make(chan error, len(cards))
	for _, card := range cards {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			var err error
			if card.hash, err = hashPassword(card.Password); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	if len(errs) > 0 {
		return <-errs
	}

	ids, hashes := make([]string, len(cards)), make([]string, len(cards))
	for i, card := range cards {
		ids[i], hashes[i] = card.ID, card.hash
	}
	if _, err := h.db.Exec(ctx, `UPDATE users u SET password = n.hash, token_version = token_version + 1, updated_at = NOW()
		FROM unnest($1::uuid[], $2::text[]) AS n(id, hash) WHERE u.id = n.id`, ids, hashes); err != nil {
		return fail(err)
	}
	return c.JSON(http.StatusOK, cards)
}

// PATCH /api/v1/users/class renames a class, e.g. "7A" to "8A" at the start of a school year.
func (h *UserHandler) RenameClass(c echo.Context) error {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	req.To = strings.Join(strings.Fields(req.To), " ")
	if req.From == "" || len(req.To) > 40 {
		return echo.NewHTTPError(http.StatusBadRequest, "nama kelas wajib diisi dan maksimal 40 karakter")
	}
	tag, err := h.db.Exec(c.Request().Context(), "UPDATE users SET class_name = $2, updated_at = NOW() WHERE role = 'student' AND class_name = $1", req.From, req.To)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]int64{"updated": tag.RowsAffected()})
}
