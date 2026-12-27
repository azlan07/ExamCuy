package handler

import (
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type SchoolHandler struct {
	db *pgxpool.Pool
}

func NewSchoolHandler(db *pgxpool.Pool) *SchoolHandler {
	return &SchoolHandler{db: db}
}

type School struct {
	Name          string `json:"name"`
	Address       string `json:"address"`
	City          string `json:"city"`
	Headmaster    string `json:"headmaster"`
	HeadmasterNIP string `json:"headmaster_nip"`
	LogoURL       string `json:"logo_url"`
}

// GET /api/v1/school is public: the login page shows the school's name and logo.
func (h *SchoolHandler) Get(c echo.Context) error {
	var s School
	if err := h.db.QueryRow(c.Request().Context(), "SELECT name, address, city, headmaster, headmaster_nip, logo_url FROM school").
		Scan(&s.Name, &s.Address, &s.City, &s.Headmaster, &s.HeadmasterNIP, &s.LogoURL); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, s)
}

// PUT /api/v1/school
func (h *SchoolHandler) Update(c echo.Context) error {
	var s School
	if err := c.Bind(&s); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	for _, field := range []*string{&s.Name, &s.Address, &s.City, &s.Headmaster, &s.HeadmasterNIP} {
		*field = strings.TrimSpace(*field)
		if len(*field) > 200 {
			return echo.NewHTTPError(http.StatusBadRequest, "isian maksimal 200 karakter")
		}
	}
	// Only our own uploads: the logo is shown to people who are not logged in.
	if s.LogoURL != "" && !mediaURL.MatchString(s.LogoURL) {
		return echo.NewHTTPError(http.StatusBadRequest, "logo harus diunggah ke server ini")
	}
	if _, err := h.db.Exec(c.Request().Context(), `UPDATE school SET name = $1, address = $2, city = $3, headmaster = $4, headmaster_nip = $5, logo_url = $6`,
		s.Name, s.Address, s.City, s.Headmaster, s.HeadmasterNIP, s.LogoURL); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, s)
}
